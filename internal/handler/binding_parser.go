package handler

import (
	"fmt"
	"strings"
)

// BindingExpr 解析后的绑定表达式。
type BindingExpr struct {
	Collection  string // 集合 api_slug，如 "devices"
	Operation   string // "list" | "count" | "sum" | "avg" | "max" | "min"
	FieldName   string // 操作的字段名（count 为空）
	RawExpr     string // 原始表达式文本，如 "{{devices.count}}"
}

// ResolvedQuery 发布时生成的查询定义，写入 PublishedDSL。
type ResolvedQuery struct {
	ComponentID string             `json:"componentId"` // 绑定的组件 ID
	Bindings    map[string]Binding `json:"bindings"`    // props 字段名 → Binding
}

// Binding 单个绑定，前端据此构造 API 调用。
type Binding struct {
	Collection string `json:"collection"` // "devices"
	Operation  string `json:"operation"`  // "list" | "count"
	FieldName  string `json:"fieldName"`  // 仅 sum/avg/max/min 需要
}

// ParseBindingExpr 解析一个 {{...}} 表达式。
// 支持的语法:
//
//	{{devices}}             → collection=list
//	{{devices.count}}       → collection=devices, operation=count
//	{{devices.sum.field}}   → collection=devices, operation=sum, field=field
//	{{devices.avg.field}}   → collection=devices, operation=avg, field=field
//	{{devices.max.field}}   → collection=devices, operation=max, field=field
//	{{devices.min.field}}   → collection=devices, operation=min, field=field
func ParseBindingExpr(raw string) (*BindingExpr, error) {
	trimmed := strings.TrimSpace(raw)

	// 去掉 {{ 和 }}
	if !strings.HasPrefix(trimmed, "{{") || !strings.HasSuffix(trimmed, "}}") {
		return nil, fmt.Errorf("表达式必须以 {{ 开头、}} 结尾: %s", raw)
	}
	inner := strings.TrimSpace(trimmed[2 : len(trimmed)-2])
	if inner == "" {
		return nil, fmt.Errorf("空表达式: %s", raw)
	}

	parts := strings.Split(inner, ".")
	if len(parts) == 0 || parts[0] == "" {
		return nil, fmt.Errorf("集合名不能为空: %s", raw)
	}

	expr := &BindingExpr{
		RawExpr:   raw,
		Collection: parts[0],
		Operation: "list", // 默认
	}

	switch len(parts) {
	case 1:
		// {{devices}} → list
		expr.Operation = "list"
	case 2:
		// {{devices.count}} 或 {{devices.fieldname}}
		if parts[1] == "count" {
			expr.Operation = "count"
		} else {
			// {{devices.fieldname}} → 视为取第一个结果的字段（简化处理，前端实现）
			expr.Operation = "first"
			expr.FieldName = parts[1]
		}
	case 3:
		// {{devices.sum.field}} / {{devices.avg.field}} / {{devices.max.field}} / {{devices.min.field}}
		switch parts[1] {
		case "sum", "avg", "max", "min", "count":
			expr.Operation = parts[1]
		default:
			return nil, fmt.Errorf("不支持的聚合操作: %s (支持 sum/avg/max/min/count)", parts[1])
		}
		expr.FieldName = parts[2]
	default:
		return nil, fmt.Errorf("表达式嵌套过深: %s", raw)
	}

	return expr, nil
}

// ParseBindingExprs 扫描文本中所有的 {{...}} 表达式，返回解析结果列表。
func ParseBindingExprs(text string) []*BindingExpr {
	var results []*BindingExpr
	seen := make(map[string]bool)

	for {
		start := strings.Index(text, "{{")
		if start == -1 {
			break
		}
		end := strings.Index(text[start:], "}}")
		if end == -1 {
			break
		}
		raw := text[start : start+end+2]

		// 去重：同一表达式只解析一次
		if seen[raw] {
			text = text[start+2:]
			continue
		}
		seen[raw] = true

		expr, err := ParseBindingExpr(raw)
		if err == nil {
			results = append(results, expr)
		}
		text = text[start+2:]
	}

	return results
}

// HasBinding 检查值是否包含 {{...}} 绑定表达式。
func HasBinding(val string) bool {
	return strings.Contains(val, "{{") && strings.Contains(val, "}}")
}

// HasBindings 检查 props 中是否包含任何绑定表达式。
func HasBindings(props map[string]any) bool {
	for _, v := range props {
		if s, ok := v.(string); ok && HasBinding(s) {
			return true
		}
	}
	return false
}
