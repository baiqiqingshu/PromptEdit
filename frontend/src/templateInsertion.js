export const templateType = 'application/x-prompttree-template'

// The body stays in the originating editor. Even a matching MIME type from
// another window cannot supply text or replay an earlier drag.
export function startTemplateDrag(transfer, text) {
  const token = crypto.getRandomValues(new Uint32Array(4)).join('-')
  transfer.effectAllowed = 'copy'
  transfer.setData(templateType, token)
  return data => data.getData(templateType) === token ? text : null
}

// Chromium cannot hit-test the textarea's anonymous text node. Put a
// transparent, identically wrapped text node under the pointer just for
// this synchronous lookup, without touching the field's real selection.
export function sourceDropPoint(field, x, y) {
  const box = field.getBoundingClientRect()
  const style = getComputedStyle(field)
  const mirror = document.createElement('div')
  mirror.contentEditable = 'true'
  Object.assign(mirror.style, {
    position: 'fixed', opacity: '0', zIndex: '2147483647',
    top: `${box.top + field.clientTop - field.scrollTop}px`,
    left: `${box.left + field.clientLeft - field.scrollLeft}px`,
    width: `${field.clientWidth}px`, padding: style.padding,
    font: style.font, lineHeight: style.lineHeight, letterSpacing: style.letterSpacing,
    tabSize: style.tabSize, whiteSpace: style.whiteSpace, overflowWrap: style.overflowWrap,
    wordBreak: style.wordBreak, direction: style.direction
  })
  // Keep the final line measurable even when empty.
  const node = document.createTextNode(field.value + '\u200b')
  mirror.append(node)
  document.body.append(mirror)
  try {
    const bounds = mirror.getBoundingClientRect()
    let pos = field.value.length
    if (y < bounds.bottom - parseFloat(style.paddingBottom)) {
      const left = Math.max(bounds.left + 1, Math.min(x, bounds.right - 1))
      const top = Math.max(y, bounds.top + parseFloat(style.paddingTop) + 1)
      const caret = document.caretPositionFromPoint?.(left, top)
      const hit = caret ?? document.caretRangeFromPoint?.(left, top)
      if (!hit || (hit.offsetNode ?? hit.startContainer) !== node) return
      pos = Math.min(pos, hit.offset ?? hit.startOffset)
    }
    const range = document.createRange()
    range.setStart(node, pos)
    range.collapse(true)
    return { pos, rect: range.getBoundingClientRect() }
  } finally {
    mirror.remove()
  }
}
