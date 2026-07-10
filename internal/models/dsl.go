package models

// PageDSL 页面 DSL（Domain Specific Language）——以 JSON 格式描述页面的完整结构。
// 存储在 Page.DraftDSL / Page.PublishedDSL 字段中。
type PageDSL struct {
	Version    int          `json:"version"`
	Layout     LayoutConfig `json:"layout"`
	Components []Component  `json:"components"`
	Events     []Event      `json:"events,omitempty"`   // 事件定义（组件间通信）
	Triggers   []any        `json:"triggers,omitempty"` // 已废弃，由 events 替代
}

// LayoutConfig 画布布局配置。
type LayoutConfig struct {
	Columns   int `json:"columns"`   // 网格总列数，默认 12
	RowHeight int `json:"rowHeight"` // 行高 px，默认 40
	Gutter    int `json:"gutter"`    // 间距 px，默认 12
}

// Component 页面中的一个组件节点。
type Component struct {
	ID       string         `json:"id"`                 // 唯一 ID，前端生成，如 "c_1"、"c_2"
	Type     string         `json:"type"`               // "table" | "form" | "chart" | "statistic" | "button" | "dialog"
	Grid     GridPosition   `json:"grid"`               // 画布网格位置（子组件为零值）
	Props    map[string]any `json:"props"`              // 组件属性（按组件类型自由定义）
	ParentID *string        `json:"parentId,omitempty"` // 所属容器组件 ID，nil = 顶层组件
	Slot     *string        `json:"slot,omitempty"`     // 所属容器插槽名，nil = 容器默认插槽
}

// GridPosition 组件在网格画布中的位置和尺寸。
type GridPosition struct {
	X float64 `json:"x"` // 列偏移（0-based，支持子网格 0.25 步进）
	Y float64 `json:"y"` // 行偏移（0-based，支持子网格 0.25 步进）
	W float64 `json:"w"` // 占列数（1–12，支持子网格 0.25 步进）
	H float64 `json:"h"` // 占行数（支持子网格 0.25 步进）
}

// Event 事件定义，描述组件间通信的事件名和触发动作。
type Event struct {
	Name    string        `json:"name"`           // 事件名（组件通过此名称触发）
	Label   string        `json:"label,omitempty"` // 人类可读标签（编辑器展示）
	Actions []EventAction `json:"actions"`         // 触发后执行的动作列表
}

// EventAction 事件触发后执行的单个动作。
type EventAction struct {
	Type   string         `json:"type"`             // 动作类型：reload/refresh/toggle/setProp/emit
	Target string         `json:"target,omitempty"` // 目标组件 ID
	Params map[string]any `json:"params,omitempty"` // 动作参数
}
