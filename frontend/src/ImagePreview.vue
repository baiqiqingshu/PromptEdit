<script setup>
import { computed, defineAsyncComponent, onErrorCaptured, onMounted, onUnmounted, ref } from 'vue'
import { FileText, Image as ImageIcon, ImageOff, Loader2, X } from 'lucide-vue-next'
import { previewPath, previewType } from './imagePaths.js'

const TextPreview = defineAsyncComponent(() => import('./TextPreview.vue'))
const dialog = ref(null)
const path = ref('')
const src = ref('')
const text = ref(null)
const raw = ref(false)
const error = ref('')
const type = computed(() => path.value ? previewType(path.value) : 'plaintext')
const isImage = computed(() => type.value === 'image')
const title = computed(() => isImage.value ? '图片预览' : '文本预览')
const tooLong = computed(() => text.value?.length > 100000)
const language = computed(() => raw.value || tooLong.value ? 'plaintext' : type.value)
let request = 0

function clear() {
  request++
  path.value = ''
  src.value = ''
  text.value = null
  raw.value = false
  error.value = ''
}

function fail(message) {
  src.value = ''
  error.value = message || (isImage.value ? '无法预览图片，请检查文件是否存在或已损坏。' : '无法预览文本文件。')
}

onErrorCaptured(() => {
  if (dialog.value?.open && !isImage.value) fail('文本预览加载或渲染失败。')
  return false
})

async function preview(event) {
  const target = event.target.closest?.('[data-preview-path]')
  if (!target || dialog.value.open || event.defaultPrevented) return
  const selection = window.getSelection()
  if (selection && !selection.isCollapsed && selection.containsNode(target, true)) return
  const file = previewPath(target.dataset.previewPath)
  if (!file) return

  event.preventDefault()
  clear()
  const id = request
  path.value = file
  dialog.value.showModal()
  try {
    const app = window.go.main.App
    const data = await (isImage.value ? app.PreviewImage(file) : app.PreviewText(file))
    if (id !== request || !dialog.value?.open) return
    if (typeof data !== 'string') fail()
    else if (!isImage.value) text.value = data
    else if (data.startsWith('data:image/')) src.value = data
    else fail()
  } catch (reason) {
    if (id === request && dialog.value?.open) fail(reason?.message || reason)
  }
}

onMounted(() => document.addEventListener('click', preview))
onUnmounted(() => {
  document.removeEventListener('click', preview)
  clear()
})
</script>

<template>
  <dialog ref="dialog" :aria-label="title" @close="!dialog.open && clear()">
    <header>
      <component :is="isImage ? ImageIcon : FileText" :size="18" />
      <strong>{{ title }}</strong>
      <span :title="path">{{ path.split(/[\\/]/).pop() }}</span>
      <div v-if="text && !error && !tooLong && type !== 'plaintext'" role="group" aria-label="显示模式">
        <button :aria-pressed="!raw" @click="raw = false">{{ type === 'markdown' ? 'Markdown' : '代码高亮' }}</button>
        <button :aria-pressed="raw" @click="raw = true">原文</button>
      </div>
      <button autofocus aria-label="关闭预览" title="关闭 (Esc)" @click="dialog.close()">
        <X :size="18" />
      </button>
    </header>
    <div class="stage">
      <img v-if="src" :src="src" :alt="path" @error="fail()" />
      <div v-else-if="error" role="alert">
        <component :is="isImage ? ImageOff : FileText" :size="28" />{{ error }}
      </div>
      <span v-else-if="text === null" role="status"><Loader2 :size="24" />正在读取{{ isImage ? '图片' : '文本' }}…</span>
      <span v-else-if="text === ''" role="status">文件为空</span>
      <Suspense v-else>
        <TextPreview :text="text" :language="language" />
        <template #fallback><span role="status"><Loader2 :size="24" />正在加载预览…</span></template>
      </Suspense>
    </div>
    <footer><b v-if="tooLong && !error">文本超过 100000 字符，仅显示原文。</b>{{ path }}</footer>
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
  flex: 1; margin-left: 6px; padding-left: 16px; border-left: 1px solid #ffffff30;
  color: #c3d1eb; overflow: hidden; white-space: nowrap; text-overflow: ellipsis;
}
[role="group"] { display: flex; gap: 3px; font-size: 13px; }
button { flex: none; padding: 8px; border-radius: 8px; background: #ffffff10; }
button:hover { background: #ffffff24; }
button[aria-pressed="true"] { background: #385b99; color: white; }
.stage {
  display: grid;
  min-width: 0;
  overflow: hidden;
  grid-template: 100% / 100%;
  background: #0b162d;
  border-block: 1px solid #ffffff17;
  color: #bac9e4;
}
img { width: 100%; height: 100%; object-fit: contain; }
[role="alert"], [role="status"] { place-self: center; display: grid; justify-items: center; gap: 12px; padding: 20px; }
[role="alert"] svg { color: var(--warm); }
@media (prefers-reduced-motion: no-preference) {
  [role="status"] svg { animation: spin 1s linear infinite; }
}
@keyframes spin { to { transform: rotate(360deg); } }
footer, [role="alert"] { overflow-wrap: anywhere; overflow: auto; max-height: 100%; }
footer { padding: 12px 18px; max-height: 18vh; color: #bac9e4; font-size: 13px; white-space: pre-wrap; user-select: text; }
footer b { display: block; color: var(--warm); }
</style>
