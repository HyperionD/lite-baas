package filter

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Operator 过滤操作符类型。
type Operator string

const (
	OpEq         Operator = "eq"         // 等于
	OpNotEq      Operator = "neq"        // 不等于
	OpGt         Operator = "gt"         // 大于
	OpGte        Operator = "gte"        // 大于等于
	OpLt         Operator = "lt"         // 小于
	OpLte        Operator = "lte"        // 小于等于
	OpContains   Operator = "contains"   // 包含
	OpStartsWith Operator = "startswith" // 以...开头
	OpEndsWith   Operator = "endswith"   // 以...结尾
	OpIn         Operator = "in"         // 在列表中
	OpNotIn      Operator = "nin"        // 不在列表中
	OpIsNull     Operator = "isnull"     // 为空
)

// Criterion 单个过滤条件。
type Criterion struct {
	Field    string   // 字段列名
	Operator Operator // 操作符
	Value    any      // 值
}

// Params 完整的查询参数：过滤 + 排序 + 分页。
type Params struct {
	Criteria []Criterion // 过滤条件列表
	Sort     string      // 排序字段，前缀 - 表示降序
	Page     int         // 页码
	PageSize int         // 每页条数
}

// 允许的字段名白名单（调用方传入）。
type FieldWhitelist map[string]bool

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// Parse 从 HTTP 请求中解析过滤、排序、分页参数。
// URL 示例: ?title__contains=hello&age__gte=18&sort=-created_at&page=1&page_size=20
func Parse(c *gin.Context, whitelist FieldWhitelist) *Params {
	p := &Params{
		Page:     DefaultPage,
		PageSize: DefaultPageSize,
	}

	for key, values := range c.Request.URL.Query() {
		if len(values) == 0 || values[0] == "" {
			continue
		}
		val := values[0]

		switch {
		case key == "page":
			if n, err := strconv.Atoi(val); err == nil && n > 0 {
				p.Page = n
			}
		case key == "page_size":
			if n, err := strconv.Atoi(val); err == nil && n > 0 {
				if n > MaxPageSize {
					n = MaxPageSize
				}
				p.PageSize = n
			}
		case key == "sort":
			p.Sort = val
		default:
			// 尝试解析 field__operator 格式
			if crit, ok := parseCriterion(key, val, whitelist); ok {
				p.Criteria = append(p.Criteria, crit)
			}
		}
	}

	return p
}

// parseCriterion 解析单个 field__operator=value 参数。
func parseCriterion(key, val string, whitelist FieldWhitelist) (Criterion, bool) {
	// 查找最后一个 __ 作为操作符分隔符
	idx := strings.LastIndex(key, "__")
	if idx == -1 {
		// 没有操作符，默认 eq
		field := key
		if !isAllowed(field, whitelist) {
			return Criterion{}, false
		}
		return Criterion{Field: field, Operator: OpEq, Value: val}, true
	}

	field := key[:idx]
	opStr := key[idx+2:]

	if !isAllowed(field, whitelist) {
		return Criterion{}, false
	}

	op := Operator(opStr)
	switch op {
	case OpEq, OpNotEq, OpGt, OpGte, OpLt, OpLte:
		return Criterion{Field: field, Operator: op, Value: val}, true
	case OpContains, OpStartsWith, OpEndsWith:
		return Criterion{Field: field, Operator: op, Value: val}, true
	case OpIn, OpNotIn:
		// 逗号分隔的值列表
		parts := strings.Split(val, ",")
		list := make([]any, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				list = append(list, p)
			}
		}
		return Criterion{Field: field, Operator: op, Value: list}, true
	case OpIsNull:
		b := strings.ToLower(val) == "true" || val == "1"
		return Criterion{Field: field, Operator: op, Value: b}, true
	default:
		return Criterion{}, false
	}
}

// isAllowed 检查字段名是否在白名单中。
func isAllowed(field string, whitelist FieldWhitelist) bool {
	if whitelist == nil {
		return true // 无白名单时允许所有字段
	}
	return whitelist[field]
}

// ApplyToQuery 将过滤条件应用到 GORM 查询。
// SQLite 列名用双引号包裹以支持 Unicode。
func ApplyToQuery(db interface{}, criteria []Criterion) interface{} {
	// 返回一个函数，由调用方使用
	panic("not implemented: use BuildWhere")
}

// BuildWhere 构建 WHERE 子句的 SQL 片段和参数。
// 返回格式: (whereClauses []string, args []interface{})
func (p *Params) BuildWhere() ([]string, []any) {
	var clauses []string
	var args []any

	for _, c := range p.Criteria {
		quoted := quoteIdent(c.Field)
		switch c.Operator {
		case OpEq:
			clauses = append(clauses, fmt.Sprintf("%s = ?", quoted))
			args = append(args, c.Value)
		case OpNotEq:
			clauses = append(clauses, fmt.Sprintf("%s != ?", quoted))
			args = append(args, c.Value)
		case OpGt:
			clauses = append(clauses, fmt.Sprintf("%s > ?", quoted))
			args = append(args, c.Value)
		case OpGte:
			clauses = append(clauses, fmt.Sprintf("%s >= ?", quoted))
			args = append(args, c.Value)
		case OpLt:
			clauses = append(clauses, fmt.Sprintf("%s < ?", quoted))
			args = append(args, c.Value)
		case OpLte:
			clauses = append(clauses, fmt.Sprintf("%s <= ?", quoted))
			args = append(args, c.Value)
		case OpContains:
			clauses = append(clauses, fmt.Sprintf("%s LIKE ?", quoted))
			args = append(args, fmt.Sprintf("%%%s%%", c.Value))
		case OpStartsWith:
			clauses = append(clauses, fmt.Sprintf("%s LIKE ?", quoted))
			args = append(args, fmt.Sprintf("%s%%", c.Value))
		case OpEndsWith:
			clauses = append(clauses, fmt.Sprintf("%s LIKE ?", quoted))
			args = append(args, fmt.Sprintf("%%%s", c.Value))
		case OpIn:
			if list, ok := c.Value.([]any); ok && len(list) > 0 {
				placeholders := strings.Repeat("?,", len(list))
				placeholders = placeholders[:len(placeholders)-1] // 去掉末尾逗号
				clauses = append(clauses, fmt.Sprintf("%s IN (%s)", quoted, placeholders))
				args = append(args, list...)
			}
		case OpNotIn:
			if list, ok := c.Value.([]any); ok && len(list) > 0 {
				placeholders := strings.Repeat("?,", len(list))
				placeholders = placeholders[:len(placeholders)-1]
				clauses = append(clauses, fmt.Sprintf("%s NOT IN (%s)", quoted, placeholders))
				args = append(args, list...)
			}
		case OpIsNull:
			if b, ok := c.Value.(bool); ok && b {
				clauses = append(clauses, fmt.Sprintf("%s IS NULL", quoted))
			} else {
				clauses = append(clauses, fmt.Sprintf("%s IS NOT NULL", quoted))
			}
		}
	}

	return clauses, args
}

// SortClause 构建 ORDER BY 子句。
func (p *Params) SortClause() string {
	if p.Sort == "" {
		return "id DESC"
	}
	if strings.HasPrefix(p.Sort, "-") {
		return quoteIdent(p.Sort[1:]) + " DESC"
	}
	return quoteIdent(p.Sort) + " ASC"
}

// quoteIdent 用双引号包裹标识符（SQLite 语法，支持 Unicode 列名）。
func quoteIdent(name string) string {
	if strings.Contains(name, "\"") {
		name = strings.ReplaceAll(name, "\"", "\"\"")
	}
	return fmt.Sprintf("\"%s\"", name)
}
