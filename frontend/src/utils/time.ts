/**
 * 将 UTC ISO 时间字符串转为北京时间（UTC+8）并格式化为 YYYY-MM-DD HH:mm:ss。
 * 如果输入不是合法 ISO 时间，原样返回。
 */
export function formatTime(iso: string | undefined | null): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (isNaN(d.getTime())) return iso
  // 转为北京时间 (UTC+8)
  const beijing = new Date(d.getTime() + 8 * 60 * 60 * 1000)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${beijing.getUTCFullYear()}-${pad(beijing.getUTCMonth() + 1)}-${pad(beijing.getUTCDate())} ${pad(beijing.getUTCHours())}:${pad(beijing.getUTCMinutes())}:${pad(beijing.getUTCSeconds())}`
}

/**
 * 格式化业务数据值：若为 ISO 日期字符串或 Unix 时间戳则格式化，否则返回原值字符串。
 */
export function formatValue(val: any): string {
  if (typeof val === 'string' && /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}/.test(val)) {
    return formatTime(val)
  }
  // Unix 时间戳（秒或毫秒）
  if (typeof val === 'number' || (typeof val === 'string' && /^\d{10,13}$/.test(val))) {
    const n = typeof val === 'string' ? parseInt(val, 10) : val
    // 秒级时间戳（10位）转为毫秒
    const ms = n < 1e12 ? n * 1000 : n
    const d = new Date(ms)
    if (!isNaN(d.getTime())) {
      return formatTime(d.toISOString())
    }
  }
  return String(val ?? '')
}
