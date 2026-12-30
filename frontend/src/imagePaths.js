import types from './previewTypes.json'

const absoluteFile = /^[a-z]:[\\/](?:[^\\/:*?"<>|\x00-\x1f]+[\\/])*[^\\/:*?"<>|\x00-\x1f]+\.([^./\\:*?"<>|\x00-\x1f]+)$/i
const images = new Set(['png', 'jpg', 'jpeg', 'gif', 'bmp', 'webp'])
const sourcePrefix = /^[ \t]*(?:(?:[-+*]|\d{1,9}[.)])[ \t]+)?(?:\[[ xX]\][ \t]+)?/

export function previewType(path) {
  if (typeof path !== 'string') return ''
  const ext = absoluteFile.exec(path)?.[1].toLowerCase()
  if (!ext) return ''
  if (images.has(ext)) return 'image'
  return Object.hasOwn(types, ext) ? types[ext] : ''
}

export function previewPath(text) {
  if (typeof text !== 'string' || /[\r\n]/.test(text)) return ''
  const line = text.trim()
  const path = line.startsWith('"') && line.endsWith('"') ? line.slice(1, -1) : line
  return previewType(path) ? path : ''
}

export function previewPaths(text) {
  if (typeof text !== 'string') return []
  const paths = text.split(/\r\n?|\n/).map(line => previewPath(line.replace(sourcePrefix, '')))
  return [...new Set(paths.filter(Boolean))]
}

export function imagePath(text) {
  const path = previewPath(text)
  return previewType(path) === 'image' ? path : ''
}

export function imagePaths(text) {
  if (typeof text !== 'string') return []
  return [...new Set(text.split(/\r\n?|\n/).map(imagePath).filter(Boolean))]
}
