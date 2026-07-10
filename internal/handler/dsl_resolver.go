package handler

import (
	"encoding/json"
	"fmt"

	"lite-baas/internal/models"
)

// ResolvedDSL 发布时在 DSL 中附加的查询定义。
// 嵌入原始 DSL，增加 resolvedQueries 字段。
type ResolvedDSL struct {
	models.PageDSL
	ResolvedQueries []ResolvedQuery `json:"resolvedQueries,omitempty"`
}

// resolveDSLBindings 扫描 DSL 中所有组件的 props，提取 {{...}} 绑定并生成查询定义。
// 返回带有 resolvedQueries 的完整 ResolvedDSL。
func resolveDSLBindings(dsl *models.PageDSL) (*ResolvedDSL, error) {
	resolved := &ResolvedDSL{
		PageDSL:         *dsl,
		ResolvedQueries: []ResolvedQuery{},
	}

	for i := range dsl.Components {
		comp := &dsl.Components[i]
		if !HasBindings(comp.Props) {
			continue
		}

		rq := ResolvedQuery{
			ComponentID: comp.ID,
			Bindings:    make(map[string]Binding),
		}

		for propKey, propVal := range comp.Props {
			strVal, ok := propVal.(string)
			if !ok || !HasBinding(strVal) {
				continue
			}

			exprs := ParseBindingExprs(strVal)
			if len(exprs) > 0 {
				// 取第一个绑定表达式
				expr := exprs[0]
				rq.Bindings[propKey] = Binding{
					Collection: expr.Collection,
					Operation:  expr.Operation,
					FieldName:  expr.FieldName,
				}
			}
		}

		if len(rq.Bindings) > 0 {
			resolved.ResolvedQueries = append(resolved.ResolvedQueries, rq)
		}
	}

	return resolved, nil
}

// resolveDSLJSON 将 DraftDSL JSON 字符串解析并附加 resolvedQueries 后返回 JSON。
func resolveDSLJSON(draftDSLJSON string) (string, error) {
	var dsl models.PageDSL
	if err := json.Unmarshal([]byte(draftDSLJSON), &dsl); err != nil {
		return "", fmt.Errorf("DSL JSON 解析失败: %w", err)
	}

	resolved, err := resolveDSLBindings(&dsl)
	if err != nil {
		return "", err
	}

	out, err := json.Marshal(resolved)
	if err != nil {
		return "", fmt.Errorf("resolved DSL 序列化失败: %w", err)
	}

	return string(out), nil
}
