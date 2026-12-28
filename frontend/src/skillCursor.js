// Textareas have no DOM Range. Mirror the same wrapping and scroll offsets
// only when there is a menu to position.
function caretRect(field, end) {
  const box = field.getBoundingClientRect()
  const style = getComputedStyle(field)
  const mirror = document.createElement('div')
  Object.assign(mirror.style, {
    position: 'fixed', visibility: 'hidden', pointerEvents: 'none',
    top: `${box.top + field.clientTop - field.scrollTop}px`,
    left: `${box.left + field.clientLeft - field.scrollLeft}px`,
    width: `${field.clientWidth}px`, padding: style.padding,
    font: style.font, lineHeight: style.lineHeight, letterSpacing: style.letterSpacing,
    whiteSpace: style.whiteSpace, overflowWrap: style.overflowWrap, tabSize: style.tabSize
  })
  const marker = document.createElement('span')
  marker.textContent = field.value.slice(end) || '\u200b'
  mirror.append(field.value.slice(0, end), marker)
  document.body.append(mirror)
  const rect = marker.getClientRects()[0] || marker.getBoundingClientRect()
  mirror.remove()
  return rect
}

export function sourceSkillCursor(field, update) {
  if (!field || field !== document.activeElement || field.selectionStart !== field.selectionEnd) return
  const end = field.selectionEnd
  return {
    end,
    container: field,
    before: field.value.slice(0, end),
    after: field.value.slice(end, end + 1),
    rect: () => caretRect(field, end),
    replace(start, text) {
      field.setRangeText(text, start, end, 'end')
      update(field.value)
    }
  }
}
