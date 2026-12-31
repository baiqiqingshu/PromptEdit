import { ref } from 'vue'

export const storageInfo = ref(null)

function sessionKey(key) {
  const dir = storageInfo.value?.dir
  if (typeof dir !== 'string' || !dir.trim()) return null
  const windows = /^(?:[a-z]:[\\/]|[\\/]{2})/i.test(dir) || /^Win/i.test(globalThis.navigator?.platform || '')
  let path = windows ? dir.replaceAll('\\', '/').toLowerCase() : dir
  path = path.replace(/([^/])\/{2,}/g, '$1/').replace(/\/+$/, '') || '/'
  return `prompttree.session:${encodeURIComponent(path)}:${key}`
}

export function readSession(key, fallback) {
  try {
    const name = sessionKey(key)
    const raw = name && localStorage.getItem(name)
    return raw == null ? fallback : JSON.parse(raw)
  } catch {
    return fallback
  }
}

export function writeSession(key, value) {
  try {
    const name = sessionKey(key)
    if (name) localStorage.setItem(name, JSON.stringify(value))
  } catch { /* 会话存储不可用时不影响编辑 */ }
}
