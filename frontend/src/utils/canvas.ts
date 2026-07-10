// 共享的画布坐标转换工具。
// 设计坐标系（vs=1）：1104px 宽画布。发布时 vs=wrapperWidth/1104 缩放所有坐标。

export interface LayoutConfig { columns: number; rowHeight: number; gutter: number }
export const DEFAULT_LAYOUT: LayoutConfig = { columns: 12, rowHeight: 40, gutter: 12 }

const CELL_W = 80

export function getLayout(dsl: any): LayoutConfig {
  return {
    columns: dsl?.layout?.columns ?? DEFAULT_LAYOUT.columns,
    rowHeight: dsl?.layout?.rowHeight ?? DEFAULT_LAYOUT.rowHeight,
    gutter: dsl?.layout?.gutter ?? DEFAULT_LAYOUT.gutter,
  }
}

export function colToPx(col: number, layout: LayoutConfig, vs = 1): number {
  return Math.round(col * (layout.gutter + CELL_W) * vs)
}

export function rowToPx(row: number, layout: LayoutConfig, vs = 1): number {
  return Math.round(row * (layout.rowHeight + layout.gutter) * vs)
}

export function widthToPx(w: number, layout: LayoutConfig, vs = 1): number {
  return Math.round(colToPx(w, layout, vs) - layout.gutter * vs)
}

export function heightToPx(h: number, layout: LayoutConfig, vs = 1): number {
  return Math.round(rowToPx(h, layout, vs) - layout.gutter * vs)
}

export function canvasPxW(layout: LayoutConfig, vs = 1): number {
  return colToPx(layout.columns, layout, vs)
}

export function canvasPxH(components: any[], layout: LayoutConfig, vs = 1): number {
  let maxBottom = 600 * vs
  for (const comp of components) {
    const bottom = rowToPx((comp.grid?.y ?? 0) + (comp.grid?.h ?? 1), layout, vs)
    if (bottom > maxBottom) maxBottom = bottom
  }
  return Math.round(maxBottom + layout.gutter * vs)
}

export function compStyle(comp: any, layout: LayoutConfig, vs = 1): Record<string, string> {
  const gx = comp.grid?.x ?? 0; const gy = comp.grid?.y ?? 0
  const gw = comp.grid?.w ?? 1; const gh = comp.grid?.h ?? 1
  return {
    left: colToPx(gx, layout, vs) + 'px',
    top: rowToPx(gy, layout, vs) + 'px',
    width: widthToPx(gw, layout, vs) + 'px',
    minHeight: heightToPx(gh, layout, vs) + 'px',
    zIndex: '1',
  }
}
