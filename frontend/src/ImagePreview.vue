<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import { Image as ImageIcon, ImageOff, X } from 'lucide-vue-next'
import { imagePath } from './imagePaths.js'

const dialog = ref(null)
const path = ref('')
const src = ref('')
const error = ref('')
let request = 0

function clear() {
  request++
  path.value = ''
  src.value = ''
  error.value = ''
}

function fail(message) {
  src.value = ''
  error.value = message || '无法预览图片，请检查文件是否存在或已损坏。'
}

async function preview(event) {
  const target = event.target.closest?.('[data-image-path]')
  if (!target || dialog.value.open || event.defaultPrevented) return
  const selection = window.getSelection()
  if (selection && !selection.isCollapsed && selection.containsNode(target, true)) return
  const file = imagePath(target.dataset.imagePath)
  if (!file) return

  event.preventDefault()
  clear()
  const id = request
  path.value = file
  dialog.value.showModal()
  try {
    const data = await window.go.main.App.PreviewImage(file)
    if (id !== request || !dialog.value?.open) return
    if (typeof data === 'string' && data.startsWith('data:image/')) src.value = data
    else fail()
  } catch (reason) {
    if (id === request) fail(reason?.message || reason)
  }
}

onMounted(() => document.addEventListener('click', preview))
onUnmounted(() => {
  document.removeEventListener('click', preview)
  clear()
})
</script>

<template>
  <dialog ref="dialog" aria-label="图片预览" @close="!dialog.open && clear()">
    <header>
      <ImageIcon :size="18" />
      <strong>图片预览</strong>
      <button autofocus aria-label="关闭预览" title="关闭 (Esc)" @click="dialog.close()">
        <X :size="18" />
      </button>
    </header>
    <div class="stage">
      <img v-if="src" :src="src" :alt="path" @error="fail()" />
      <div v-else-if="error" role="alert"><ImageOff :size="28" />{{ error }}</div>
      <span v-else role="status">正在读取图片…</span>
    </div>
    <footer>{{ path }}</footer>
  </dialog>
</template>

<style scoped>
dialog {
  width: min(1120px, 92vw);
  height: 88vh;
  padding: 0;
  border: none;
  border-radius: 16px;
  color: var(--ink);
  box-shadow: 0 24px 80px #091c1855;
}
dialog[open] { display: grid; grid-template-rows: auto minmax(0, 1fr) auto; }
dialog::backdrop { background: #10252099; backdrop-filter: blur(5px); }
header, button { display: flex; align-items: center; }
header { gap: 9px; padding: 11px 16px; color: var(--accent); }
button { margin-left: auto; padding: 7px; border-radius: 8px; color: var(--muted); }
button:hover { color: var(--ink); background: var(--soft); }
.stage {
  display: grid;
  place-items: center;
  grid-template: 100% / 100%;
  background: var(--panel);
  border-block: 1px solid var(--line);
  color: var(--muted);
}
img { width: 100%; height: 100%; object-fit: contain; }
[role="alert"] { display: grid; justify-items: center; gap: 12px; padding: 20px; color: #922e20; }
footer, [role="alert"] { overflow-wrap: anywhere; overflow: auto; max-height: 100%; }
footer { padding: 12px 18px; max-height: 18vh; color: var(--muted); font-size: 13px; white-space: pre-wrap; }
</style>
