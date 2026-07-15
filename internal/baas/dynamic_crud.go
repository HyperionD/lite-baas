package baas

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"lite-baas/pkg/dialect"
	"lite-baas/pkg/filter"
	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/dbutil"

	sq "github.com/Masterminds/squirrel"
)

// DynamicCRUD 对任意用户数据表执行 CRUD 操作。
type DynamicCRUD struct {
	db     *sql.DB
	fields []Field // 该集合的字段定义
}

// NewDynamicCRUD 创建 DynamicCRUD 实例。
func NewDynamicCRUD(db *sql.DB, fields []Field) *DynamicCRUD {
	return &DynamicCRUD{db: db, fields: fields}
}

// List 分页查询数据列表，支持过滤和排序。
func (d *DynamicCRUD) List(tableName string, fp *filter.Params) ([]map[string]any, int64, error) {
	baseWhere := sq.Expr("\"_deleted_at\" IS NULL")
	clauses, args := fp.BuildWhere(dialect.SQLiteDialect{})

	// COUNT 查询
	countBuilder := sq.Select("COUNT(*)").From(tableName).Where(baseWhere)
	countBuilder = applySquirrelWhere(countBuilder, clauses, args)
	countSQL, countArgs, _ := countBuilder.ToSql()
	var total int64
	if err := d.db.QueryRow(countSQL, countArgs...).Scan(&total); err != nil {
		return nil, 0, appErr.Internal(fmt.Sprintf("查询数据总数失败: %v", err))
	}

	// 数据查询
	qb := sq.Select("*").From(tableName).Where(baseWhere)
	qb = applySquirrelWhere(qb, clauses, args)
	qb = qb.OrderBy(fp.SortClause(dialect.SQLiteDialect{}))

	// 分页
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

// Get 根据 ID 获取单条记录。
func (d *DynamicCRUD) Get(tableName string, id any) (map[string]any, error) {
	sqlStr, args, _ := sq.Select("*").From(tableName).
		Where("\"id\" = ?", id).
		Where("\"_deleted_at\" IS NULL").ToSql()

	rows, err := d.db.Query(sqlStr, args...)
	if err != nil {
		return nil, appErr.Internal("查询记录失败")
	}
	defer rows.Close()

	results, err := dbutil.ScanMaps(rows)
	if err != nil {
		return nil, appErr.Internal("查询记录失败")
	}
	if len(results) == 0 {
		return nil, appErr.NotFound("记录")
	}
	return results[0], nil
}

// Create 创建一条记录。验证必填字段，进行类型转换。
// 创建后立即回查数据库以获取完整的记录（含 id 和时间戳）。
func (d *DynamicCRUD) Create(tableName string, data map[string]any) (map[string]any, error) {
	validated, err := d.validateInput(data, true)
	if err != nil {
		return nil, err
	}

	sqlStr, args, err := sq.Insert(tableName).SetMap(validated).ToSql()
	if err != nil {
		return nil, appErr.Internal(fmt.Sprintf("构建插入语句失败: %v", err))
	}

	result, err := d.db.Exec(sqlStr, args...)
	if err != nil {
		return nil, appErr.Internal(fmt.Sprintf("创建记录失败: %v", err))
	}

	lastID, _ := result.LastInsertId()
	return d.Get(tableName, lastID)
}

// Update 部分更新一条记录。
func (d *DynamicCRUD) Update(tableName string, id any, data map[string]any) (map[string]any, error) {
	// 先确认记录存在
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

	sqlStr, args, err := sq.Update(tableName).SetMap(validated).
		Where("\"id\" = ?", id).ToSql()
	if err != nil {
		return nil, appErr.Internal(fmt.Sprintf("构建更新语句失败: %v", err))
	}

	if _, err := d.db.Exec(sqlStr, args...); err != nil {
		return nil, appErr.Internal(fmt.Sprintf("更新记录失败: %v", err))
	}

	return d.Get(tableName, id)
}

// Delete 软删除一条记录（设置 _deleted_at）。
func (d *DynamicCRUD) Delete(tableName string, id any) error {
	if _, err := d.Get(tableName, id); err != nil {
		return err
	}

	sqlStr, args, _ := sq.Update(tableName).
		Set("_deleted_at", sq.Expr("datetime('now')")).
		Where("\"id\" = ?", id).ToSql()

	if _, err := d.db.Exec(sqlStr, args...); err != nil {
		return appErr.Internal(fmt.Sprintf("删除记录失败: %v", err))
	}
	return nil
}

// GetFieldWhitelist 返回字段名的白名单（用于过滤器白名单校验）。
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

// isZeroValue 判断类型的零值，创建模式下前端未填数据时用于跳过。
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

// coerceType 将输入值转换为字段类型对应的 Go 类型。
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
