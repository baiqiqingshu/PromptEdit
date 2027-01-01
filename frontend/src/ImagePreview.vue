<script setup>
import { computed, defineAsyncComponent, onErrorCaptured, onMounted, onUnmounted, ref } from 'vue'
import { Copy, FileText, Folder, Globe, Image as ImageIcon, ImageOff, Loader2, X } from 'lucide-vue-next'
import { isDirectoryPath, isWebLink, previewPath, previewType } from './imagePaths.js'

const TextPreview = defineAsyncComponent(() => import('./TextPreview.vue'))
const dialog = ref(null)
const path = ref('')
const src = ref('')
const image = ref(null)
const imageReady = ref(false)
const copying = ref(false)
const copyMessage = ref('')
let copyTimer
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
  clearTimeout(copyTimer)
  imageReady.value = false
  copying.value = false
  copyMessage.value = ''
  path.value = ''
  src.value = ''
  text.value = null
  raw.value = false
  error.value = ''
}

async function copyImage() {
  const img = image.value
  if (!dialog.value?.open || !imageReady.value || !img || copying.value) return
  const id = request
  clearTimeout(copyTimer)
  copying.value = true
  copyMessage.value = '正在复制…'
  try {
    // Wails' clipboard bridge is text-only. WebView2 accepts PNG for all preview formats.
    if (!navigator.clipboard?.write || !window.ClipboardItem) {
      copyMessage.value = '当前环境不支持复制图片'
      return
    }
    const canvas = document.createElement('canvas')
    canvas.width = img.naturalWidth
    canvas.height = img.naturalHeight
    canvas.getContext('2d').drawImage(img, 0, 0)
    // Start the clipboard write during the user gesture, before encoding finishes.
    const png = new Promise((resolve, reject) => {
      canvas.toBlob(blob => blob ? resolve(blob) : reject(new Error()), 'image/png')
    })
    await navigator.clipboard.write([new ClipboardItem({ 'image/png': png })])
    if (id === request) copyMessage.value = '图片已复制'
  } catch {
    if (id === request) copyMessage.value = '复制图片失败，请重试'
  } finally {
    if (id === request) {
      copying.value = false
      copyTimer = setTimeout(() => { copyMessage.value = '' }, 2500)
    }
  }
}

function copyShortcut(event) {
  if (!dialog.value?.open || !isImage.value || event.defaultPrevented || event.isComposing ||
      !event.ctrlKey || event.altKey || event.shiftKey || event.metaKey || event.key.toLowerCase() !== 'c') return
  // Keep native copy for a selected file path.
  if (selected(dialog.value.querySelector('footer'))) return
  event.preventDefault()
  event.stopPropagation()
  if (!event.repeat) copyImage()
}

function fail(message) {
  src.value = ''
  error.value = message || (isImage.value ? '无法预览图片，请检查文件是否存在或已损坏。' : '无法预览文本文件。')
}

onErrorCaptured(() => {
  if (dialog.value?.open && !isImage.value) fail('文本预览加载或渲染失败。')
  return false
})

const actions = ref(null)
const destination = ref('')
const web = computed(() => isWebLink(destination.value))
const busy = ref(false)
const actionError = ref('')

async function act(copy) {
  if (busy.value || !actions.value.open) return
  const raw = destination.value
  const id = request
  busy.value = true
  actionError.value = ''
  try {
    if (copy) {
      if (window.runtime?.ClipboardSetText) {
        if (!await window.runtime.ClipboardSetText(raw)) throw new Error()
      } else await navigator.clipboard.writeText(raw)
    } else if (isWebLink(raw)) {
      await window.go.main.App.OpenWebLink(raw)
    } else if (isDirectoryPath(raw)) {
      await window.go.main.App.OpenDirectory(raw)
    } else return
    if (request === id) actions.value?.close()
  } catch (reason) {
    if (request === id) actionError.value = copy ? '复制失败，请手动复制。' :
      reason?.message || String(reason || '打开失败，请检查目标。')
  } finally {
    if (request === id) busy.value = false
  }
}

function clickTarget(event) {
  const el = event.target
  if (el.closest?.('.rich-body .tiptap')) {
    return el.closest('a[href]') || el.closest('[data-preview-path], [data-link-target]')
  }
  return el.closest?.('.image-links button')
}

function selected(target) {
  const selection = window.getSelection()
  return selection && !selection.isCollapsed && selection.containsNode(target, true)
}

// Observe only: ProseMirror still handles selection and drag/drop normally.
let press
function pointerDown(event) {
  const target = clickTarget(event)
  press = target && { x: event.clientX, y: event.clientY, skip: selected(target) }
}
function moved(event) {
  return Math.hypot(event.clientX - press.x, event.clientY - press.y) > 5
}
function pointerMove(event) {
  if (press && event.buttons && moved(event)) press.skip = true
}
function cancelPress() {
  if (press) press.skip = true
}

function click(event) {
  const target = clickTarget(event)
  const skip = press && event.detail !== 0 && (press.skip || moved(event))
  press = null
  if (!target) return
  const anchor = target.matches('a[href]')
  const prevented = event.defaultPrevented
  // Block WebView navigation even for invalid schemes, modified and middle clicks.
  if (anchor) event.preventDefault()
  if (prevented || event.type !== 'click' || event.button !== 0 || skip || selected(target) ||
      event.shiftKey || event.ctrlKey || event.metaKey || event.altKey ||
      dialog.value.open || actions.value.open) return

  const raw = anchor ? target.getAttribute('href') : target.dataset.linkTarget
  if (raw != null) {
    if (!isWebLink(raw) && (anchor || !isDirectoryPath(raw))) return
    event.preventDefault()
    request++
    destination.value = raw
    busy.value = false
    actionError.value = ''
    actions.value.showModal()
    return
  }
  const file = previewPath(target.dataset.previewPath)
  if (!file) return
  event.preventDefault()
  preview(file)
}

async function preview(file) {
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

const listeners = { pointerdown: pointerDown, pointermove: pointerMove, pointercancel: cancelPress,
  dragstart: cancelPress, click, auxclick: click, keydown: copyShortcut }
onMounted(() => {
  for (const [name, fn] of Object.entries(listeners)) document.addEventListener(name, fn, true)
})
onUnmounted(() => {
  for (const [name, fn] of Object.entries(listeners)) document.removeEventListener(name, fn, true)
  clear()
})
</script>

<template>
  <dialog ref="actions" class="actions" aria-labelledby="target-heading" @keydown.stop>
    <header>
      <component :is="web ? Globe : Folder" :size="18" />
      <strong id="target-heading">{{ web ? '网页链接' : '本地目录' }}</strong>
    </header>
    <div class="destination" dir="ltr">{{ destination }}</div>
    <div v-if="actionError" role="alert">{{ actionError }}</div>
    <footer>
      <button autofocus @click="actions.close()">取消</button>
      <button :disabled="busy" @click="act(true)">复制</button>
      <button class="open" :disabled="busy" @click="act(false)">
        {{ web ? '在浏览器打开' : '在资源管理器打开' }}
      </button>
    </footer>
  </dialog>
  <dialog ref="dialog" :aria-label="title" @close="!dialog.open && clear()">
    <header>
      <component :is="isImage ? ImageIcon : FileText" :size="18" />
      <strong>{{ title }}</strong>
      <span :title="path">{{ path.split(/[\\/]/).pop() }}</span>
      <template v-if="isImage">
        <small aria-live="polite">{{ copyMessage }}</small>
        <button class="copy-image" title="复制图片 (Ctrl+C)" aria-keyshortcuts="Control+C"
          :disabled="!imageReady || copying" @click="copyImage">
          <Copy :size="16" />复制图片
        </button>
      </template>
      <div v-if="text && !error && !tooLong && type !== 'plaintext'" role="group" aria-label="显示模式">
        <button :aria-pressed="!raw" @click="raw = false">{{ type === 'markdown' ? 'Markdown' : '代码高亮' }}</button>
        <button :aria-pressed="raw" @click="raw = true">原文</button>
      </div>
      <button autofocus aria-label="关闭预览" title="关闭 (Esc)" @click="dialog.close()">
        <X :size="18" />
      </button>
    </header>
    <div class="stage">
      <img v-if="src" ref="image" :src="src" :alt="path" @load="imageReady = true" @error="fail()" />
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
.copy-image { gap: 6px; font-size: 13px; }
.copy-image:disabled { opacity: .6; cursor: default; }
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
.actions { width: min(460px, 92vw); height: auto; }
.actions[open] { display: block; }
.destination {
  padding: 14px 18px; background: #0b162d; white-space: pre-wrap; user-select: text;
  overflow-wrap: anywhere; max-height: 40vh; overflow: auto;
}
.actions [role="alert"] { color: var(--warm); padding: 12px 18px 0; }
.actions footer { display: flex; gap: 8px; justify-content: flex-end; flex-wrap: wrap; color: inherit; }
.actions .open { background: #385b99; }
.actions .open:hover { background: #456eb8; }
.actions button:disabled { opacity: .6; }
</style>
