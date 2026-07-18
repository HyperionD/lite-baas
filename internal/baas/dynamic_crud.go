package baas

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"strings"

	"lite-baas/pkg/dialect"
	"lite-baas/pkg/filter"
	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/dbutil"

	sq "github.com/Masterminds/squirrel"
)

// DynamicCRUD 对任意用户数据表执行方言化 CRUD 操作（统一硬删除）。
type DynamicCRUD struct {
	db      *sql.DB
	fields  []Field
	dialect dialect.Dialect
}

// NewDynamicCRUD 创建 DynamicCRUD 实例。
func NewDynamicCRUD(db *sql.DB, fields []Field, d dialect.Dialect) *DynamicCRUD {
	return &DynamicCRUD{db: db, fields: fields, dialect: d}
}

func (d *DynamicCRUD) phFormat() sq.PlaceholderFormat {
	if d.dialect.PlaceholderStyle() == dialect.Dollar {
		return sq.Dollar
	}
	return sq.Question
}

func (d *DynamicCRUD) sel() sq.SelectBuilder {
	return sq.Select("*").PlaceholderFormat(d.phFormat())
}

func (d *DynamicCRUD) ins() sq.InsertBuilder {
	return sq.Insert("").PlaceholderFormat(d.phFormat())
}

func (d *DynamicCRUD) upd() sq.UpdateBuilder {
	return sq.Update("").PlaceholderFormat(d.phFormat())
}

func (d *DynamicCRUD) del() sq.DeleteBuilder {
	return sq.Delete("").PlaceholderFormat(d.phFormat())
}

// List 分页查询数据，支持过滤和排序。统一硬删除，不加 _deleted_at 条件。
func (d *DynamicCRUD) List(tableName string, fp *filter.Params) ([]map[string]any, int64, error) {
	clauses, args := fp.BuildWhere(d.dialect)

	// COUNT
	countBuilder := sq.Select("COUNT(*)").From(d.dialect.QuoteIdent(tableName)).PlaceholderFormat(d.phFormat())
	countBuilder = applySquirrelWhere(countBuilder, clauses, args)
	countSQL, countArgs, _ := countBuilder.ToSql()
	var total int64
	if err := d.db.QueryRow(countSQL, countArgs...).Scan(&total); err != nil {
		return nil, 0, appErr.Internal(fmt.Sprintf("查询数据总数失败: %v", err))
	}

	// Data
	qb := d.sel().From(d.dialect.QuoteIdent(tableName))
	qb = applySquirrelWhere(qb, clauses, args)
	qb = qb.OrderBy(fp.SortClause(d.dialect))
	offset := uint64((fp.Page - 1) * fp.PageSize)
	qb = qb.Limit(uint64(fp.PageSize)).Offset(offset)
	sqlStr, sqlArgs, _ := qb.ToSql()
	rows, err := d.db.Query(sqlStr, sqlArgs...)
	if err != nil {
		return nil, 0, appErr.Internal(fmt.Sprintf("查询数据失败: %v", err))
	}
	results, err := dbutil.ScanMaps(rows)
	if err != nil {
		return nil, 0, appErr.Internal(fmt.Sprintf("读取数据失败: %v", err))
	}
	return results, total, nil
}

// Get 根据 ID 获取单条记录。无 _deleted_at 条件（硬删除）。
func (d *DynamicCRUD) Get(tableName string, id any) (map[string]any, error) {
	qb := d.sel().From(d.dialect.QuoteIdent(tableName)).
		Where(d.dialect.QuoteIdent("id")+" = ?", id)
	sqlStr, args, _ := qb.ToSql()
	log.Printf("[DynamicCRUD] Get %s where id=%v, sql=%s", tableName, id, sqlStr)
	rows, err := d.db.Query(sqlStr, args...)
	if err != nil {
		log.Printf("[DynamicCRUD] Get query error: %v", err)
		return nil, appErr.Internal(fmt.Sprintf("查询记录失败: %v", err))
	}
	results, err := dbutil.ScanMaps(rows)
	if err != nil {
		log.Printf("[DynamicCRUD] Get scan error: %v", err)
		return nil, appErr.Internal(fmt.Sprintf("查询记录失败: %v", err))
	}
	if len(results) == 0 {
		return nil, appErr.NotFound("记录")
	}
	return results[0], nil
}

// Create 创建记录。PG 走 RETURNING id，其余走 LastInsertId + Get。
func (d *DynamicCRUD) Create(tableName string, data map[string]any) (map[string]any, error) {
	validated, err := d.validateInput(data, true)
	if err != nil {
		return nil, err
	}
	if d.dialect.Driver() == "postgres" {
		return d.createReturning(tableName, validated)
	}
	sqlStr, args, err := d.ins().Into(d.dialect.QuoteIdent(tableName)).SetMap(validated).ToSql()
	if err != nil {
		return nil, appErr.Internal(fmt.Sprintf("构建插入语句失败: %v", err))
	}
	result, err := d.db.Exec(sqlStr, args...)
	if err != nil {
		return nil, appErr.Internal(fmt.Sprintf("创建记录失败: %v", err))
	}
	lastID, err := result.LastInsertId()
	if err != nil {
		log.Printf("[DynamicCRUD] Create LastInsertId error: %v", err)
	}
	log.Printf("[DynamicCRUD] Create in %s, lastID=%d, fields=%v", tableName, lastID, validated)

	// 无自增 ID（如导入的外部表无 id 列）：直接返回已插入的数据
	if lastID == 0 {
		log.Printf("[DynamicCRUD] 表 %s 无自增 id，跳过回读", tableName)
		result := make(map[string]any)
		for k, v := range validated {
			result[k] = v
		}
		return result, nil
	}

	return d.Get(tableName, lastID)
}

func (d *DynamicCRUD) createReturning(tableName string, validated map[string]any) (map[string]any, error) {
	sqlStr, args, err := d.ins().Into(d.dialect.QuoteIdent(tableName)).SetMap(validated).
		Suffix("RETURNING " + d.dialect.QuoteIdent("id")).ToSql()
	if err != nil {
		return nil, appErr.Internal(fmt.Sprintf("构建插入语句失败: %v", err))
	}
	var id int64
	if err := d.db.QueryRow(sqlStr, args...).Scan(&id); err != nil {
		return nil, appErr.Internal(fmt.Sprintf("创建记录失败: %v", err))
	}
	return d.Get(tableName, id)
}

// Update 部分更新。先确认存在，再执行部分更新。
func (d *DynamicCRUD) Update(tableName string, id any, data map[string]any) (map[string]any, error) {
	if _, err := d.Get(tableName, id); err != nil {
		return nil, err
	}
	validated, err := d.validateInput(data, false)
	if err != nil {
		return nil, err
	}
	if len(validated) == 0 {
		return d.Get(tableName, id)
	}
	sqlStr, args, err := d.upd().Table(d.dialect.QuoteIdent(tableName)).SetMap(validated).
		Where(d.dialect.QuoteIdent("id")+" = ?", id).ToSql()
	if err != nil {
		return nil, appErr.Internal(fmt.Sprintf("构建更新语句失败: %v", err))
	}
	if _, err := d.db.Exec(sqlStr, args...); err != nil {
		return nil, appErr.Internal(fmt.Sprintf("更新记录失败: %v", err))
	}
	return d.Get(tableName, id)
}

// Delete 硬删除。先确认存在，执行 DELETE FROM。
func (d *DynamicCRUD) Delete(tableName string, id any) error {
	if _, err := d.Get(tableName, id); err != nil {
		return err
	}
	sqlStr, args, _ := d.del().From(d.dialect.QuoteIdent(tableName)).
		Where(d.dialect.QuoteIdent("id")+" = ?", id).ToSql()
	if _, err := d.db.Exec(sqlStr, args...); err != nil {
		return appErr.Internal(fmt.Sprintf("删除记录失败: %v", err))
	}
	return nil
}

// GetFieldWhitelist 返回字段名白名单。
func (d *DynamicCRUD) GetFieldWhitelist() filter.FieldWhitelist {
	wl := make(filter.FieldWhitelist)
	for _, f := range d.fields {
		wl[f.ColumnName] = true
	}
	wl["id"] = true
	wl["created_at"] = true
	wl["updated_at"] = true
	return wl
}

// validateInput 根据字段定义验证输入数据。
func (d *DynamicCRUD) validateInput(data map[string]any, isCreate bool) (map[string]any, error) {
	fieldMap := make(map[string]*Field)
	for i := range d.fields {
		fieldMap[d.fields[i].ColumnName] = &d.fields[i]
	}
	result := make(map[string]any)
	for key, val := range data {
		f, ok := fieldMap[key]
		if !ok {
			continue
		}
		coerced, err := coerceType(f, val)
		if err != nil {
			return nil, appErr.ValidationError(
				fmt.Sprintf("字段 %s 类型错误: %v", f.Name, err), nil,
			)
		}
		if coerced == nil {
			continue
		}
		if isCreate && isZeroValue(f.FieldType, coerced) {
			continue
		}
		result[f.ColumnName] = coerced
	}
	if isCreate {
		for _, f := range d.fields {
			if _, exists := result[f.ColumnName]; exists {
				continue
			}
			result[f.ColumnName] = typeDefaultValue(f)
		}
	}
	return result, nil
}

// isZeroValue 判断零值。
func isZeroValue(fieldType string, val any) bool {
	switch fieldType {
	case "text":
		s, ok := val.(string)
		return ok && s == ""
	case "integer", "time":
		n, ok := val.(int64)
		return ok && n == 0
	case "real":
		f, ok := val.(float64)
		return ok && f == 0.0
	case "boolean":
		n, ok := val.(int)
		return ok && n == 0
	}
	return false
}

// coerceType 类型转换。
func coerceType(f *Field, val any) (any, error) {
	if val == nil {
		return nil, nil
	}
	if s, ok := val.(string); ok && s == "" {
		return nil, nil
	}
	switch f.FieldType {
	case "text":
		return fmt.Sprintf("%v", val), nil
	case "integer", "time":
		switch v := val.(type) {
		case float64:
			return int64(v), nil
		case string:
			v = strings.TrimSpace(v)
			if v == "" {
				return nil, nil
			}
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				if fv, fe := strconv.ParseFloat(v, 64); fe == nil {
					return int64(fv), nil
				}
				return nil, fmt.Errorf("期望整数类型")
			}
			return n, nil
		default:
			return nil, fmt.Errorf("期望整数类型")
		}
	case "real":
		switch v := val.(type) {
		case float64:
			return v, nil
		case string:
			v = strings.TrimSpace(v)
			if v == "" {
				return nil, nil
			}
			n, err := strconv.ParseFloat(v, 64)
			if err != nil {
				return nil, fmt.Errorf("期望浮点数类型")
			}
			return n, nil
		default:
			return nil, fmt.Errorf("期望浮点数类型")
		}
	case "boolean":
		switch v := val.(type) {
		case bool:
			if v {
				return 1, nil
			}
			return 0, nil
		case float64:
			if v != 0 {
				return 1, nil
			}
			return 0, nil
		case string:
			if v == "true" || v == "1" {
				return 1, nil
			}
			return 0, nil
		default:
			return nil, fmt.Errorf("期望布尔类型")
		}
	default:
		return val, nil
	}
}

// applySquirrelWhere 将 BuildWhere 的 clauses + args 应用到 squirrel SelectBuilder。
func applySquirrelWhere(builder sq.SelectBuilder, clauses []string, args []any) sq.SelectBuilder {
	argIdx := 0
	for _, clause := range clauses {
		placeholders := countPlaceholders(clause)
		if placeholders == 0 {
			builder = builder.Where(clause)
		} else {
			clauseArgs := args[argIdx : argIdx+placeholders]
			builder = builder.Where(sq.Expr(clause, clauseArgs...))
			argIdx += placeholders
		}
	}
	return builder
}

// countPlaceholders 统计 SQL 子句中 ? 占位符的数量。
func countPlaceholders(s string) int {
	count := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '?' {
			count++
		}
	}
	return count
}