import { insideFence } from './codeBlock.js'

const maxImageSize = 32 * 1024 * 1024

function readImage(file) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onerror = reader.onabort = () => reject(new Error('读取图片失败'))
    reader.onload = () => {
      const data = reader.result.split(',', 2)[1]
      if (data) resolve(data)
      else reject(new Error('图片数据为空'))
    }
    reader.readAsDataURL(file)
  })
}

// Parse in an inert template: never mount clipboard HTML or load its images.
function htmlText(html) {
  const template = document.createElement('template')
  template.innerHTML = html.match(/<!--StartFragment-->([\s\S]*?)<!--EndFragment-->/i)?.[1] ?? html
  template.content.querySelectorAll('script, style, title, noscript, [hidden]').forEach(node => node.remove())
  template.content.querySelectorAll('br').forEach(node => node.replaceWith('\n'))
  const blocks = 'p, div, pre, li, tr, h1, h2, h3, h4, h5, h6, blockquote'
  for (const node of template.content.querySelectorAll(blocks)) {
    if (node.previousSibling?.textContent && !node.previousSibling.textContent.endsWith('\n')) node.before('\n')
    if (node.nextSibling && !node.nextSibling.textContent.startsWith('\n') && !node.textContent.endsWith('\n')) node.after('\n')
  }
  return template.content.textContent
}

export async function pasteBodyData(event, editor, field, insertPaths, notify) {
  // Both lists usually describe the same files and are only live during paste.
  const clipboard = event.clipboardData
  if (!clipboard) return
  const plain = clipboard.getData('text/plain')
  const html = clipboard.getData('text/html')
  const rich = html || clipboard.types?.includes('text/rtf')
  if (rich && (editor?.inCode() || (field && insideFence(field.value.slice(0, field.selectionStart))))) {
    const text = plain || htmlText(html)
    // Some rich selections also provide a bitmap. Prefer their text in code,
    // but let an image-only selection go through the path handler below.
    if (plain || text.trim()) {
      if (field && plain) return // Native textarea paste preserves undo.
      event.preventDefault()
      event.stopPropagation()
      if (editor) editor.insertText(text)
      else {
        field.setRangeText(text, field.selectionStart, field.selectionEnd, 'end')
        field.dispatchEvent(new Event('input', { bubbles: true }))
      }
      return
    }
  }
  const images = []
  const items = Array.from(clipboard.items || []).filter(item => item.kind === 'file')
  for (const item of items) {
    const file = item.getAsFile()
    if (file && (file.type || item.type)?.startsWith('image/')) images.push(file)
  }
  if (!images.length) {
    for (const file of Array.from(clipboard.files || [])) {
      if (file.type.startsWith('image/')) images.push(file)
    }
  }
  const files = items.length || clipboard.files?.length || clipboard.types?.includes('Files')
  // A directory-only clipboard can appear empty to WebView.
  const readPaths = window.go?.main?.App?.PastedFilePaths
  const empty = !plain && !html && !clipboard.types?.length
  if (!images.length && !(readPaths && (files || empty))) return
  event.preventDefault()
  event.stopPropagation()

  if (readPaths) {
    try {
      const originals = await readPaths()
      if (originals?.length) {
        if (insertPaths(originals) === false) notify('编辑位置已变化，未插入路径')
        return
      }
    } catch (error) {
      if (!images.length) return notify(`读取剪贴板路径失败：${error.message || error}`)
    }
  }
  if (!images.length) {
    if (files) notify('无法读取剪贴板文件路径')
    return
  }

  const paths = []
  const errors = new Set()
  for (const file of images) {
    if (file.size > maxImageSize) {
      errors.add('单张图片不能超过 32 MiB')
      continue
    }
    try {
      const data = await readImage(file)
      const path = await window.go.main.App.SavePastedImage(data)
      if (!path) throw new Error('未返回图片路径')
      paths.push(path)
    } catch (error) {
      errors.add(`保存图片失败：${error?.message || error}`)
    }
  }
  if (paths.length && insertPaths(paths) === false) {
    errors.add('编辑位置已变化，图片已保存但未插入')
  }
  notify(errors.size ? [...errors].join('；') : `已插入 ${paths.length} 张图片的路径`)
}
