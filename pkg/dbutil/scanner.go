package dbutil

import (
	"database/sql"
	"fmt"
	"reflect"
	"strings"
)

// ScanStruct 将 sql.Row 单行扫描到 struct 指针。
// dest 必须是 *struct 类型。按 json tag 或字段名（snake_case）匹配列名。
func ScanStruct(row *sql.Row, dest any) error {
	// 获取列名
	// sql.Row 不直接暴露列名，通过反射获取 dest 的字段数，然后用 row.Scan
	// 但由于不知道列顺序，需要间接方式：先用 row.Scan 到临时变量
	// 然后根据 columnTypes 映射。但 sql.Row 没有 ColumnTypes。
	// 实际方案：需要调用方传入列名列表，或使用更高级的包装。
	//
	// 简化为：要求调用方查询时使用与 struct 字段顺序一致的 SELECT 列顺序，
	// 或使用 fieldAddr 提取所有字段指针传给 row.Scan。
	return scanStructRow(row, dest)
}

// ScanStructs 将多行 sql.Rows 扫描到 struct 切片。
// dest 必须是 *[]Struct 类型。
func ScanStructs(rows *sql.Rows, dest any) error {
	defer rows.Close()

	// 获取目标切片元素类型
	destVal := reflect.ValueOf(dest)
	if destVal.Kind() != reflect.Ptr || destVal.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("dbutil.ScanStructs: dest must be *[]Struct, got %T", dest)
	}

	sliceVal := destVal.Elem()
	elemType := sliceVal.Type().Elem()

	columns, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("dbutil.ScanStructs: columns error: %w", err)
	}

	// 构建字段索引映射：列名 → struct 字段 index
	fieldMap := buildFieldMap(elemType, columns)

	for rows.Next() {
		elem := reflect.New(elemType).Elem()
		pointers := make([]any, len(columns))
		for i, col := range columns {
			if idx, ok := fieldMap[col]; ok {
				pointers[i] = elem.Field(idx).Addr().Interface()
			} else {
				var discard any
				pointers[i] = &discard
			}
		}

		if err := rows.Scan(pointers...); err != nil {
			return fmt.Errorf("dbutil.ScanStructs: scan error: %w", err)
		}
		sliceVal = reflect.Append(sliceVal, elem)
	}

	destVal.Elem().Set(sliceVal)
	return rows.Err()
}

// ScanMap 将单行扫描到 map[string]any。
func ScanMap(row *sql.Row) (map[string]any, error) {
	// sql.Row 不暴露列名，需要包装一层
	return nil, fmt.Errorf("dbutil.ScanMap: use ScanMaps for multi-row, or QueryRow + manual scan")
}

// ScanMaps 将多行扫描到 []map[string]any。
func ScanMaps(rows *sql.Rows) ([]map[string]any, error) {
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("dbutil.ScanMaps: columns error: %w", err)
	}

	var results []map[string]any
	for rows.Next() {
		values := make([]any, len(columns))
		valuePtrs := make([]any, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, fmt.Errorf("dbutil.ScanMaps: scan error: %w", err)
		}

		row := make(map[string]any, len(columns))
		for i, col := range columns {
			row[col] = normalizeScanValue(values[i])
		}
		results = append(results, row)
	}

	if results == nil {
		results = []map[string]any{}
	}
	return results, rows.Err()
}

// ScanRowMap 将单行 sql.Row 扫描到 map[string]any。
// 需要调用方同时提供列名和行数据。
func ScanRowMap(columns []string, values []any) map[string]any {
	row := make(map[string]any, len(columns))
	for i, col := range columns {
		row[col] = normalizeScanValue(values[i])
	}
	return row
}

// scanStructRow 将 sql.Row 扫描到 struct，需要列顺序与 struct 字段定义顺序一致。
func scanStructRow(row *sql.Row, dest any) error {
	destVal := reflect.ValueOf(dest)
	if destVal.Kind() != reflect.Ptr || destVal.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("dbutil: dest must be *Struct, got %T", dest)
	}
	elem := destVal.Elem()
	elemType := elem.Type()

	pointers := make([]any, elemType.NumField())
	for i := 0; i < elemType.NumField(); i++ {
		pointers[i] = elem.Field(i).Addr().Interface()
	}

	return row.Scan(pointers...)
}

// buildFieldMap 构建列名到 struct 字段索引的映射。
// 优先匹配 json tag，其次匹配 snake_case 字段名。
func buildFieldMap(elemType reflect.Type, columns []string) map[string]int {
	m := make(map[string]int, elemType.NumField())

	colSet := make(map[string]bool, len(columns))
	for _, c := range columns {
		colSet[c] = true
	}

	for i := 0; i < elemType.NumField(); i++ {
		field := elemType.Field(i)

		// 跳过非导出字段
		if field.PkgPath != "" {
			continue
		}

		// 优先用 json tag
		if tag := field.Tag.Get("json"); tag != "" {
			name := strings.Split(tag, ",")[0]
			if name != "" && name != "-" {
				m[name] = i
				continue
			}
		}

		// 其次用 snake_case 字段名
		snake := toSnakeCase(field.Name)
		m[snake] = i
	}

	return m
}

// toSnakeCase 将 CamelCase 转为 snake_case。
func toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteByte('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}

// normalizeScanValue 将 database/sql 扫描的原始值转为更友好的 Go 类型。
func normalizeScanValue(val any) any {
	switch v := val.(type) {
	case []byte:
		return string(v)
	case int64:
		return v
	case float64:
		return v
	case bool:
		return v
	case nil:
		return nil
	default:
		return v
	}
}
