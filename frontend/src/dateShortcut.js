export function isDateShortcut(event) {
  return !event.defaultPrevented && !event.isComposing && event.keyCode !== 229 &&
    event.altKey && !event.ctrlKey && !event.metaKey && !event.shiftKey &&
    !event.getModifierState?.('AltGraph') &&
    (event.key === 't' || event.key === 'T' || event.code === 'KeyT')
}

export function localDate() {
  const now = new Date()
  const year = String(now.getFullYear()).padStart(4, '0')
  const month = String(now.getMonth() + 1).padStart(2, '0')
  const day = String(now.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

const pending = new WeakMap()

function finishFallback({ type, target }) {
  const previous = pending.get(target)
  pending.delete(target)
  target.removeEventListener('change', finishFallback)
  target.removeEventListener('blur', finishFallback)
  if (type === 'blur' && target.value !== previous) {
    target.dispatchEvent(new Event('change', { bubbles: true }))
  }
}

export function insertDate(event) {
  if (!isDateShortcut(event)) return
  const field = event.target
  if (!(field instanceof HTMLInputElement || field instanceof HTMLTextAreaElement) ||
    field.readOnly || field.matches(':disabled') || field.composing) return

  const { selectionStart: start, selectionEnd: end, value, maxLength } = field
  if (start == null || end == null) return
  event.preventDefault()
  event.stopImmediatePropagation()

  const date = localDate()
  if (maxLength >= 0 && value.length - (end - start) + date.length > maxLength) return
  if (document.execCommand('insertText', false, date)) return

  // 回退编辑不产生原生 change，等失焦再提交，避免重复提交或覆盖 Esc 取消。
  if (!pending.has(field)) {
    pending.set(field, value)
    field.addEventListener('change', finishFallback)
    field.addEventListener('blur', finishFallback)
  }
  field.setRangeText(date, start, end, 'end')
  field.dispatchEvent(new Event('input', { bubbles: true }))
}
