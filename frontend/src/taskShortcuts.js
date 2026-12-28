import { ref } from 'vue'

const storageKey = 'prompttree.taskShortcuts'
export const defaults = {
  save: { enabled: false, combo: 'Ctrl+S' },
  copy: { enabled: true, combo: 'Ctrl+Shift+C' }
}
const actions = Object.keys(defaults)
const pattern = /^(?:Ctrl\+(?:Alt\+)?|Alt\+)(?:Shift\+)?(?:[A-Z0-9]|Enter|F(?:[1-9]|1[0-2]))$/

function load() {
  try {
    const saved = JSON.parse(localStorage.getItem(storageKey))
    if (actions.every(id => typeof saved?.[id]?.enabled === 'boolean' &&
      typeof saved[id].combo === 'string' && pattern.test(saved[id].combo)) &&
      saved.save.combo !== saved.copy.combo) return saved
  } catch { /* 使用默认设置 */ }
  return defaults
}

export const taskShortcuts = ref(load())

export function updateShortcuts(next = defaults) {
  if (next.save.combo === next.copy.combo) return '两个操作不能使用相同的快捷键。'
  taskShortcuts.value = next
  try {
    localStorage.setItem(storageKey, JSON.stringify(next))
    return ''
  } catch {
    return '无法写入本地存储，本次修改仅在当前会话中生效。'
  }
}

export function shortcutCombo(event) {
  if (event.getModifierState?.('AltGraph') || (event.ctrlKey && event.metaKey)) return ''
  const ctrl = event.ctrlKey || event.metaKey
  if (!ctrl && !event.altKey) return ''
  // Shift + 数字可能产生标点；按数字键位记录。
  const key = /^Digit\d$/.test(event.code) ? event.code.slice(-1)
    : event.key.length === 1 ? event.key.toUpperCase() : event.key
  const combo = [ctrl && 'Ctrl', event.altKey && 'Alt', event.shiftKey && 'Shift', key]
    .filter(Boolean).join('+')
  return pattern.test(combo) ? combo : ''
}

export function matchTaskShortcut(event) {
  const combo = shortcutCombo(event)
  return actions.find(id => {
    const binding = taskShortcuts.value[id]
    return binding.enabled && binding.combo === combo
  })
}

export function shortcutTitle(id, title) {
  const { enabled, combo } = taskShortcuts.value[id]
  return enabled ? `${title} (${combo})` : title
}
