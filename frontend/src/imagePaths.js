const absoluteImage = /^[a-z]:[\\/](?:[^\\/:*?"<>|\x00-\x1f]+[\\/])*[^\\/:*?"<>|\x00-\x1f]+\.(?:png|jpe?g|gif|bmp|webp)$/i

export function imagePath(text) {
  if (typeof text !== 'string' || /[\r\n]/.test(text)) return ''
  const line = text.trim()
  const path = line.startsWith('"') && line.endsWith('"') ? line.slice(1, -1) : line
  return absoluteImage.test(path) ? path : ''
}

export function imagePaths(text) {
  if (typeof text !== 'string') return []
  return [...new Set(text.split(/\r\n?|\n/).map(imagePath).filter(Boolean))]
}
