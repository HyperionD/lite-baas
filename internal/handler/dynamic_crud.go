package handler

import (
	"fmt"

	"lite-baas/internal/models"
	"lite-baas/pkg/filter"
	appErr "lite-baas/pkg/errors"

	"gorm.io/gorm"
)

// DynamicCRUD 对任意用户数据表执行 CRUD 操作。
type DynamicCRUD struct {
	db     *gorm.DB
	fields []models.Field // 该集合的字段定义
}

// NewDynamicCRUD 创建 DynamicCRUD 实例。
func NewDynamicCRUD(db *gorm.DB, fields []models.Field) *DynamicCRUD {
	return &DynamicCRUD{db: db, fields: fields}
}

// List 分页查询数据列表，支持过滤和排序。
func (d *DynamicCRUD) List(tableName string, fp *filter.Params) ([]map[string]any, int64, error) {
	db := d.db.Table(tableName).Where("\"_deleted_at\" IS NULL")

	// 构建 WHERE 条件
	clauses, args := fp.BuildWhere()
	for _, clause := range clauses {
		// args 是扁平列表，每个 clause 可能有多个占位符（如 IN），
		// 由 applyWhere 统一处理参数分配。
		_ = clause
	}

	// 重新实现：直接使用 clauses 和 args
	db = applyWhere(db, clauses, args)

	// 总数
	var total int64
	db.Count(&total)

	// 排序
	sortClause := fp.SortClause()
	db = db.Order(sortClause)

	// 分页
	offset := (fp.Page - 1) * fp.PageSize
	db = db.Offset(offset).Limit(fp.PageSize)

	var results []map[string]any
	if err := db.Find(&results).Error; err != nil {
		return nil, 0, appErr.Internal(fmt.Sprintf("查询数据失败: %v", err))
	}

	if results == nil {
		results = []map[string]any{}
	}

	return results, total, nil
}

// Get 根据 ID 获取单条记录。
func (d *DynamicCRUD) Get(tableName string, id any) (map[string]any, error) {
	var result map[string]any
	err := d.db.Table(tableName).
		Where("\"id\" = ?", id).
		Where("\"_deleted_at\" IS NULL").
		Take(&result).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, appErr.NotFound("记录")
		}
		return nil, appErr.Internal("查询记录失败")
	}
	return result, nil
}

// Create 创建一条记录。验证必填字段，进行类型转换。
// 创建后立即回查数据库以获取完整的记录（含 id 和时间戳）。
func (d *DynamicCRUD) Create(tableName string, data map[string]any) (map[string]any, error) {
	// 验证字段并做类型转换
	validated, err := d.validateInput(data, true)
	if err != nil {
		return nil, err
	}

	if err := d.db.Table(tableName).Create(&validated).Error; err != nil {
		return nil, appErr.Internal(fmt.Sprintf("创建记录失败: %v", err))
	}

	// GORM 的 map Create 不会自动回填 id，手动查询 last_insert_rowid
	var lastID int64
	d.db.Raw("SELECT last_insert_rowid()").Scan(&lastID)

	// 查询完整记录
	return d.Get(tableName, lastID)
}

// Update 部分更新一条记录。
func (d *DynamicCRUD) Update(tableName string, id any, data map[string]any) (map[string]any, error) {
	// 先确认记录存在
	if _, err := d.Get(tableName, id); err != nil {
		return nil, err
	}

	// 验证字段（非必填模式）
	validated, err := d.validateInput(data, false)
	if err != nil {
		return nil, err
	}

	if len(validated) == 0 {
		// 没有要更新的字段，直接返回当前记录
		return d.Get(tableName, id)
	}

	if err := d.db.Table(tableName).Where("\"id\" = ?", id).Updates(validated).Error; err != nil {
		return nil, appErr.Internal(fmt.Sprintf("更新记录失败: %v", err))
	}

	return d.Get(tableName, id)
}

// Delete 软删除一条记录（设置 _deleted_at）。
func (d *DynamicCRUD) Delete(tableName string, id any) error {
	if _, err := d.Get(tableName, id); err != nil {
		return err
	}
	err := d.db.Table(tableName).
		Where("\"id\" = ?", id).
		Update("_deleted_at", gorm.Expr("datetime('now')")).Error
	if err != nil {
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
	// 允许按系统列过滤
	wl["id"] = true
	wl["created_at"] = true
	wl["updated_at"] = true
	return wl
}

// validateInput 根据字段定义验证输入数据。
func (d *DynamicCRUD) validateInput(data map[string]any, isCreate bool) (map[string]any, error) {
	// 构建字段名到字段定义的映射
	fieldMap := make(map[string]*models.Field)
	for i := range d.fields {
		fieldMap[d.fields[i].ColumnName] = &d.fields[i]
	}

	result := make(map[string]any)
	for key, val := range data {
		f, ok := fieldMap[key]
		if !ok {
			continue // 忽略未知字段
		}

		coerced, err := coerceType(f, val)
		if err != nil {
			return nil, appErr.ValidationError(
				fmt.Sprintf("字段 %s 类型错误: %v", f.Name, err), nil,
			)
		}
		result[f.ColumnName] = coerced
	}

	// 创建时检查必填字段
	if isCreate {
		for _, f := range d.fields {
			if f.Required {
				if _, exists := result[f.ColumnName]; !exists {
					return nil, appErr.ValidationError(
						fmt.Sprintf("字段 %s 是必填的", f.Name), nil,
					)
				}
			}
		}
	}

	return result, nil
}

// coerceType 将输入值转换为字段类型对应的 Go 类型。
func coerceType(f *models.Field, val any) (any, error) {
	if val == nil {
		if f.Required {
			return nil, fmt.Errorf("必填字段不能为空")
		}
		return nil, nil
	}

	switch f.FieldType {
	case "string", "text", "json":
		return fmt.Sprintf("%v", val), nil

	case "integer":
		switch v := val.(type) {
		case float64:
			return int64(v), nil
		case string:
			// GORM 的 JSON 解析会把数字变成 float64，string case 很少触发
			return nil, fmt.Errorf("期望整数类型")
		default:
			return val, nil
		}

	case "float":
		switch v := val.(type) {
		case float64:
			return v, nil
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

	case "datetime":
		return fmt.Sprintf("%v", val), nil

	default:
		return val, nil
	}
}

// applyWhere 将已构建的 WHERE 条件逐个应用到 GORM 查询。
// GORM 的 Where 方法支持 Sprintf 风格的占位符，但我们需要精确对应参数。
// 这里用每次一个条件的方式逐个叠加，确保参数正确。
func applyWhere(db *gorm.DB, clauses []string, args []any) *gorm.DB {
	argIdx := 0
	for _, clause := range clauses {
		// 计算当前子句需要的占位符数量
		placeholders := countPlaceholders(clause)
		if placeholders == 0 {
			db = db.Where(clause)
		} else {
			clauseArgs := args[argIdx : argIdx+placeholders]
			db = db.Where(clause, clauseArgs...)
			argIdx += placeholders
		}
	}
	return db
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
