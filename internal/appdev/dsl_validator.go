package appdev

import (
	"database/sql"
	"fmt"

	"lite-baas/internal/baas"
)

// validComponentTypes 当前支持的组件类型白名单。
var validComponentTypes = map[string]bool{
	"table":            true,
	"form":             true,
	"chart":            true,
	"statistic":        true,
	"button":           true,
	"dialog":           true,
	"workflow-approve": true,
}

// containerComponents 标记哪些类型可以容纳子组件。
var containerComponents = map[string]bool{
	"dialog": true,
}

// validActionTypes 合法的事件动作类型。
var validActionTypes = map[string]bool{
	"reload":        true,
	"refresh":       true,
	"toggle":        true,
	"setProp":       true,
	"openDialog":    true,
	"closeDialog":   true,
	"emit":          true,
	"startWorkflow": true,
	"approveTask":   true,
	"rejectTask":    true,
}

func validateDSL(dsl *PageDSL, db *sql.DB) error {
	if dsl.Version <= 0 {
		return fmt.Errorf("DSL 版本号必须大于 0")
	}
	if dsl.Layout.Columns <= 0 || dsl.Layout.Columns > 24 {
		return fmt.Errorf("网格列数必须在 1-24 之间")
	}
	// 构建 ID → Component 索引，用于 parentId 验证
	compIndex := make(map[string]*Component, len(dsl.Components))
	for i := range dsl.Components {
		compIndex[dsl.Components[i].ID] = &dsl.Components[i]
	}
	for i := range dsl.Components {
		isChild := dsl.Components[i].ParentID != nil && *dsl.Components[i].ParentID != ""
		if err := validateComponent(&dsl.Components[i], dsl.Layout.Columns, db, isChild, compIndex); err != nil {
			return fmt.Errorf("组件[%s] %w", dsl.Components[i].ID, err)
		}
	}
	if err := validateEvents(dsl.Events, dsl.Components); err != nil {
		return fmt.Errorf("事件定义: %w", err)
	}

	return nil
}

func validateComponent(c *Component, maxColumns int, db *sql.DB, isChild bool, compIndex map[string]*Component) error {
	if c.ID == "" {
		return fmt.Errorf("组件 ID 不能为空")
	}
	if !validComponentTypes[c.Type] {
		return fmt.Errorf("不支持的组件类型: %s", c.Type)
	}
	if isChild {
		// 子组件：验证 parentId 引用
		if c.ParentID == nil || *c.ParentID == "" {
			return fmt.Errorf("子组件缺少 parentId")
		}
		parent, ok := compIndex[*c.ParentID]
		if !ok {
			return fmt.Errorf("parentId 引用的组件不存在: %s", *c.ParentID)
		}
		if !containerComponents[parent.Type] {
			return fmt.Errorf("parentId 引用的组件 [%s] 类型为 %s，不是容器", *c.ParentID, parent.Type)
		}
		if *c.ParentID == c.ID {
			return fmt.Errorf("组件不能以自身为 parentId")
		}
		// 检测循环引用：parent 向上追溯不能回到当前组件
		if hasCycle(c.ID, *c.ParentID, compIndex) {
			return fmt.Errorf("检测到循环引用: %s → %s", c.ID, *c.ParentID)
		}
		// 子组件不检查 grid
	} else {
		if c.Grid.X < 0 || c.Grid.X >= float64(maxColumns) {
			return fmt.Errorf("grid.x 必须在 0-%d 之间", maxColumns-1)
		}
		if c.Grid.W <= 0 || c.Grid.X+c.Grid.W > float64(maxColumns) {
			return fmt.Errorf("grid.w 导致组件超出网格：x=%v + w=%v > %d", c.Grid.X, c.Grid.W, maxColumns)
		}
		if c.Grid.H <= 0 {
			return fmt.Errorf("grid.h 必须大于 0")
		}
	}
	switch c.Type {
	case "table":
		return validateTableProps(c.Props, db)
	case "form":
		return validateFormProps(c.Props, db)
	case "chart":
		return validateChartProps(c.Props, db)
	case "statistic":
		return validateStatisticProps(c.Props, db)
	case "button":
		return validateButtonProps(c.Props)
	}
	return nil
}

// hasCycle 从 childID 沿 parentId 链上溯，检测是否回到 childID。
func hasCycle(childID, parentID string, compIndex map[string]*Component) bool {
	visited := map[string]bool{childID: true}
	cur := parentID
	for cur != "" {
		if visited[cur] {
			return true
		}
		visited[cur] = true
		parent, ok := compIndex[cur]
		if !ok || parent.ParentID == nil || *parent.ParentID == "" {
			return false
		}
		cur = *parent.ParentID
	}
	return false
}
func validateTableProps(props map[string]any, db *sql.DB) error {
	ds, ok := props["dataSource"]
	if !ok {
		return nil // 未配置 dataSource 不阻塞保存
	}
	dsStr, ok := ds.(string)
	if !ok || dsStr == "" {
		return nil // 空 dataSource 视为未配置
	}
	if err := collectionExists(db, dsStr); err != nil {
		return fmt.Errorf("表格组件 dataSource=%s: %w", dsStr, err)
	}
	return nil
}

func validateFormProps(props map[string]any, db *sql.DB) error {
	ds, ok := props["dataSource"]
	if !ok {
		return nil // 未配置不阻塞保存
	}
	dsStr, ok := ds.(string)
	if !ok || dsStr == "" {
		return nil
	}
	if err := collectionExists(db, dsStr); err != nil {
		return fmt.Errorf("表单组件 dataSource=%s: %w", dsStr, err)
	}
	return nil
}

func validateChartProps(props map[string]any, db *sql.DB) error {
	ds, ok := props["dataSource"]
	if !ok {
		return nil // 未配置不阻塞保存
	}
	dsStr, ok := ds.(string)
	if !ok || dsStr == "" {
		return nil
	}
	if err := collectionExists(db, dsStr); err != nil {
		return fmt.Errorf("图表组件 dataSource=%s: %w", dsStr, err)
	}
	return nil
}

func validateStatisticProps(props map[string]any, db *sql.DB) error {
	ds, ok := props["dataSource"]
	if !ok {
		return nil
	}
	dsStr, ok := ds.(string)
	if !ok || dsStr == "" {
		return nil
	}
	if err := collectionExists(db, dsStr); err != nil {
		return fmt.Errorf("统计卡片组件 dataSource=%s: %w", dsStr, err)
	}
	return nil
}

func validateButtonProps(props map[string]any) error {
	if _, ok := props["label"]; !ok {
		return fmt.Errorf("按钮组件缺少 label")
	}
	return nil
}

// validateEvents 校验 DSL 中的事件定义。
func validateEvents(events []Event, components []Component) error {
	seen := make(map[string]bool)
	compIDs := make(map[string]bool)
	for _, c := range components {
		compIDs[c.ID] = true
	}
	for _, ev := range events {
		if ev.Name == "" {
			return fmt.Errorf("事件名不能为空")
		}
		if seen[ev.Name] {
			return fmt.Errorf("事件名重复: %s", ev.Name)
		}
		seen[ev.Name] = true
		for j, action := range ev.Actions {
			if !validActionTypes[action.Type] {
				return fmt.Errorf("事件[%s] 动作[%d] 不支持的类型: %s", ev.Name, j, action.Type)
			}
			if action.Target != "" && !compIDs[action.Target] {
				return fmt.Errorf("事件[%s] 动作[%d] 引用的组件不存在: %s", ev.Name, j, action.Target)
			}
		}
	}
	return nil
}

func collectionExists(db *sql.DB, apiSlug string) error {
	var count int64
	err := db.QueryRow("SELECT COUNT(*) FROM "+baas.TableCollections+" WHERE api_slug = ?", apiSlug).Scan(&count)
	if err != nil {
		return fmt.Errorf("查询集合失败: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("集合 %s 不存在", apiSlug)
	}
	return nil
}
