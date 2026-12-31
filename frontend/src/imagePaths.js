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

export function isWebLink(raw) {
  if (!/^https?:\/\/[^/\\?#]/i.test(raw) || /[\s\\\x00-\x1f\x7f]/.test(raw)) return false
  try {
    return !!new URL(raw).hostname
  } catch {
    return false
  }
}

// Only drive-rooted local paths. File existence and directory checks belong to OpenDirectory.
export function isDirectoryPath(raw) {
  return /^[a-z]:[\\/][^:*?"<>|\x00-\x1f\uFFFC]*$/i.test(raw)
}

const label = /^[^:：\\/<>"]+[:：]\s*(?="?[a-z]:[\\/])/i
const webToken = /!?\[([^\[\]\n]*)\]\(\s*<?((?:[^\s<>()]|\([^\s()]*\))*)>?(?:\s+(?:"[^"]*"|'[^']*'))?\s*\)|https?:\/\/[^\s<>"`，。；！？、：“”‘’《》【】（）\uFFFC]+/gi

function trimWebToken(token) {
  // Leave balanced parentheses in e.g. wiki URLs, but not a surrounding pair.
  const balance = { ')': 0, ']': 0, '}': 0 }
  const closing = { '(': ')', '[': ']', '{': '}' }
  for (const ch of token) {
    if (closing[ch]) balance[closing[ch]]++
    else if (ch in balance) balance[ch]--
  }
  let end = token.length
  while (end) {
    const ch = token[end - 1]
    if (balance[ch] < 0) balance[ch]++
    else if (!/[.,;:!?'*]/.test(ch)) break
    end--
  }
  return token.slice(0, end)
}

// Offsets refer to the original line, for ProseMirror decorations only.
export function lineTargets(line) {
  const value = line.replace(sourcePrefix, '').replace(label, '').trim()
  const path = value.startsWith('"') && value.endsWith('"') ? value.slice(1, -1) : value
  if (isDirectoryPath(path)) {
    const kind = previewType(path) ? 'preview' : 'directory'
    const from = line.lastIndexOf(value)
    return [{ kind, path, from, to: from + value.length }]
  }

  const targets = []
  for (const match of line.matchAll(webToken)) {
    const [token, name, href] = match
    if (token.startsWith('!')) continue
    const path = href ?? trimWebToken(token)
    if (!isWebLink(path)) continue
    const from = match.index
    targets.push({ kind: 'web', path, name, from, to: from + (href ? token : path).length })
  }
  return targets
}

export function linkTargets(text) {
  const unique = new Map()
  for (const line of text.split(/\r\n?|\n/)) {
    for (const item of lineTargets(line)) {
      if (!unique.has(item.path)) unique.set(item.path, item)
    }
  }
  return [...unique.values()]
}

export function targetAttributes({ kind, path }) {
  if (kind === 'preview') {
    return { 'data-preview-path': path, title: previewType(path) === 'image' ? '点击预览图片' : '点击预览文本' }
  }
  return { 'data-link-target': path, title: kind === 'web' ? '网页链接' : '本地目录' }
}

export function imagePath(text) {
  const path = previewPath(text)
  return previewType(path) === 'image' ? path : ''
}

export function imagePaths(text) {
  if (typeof text !== 'string') return []
  return [...new Set(text.split(/\r\n?|\n/).map(imagePath).filter(Boolean))]
}
