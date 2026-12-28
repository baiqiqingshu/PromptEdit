<script setup>
import { ref } from 'vue'
import { Keyboard } from 'lucide-vue-next'
import { defaults, shortcutCombo, taskShortcuts, updateShortcuts } from './taskShortcuts.js'

const labels = { save: '存版本', copy: '复制并保存版本' }
const message = ref('')

function change(id, patch) {
  const current = taskShortcuts.value
  message.value = updateShortcuts({ ...current, [id]: { ...current[id], ...patch } })
}

function record(event, id) {
  if (event.isComposing || event.keyCode === 229 || event.key === 'Tab') return
  event.preventDefault()
  if (event.repeat || ['Control', 'Meta', 'Alt', 'Shift', 'AltGraph'].includes(event.key)) return
  if (event.key === 'Escape') {
    message.value = ''
    event.target.blur()
    return
  }
  const combo = shortcutCombo(event)
  if (!combo) {
    message.value = '请使用下方说明中的组合键。'
    return
  }
  change(id, { combo })
  if (taskShortcuts.value[id].combo === combo) event.target.blur()
}
</script>

<template>
  <section>
    <div class="heading">
      <h2><Keyboard :size="18" />任务快捷键</h2>
      <button @click="message = updateShortcuts()">全部恢复默认</button>
    </div>
    <div v-for="(label, id) in labels" :key="id" class="binding">
      <label>
        <input type="checkbox" :checked="taskShortcuts[id].enabled"
          @change="change(id, { enabled: $event.target.checked })" />
        {{ label }}
      </label>
      <input readonly :aria-label="`${label}快捷键`" aria-describedby="shortcut-help"
        :value="taskShortcuts[id].combo" @keydown.stop="record($event, id)" />
      <button :aria-label="`${label}快捷键恢复默认`" @click="change(id, defaults[id])">恢复默认</button>
    </div>
    <p id="shortcut-help">勾选启用。点击输入框后按 Ctrl（或 ⌘）或 Alt 搭配字母、数字、Enter 或 F1–F12，可加 Shift。按 Esc 取消。</p>
    <p v-if="message" role="alert">{{ message }}</p>
  </section>
</template>

<style scoped>
.heading, h2, .binding, label { display: flex; align-items: center; gap: 7px; }
.heading { justify-content: space-between; }
h2 { margin: 0; font-size: 14px; font-weight: 600; }
h2 svg { color: var(--accent); }
.binding { margin-top: 7px; flex-wrap: wrap; }
label { min-width: 150px; cursor: pointer; }
input[type=checkbox] { width: 16px; height: 16px; margin: 0; cursor: pointer; }
button, input[readonly] { height: 29px; border: 1px solid var(--line); border-radius: 8px; padding: 0 9px; }
input[readonly] { width: 220px; max-width: 100%; cursor: pointer; }
button:hover, input[readonly]:focus { color: var(--accent); background: var(--soft); }
p { margin: 6px 0 0; color: var(--muted); }
[role=alert] { color: #922e20; }
</style>
