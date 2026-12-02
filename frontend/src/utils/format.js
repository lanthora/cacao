const UNITS = ['B', 'KB', 'MB', 'GB', 'TB', 'PB', 'EB']

export const formatBytes = (value) => {
  let size = Number(value)
  if (!Number.isFinite(size) || size < 0) return '—'
  let unit = 0
  while (size >= 1024 && unit < UNITS.length - 1) {
    size /= 1024
    unit += 1
  }
  return `${size.toFixed(3)} ${UNITS[unit]}`
}
