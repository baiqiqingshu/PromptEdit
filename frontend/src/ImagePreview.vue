<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import { Image as ImageIcon, ImageOff, Loader2, X } from 'lucide-vue-next'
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
      <span :title="path">{{ path.split(/[\\/]/).pop() }}</span>
      <button autofocus aria-label="关闭预览" title="关闭 (Esc)" @click="dialog.close()">
        <X :size="18" />
      </button>
    </header>
    <div class="stage">
      <img v-if="src" :src="src" :alt="path" @error="fail()" />
      <div v-else-if="error" role="alert"><ImageOff :size="28" />{{ error }}</div>
      <span v-else role="status"><Loader2 :size="24" />正在读取图片…</span>
    </div>
    <footer>{{ path }}</footer>
  </dialog>
</template>

<style scoped>
dialog {
  --focus: #abc6ff;
  --scroll-thumb: #647797;
  --scroll-hover: #90a4c6;
  width: min(1120px, 92vw);
  height: 88vh;
  padding: 0;
  border: none;
  border-radius: 14px;
  color: #f4f7ff;
  background: var(--nav);
  box-shadow: 0 24px 80px #050e2366, 0 0 0 1px #ffffff24;
}
dialog[open] { display: grid; grid-template-rows: auto minmax(0, 1fr) auto; }
dialog::backdrop { background: #09152db3; backdrop-filter: blur(4px); }
header, button { display: flex; align-items: center; }
header { min-width: 0; gap: 10px; height: 60px; padding: 0 18px; }
header > svg { flex: none; color: #a7c1ff; }
strong { flex: none; font-size: 15px; }
header span {
  margin-left: 6px; padding-left: 16px; border-left: 1px solid #ffffff30;
  color: #c3d1eb; overflow: hidden; white-space: nowrap; text-overflow: ellipsis;
}
button { flex: none; margin-left: auto; padding: 8px; border-radius: 8px; background: #ffffff10; }
button:hover { background: #ffffff24; }
.stage {
  display: grid;
  place-items: center;
  grid-template: 100% / 100%;
  background: #0b162d;
  border-block: 1px solid #ffffff17;
  color: #bac9e4;
}
img { width: 100%; height: 100%; object-fit: contain; }
[role="alert"], [role="status"] { display: grid; justify-items: center; gap: 12px; padding: 20px; }
[role="alert"] svg { color: var(--warm); }
@media (prefers-reduced-motion: no-preference) {
  [role="status"] svg { animation: spin 1s linear infinite; }
}
@keyframes spin { to { transform: rotate(360deg); } }
footer, [role="alert"] { overflow-wrap: anywhere; overflow: auto; max-height: 100%; }
footer { padding: 12px 18px; max-height: 18vh; color: #bac9e4; font-size: 13px; white-space: pre-wrap; user-select: text; }
</style>
