import { shortcutCombo, taskShortcuts } from './taskShortcuts.js'

const combo = 'Ctrl+Alt+C'

export function codeBlockTitle(task = true) {
  const taken = task && Object.values(taskShortcuts.value).some(b => b.enabled && b.combo === combo)
  return '插入多行代码块（有选区时包裹选中文本）' + (taken ? '' : ` ${combo}`)
}

export function codeBlockKey(event, insert) {
  if (event.defaultPrevented || event.isComposing || event.keyCode === 229 ||
      shortcutCombo(event) !== combo) return false
  event.preventDefault()
  if (!event.repeat) insert()
  return true
}

export function fenceFor(text) {
  let width = 3
  for (const match of text.matchAll(/`{3,}/g)) width = Math.max(width, match[0].length + 1)
  return '`'.repeat(width)
}

// Don't split an existing fenced block with another pair of delimiters.
export function insideFence(prefix) {
  let fence = ''
  for (const line of prefix.split('\n')) {
    if (!fence) fence = line.match(/^ {0,3}(`{3,}(?=[^`]*$)|~{3,})/)?.[1] ?? ''
    else if (line.match(/^ {0,3}(`{3,}|~{3,})[ \t]*$/)?.[1].startsWith(fence)) fence = ''
  }
  return !!fence
}

export function wrapSourceCode(field) {
  const { value, selectionStart: start, selectionEnd: end } = field
  field.focus()
  if (insideFence(value.slice(0, start)) || (end !== start && insideFence(value.slice(0, end)))) return false
  const text = value.slice(start, end)
  const fence = fenceFor(text)
  const before = start && value[start - 1] !== '\n' ? '\n' : ''
  const after = end < value.length && value[end] !== '\n' ? '\n' : ''
  const opening = before + fence + '\n'
  field.setRangeText(opening + text + '\n' + fence + after, start, end, 'end')
  const caret = start + opening.length + text.length
  field.setSelectionRange(caret, caret)
  return true
}
