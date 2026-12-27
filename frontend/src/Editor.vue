<script setup>
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  BookmarkPlus, Check, ChevronRight, Copy, Eye, FileText, Folder, History, Layers, Paperclip,
  Plus, Tag, X
} from 'lucide-vue-next'
import TemplatePanel from './TemplatePanel.vue'
import HistoryDialog from './HistoryDialog.vue'
import RichBody from './RichBody.vue'
import ImageLinks from './ImageLinks.vue'
import { pasteImages } from './imagePaste.js'

defineEmits(['templates'])
const { state, selected, select, patch, run, notify } = inject('workspace')
const id = selected.value.id
const root = ref(null)
const body = ref(null)
const rich = ref(null)
const modeKey = 'prompttree.bodyMode'
const source = ref(false)
try {
  source.value = localStorage.getItem(modeKey) === 'source'
} catch {
  // Storage may be disabled in the webview.
}
const titleModel = computed({ get: () => selected.value.title, set: title => patch({ title }) })
const bodyModel = computed({ get: () => selected.value.body, set: body => patch({ body }) })
const tagInput = ref(null)
const adding = ref(false)
const narrow = ref(false)
const drawer = ref(false)
const collapsed = ref(false)
const panelVisible = computed(() => narrow.value ? drawer.value : !collapsed.value)
const historyOpen = ref(false)
const preview = ref(null)
const previewDialog = ref(null)
const busy = ref(false)
const parent = computed(() => state.value.nodes.find(node => node.id === selected.value?.parentId))

/*! Adapted from DawnUI · 02 Instant · Copy Done (copy-done).
 * Required Notice: Copyright 2026 清晨方白晓 (Fang Baixiao in the morning)
 * PolyForm Noncommercial License 1.0.0 — see /DAWNUI-LICENSE.md.
 * Commercial use requires prior permission from the author.
 */
const copied = ref(false)
let copyTimer
function resetCopy() {
  clearTimeout(copyTimer)
  copied.value = false
}
watch(() => state.value.revision, () => {
  if (previewDialog.value?.open && !busy.value) {
    previewDialog.value.close()
    notify('工作区已更新，请重新预览后复制')
  }
})
const picking = ref(false)
const updated = computed(() => {
  const date = new Date(selected.value.updatedAt)
  return isNaN(date) ? '' : date.toLocaleString('zh-CN', {
    month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit'
  })
})
const current = () => root.value && selected.value?.id === id

function togglePanel() {
  if (narrow.value) drawer.value = !drawer.value
  else collapsed.value = !collapsed.value
}

async function addTag() {
  adding.value = true
  await nextTick()
  tagInput.value?.focus()
}

function commitTags(close = true) {
  if (!adding.value || !current()) return
  const input = tagInput.value
  const tags = new Set(selected.value.tags)
  for (const value of input.value.split(/[,，、\n]/)) {
    if (value.trim()) tags.add(value.trim())
  }
  if (tags.size !== selected.value.tags.length) patch({ tags: [...tags] })
  input.value = ''
  adding.value = !close
}

function tagKey(event) {
  if (event.isComposing || event.keyCode === 229) return
  if (event.key === 'Escape') adding.value = false
  else if (['Enter', ',', '，', '、'].includes(event.key)) {
    event.preventDefault()
    commitTags(false)
  }
}

function focusBody() {
  const editor = source.value ? body.value : rich.value
  editor?.focus()
}

function setSource(enabled) {
  source.value = enabled
  try {
    localStorage.setItem(modeKey, enabled ? 'source' : 'visual')
  } catch {
    // Switching still works without persistence.
  }
  nextTick(focusBody)
}

function blockTreeDrop(event) {
  if (!event.dataTransfer?.types.includes('application/x-prompttree-node')) return
  event.preventDefault()
  event.stopPropagation()
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'none'
}

function insertPaths(paths) {
  if (!current() || !paths?.length || historyOpen.value || preview.value !== null) return
  if (!source.value) return rich.value?.insertPaths(paths)
  // Mutate the live textarea before patching so saving never resets its selection.
  const field = body.value
  if (!field) return
  const start = field.selectionStart
  const end = field.selectionEnd
  const before = start && field.value[start - 1] !== '\n' ? '\n' : ''
  const after = end < field.value.length && field.value[end] !== '\n' ? '\n' : ''
  field.focus()
  field.setRangeText(before + paths.join('\n') + after, start, end, 'end')
  patch({ body: field.value })
}

function selectionPosition(field) {
  if (field) return [field.selectionStart, field.selectionEnd]
  const selection = document.getSelection()
  if (!selection?.rangeCount) return []
  return [selection.anchorNode, selection.anchorOffset, selection.focusNode, selection.focusOffset]
}

function pasteBody(event) {
  const field = body.value
  const editor = rich.value
  const value = bodyModel.value
  const focused = document.activeElement
  const position = selectionPosition(field)

  return pasteImages(event, paths => {
    // Never restore a stale selection or take focus back after an asynchronous save.
    if (!current() || historyOpen.value || preview.value !== null ||
        field !== body.value || editor !== rich.value || value !== bodyModel.value ||
        focused !== document.activeElement) return false
    const now = selectionPosition(field)
    if (!position.length || position.some((part, i) => part !== now[i])) return false
    insertPaths(paths)
  }, notify)
}

async function pickFiles() {
  if (picking.value) return
  picking.value = true
  try {
    insertPaths(await window.go.main.App.PickFiles())
  } catch (error) {
    notify(`无法选择文件：${error.message || error}`)
  } finally {
    picking.value = false
  }
}

let observer
onMounted(() => {
  observer = new ResizeObserver(([entry]) => {
    narrow.value = entry.contentRect.width < 760
    if (!narrow.value) drawer.value = false
  })
  observer.observe(root.value)
  window.runtime?.OnFileDrop?.((_x, _y, paths) => insertPaths(paths), true)
})
onBeforeUnmount(() => {
  resetCopy()
  observer?.disconnect()
  window.runtime?.OnFileDropOff?.()
})

async function action(type) {
  if (busy.value || !current()) return
  if (type === 'copy') resetCopy()
  busy.value = true
  try {
    const op = type === 'preview' ? 'preview' : 'snapshot'
    const result = await run({ op, id })
    // Preserve every newline, including the blank line between composed sections.
    const text = result.text.replace(/\r\n?/g, '\n')
    if (type === 'preview') {
      if (current()) {
        preview.value = text
        previewDialog.value.showModal()
      }
    } else if (type === 'save') {
      notify('已保存版本')
    } else {
      try {
        const clipboardText = /^Win/i.test(navigator.platform) ? text.replace(/\n/g, '\r\n') : text
        if (window.runtime?.ClipboardSetText) {
          if (!await window.runtime.ClipboardSetText(clipboardText)) throw new Error()
        } else await navigator.clipboard.writeText(clipboardText)
        previewDialog.value?.close()
        if (current()) {
          copied.value = true
          copyTimer = setTimeout(resetCopy, 1600)
        }
        notify('已复制拼接内容并保存版本')
      } catch {
        notify('版本已保存，复制失败，请在预览中手动复制')
      }
    }
  } catch {
    // Workspace reports request errors.
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main ref="root" class="editor" @keydown.esc="drawer = false">
    <header class="commands">
      <nav class="path" aria-label="任务路径">
        <button v-if="parent" :title="parent.title" @click="select(parent.id).catch(() => {})">
          <Folder /><span>{{ parent.title || '未命名' }}</span>
        </button>
        <span v-else class="kind"><Folder :size="16" />工作区</span>
        <ChevronRight :size="14" />
        <strong aria-current="page"><FileText :size="16" /><span>{{ titleModel || '未命名任务' }}</span></strong>
      </nav>
      <div class="actions">
        <button title="版本历史" @click="historyOpen = true"><History />历史</button>
        <button title="保存版本" :disabled="busy" @click="action('save')"><BookmarkPlus />存版本</button>
        <button class="outline" :disabled="busy" @click="action('preview')"><Eye />预览</button>
        <button class="primary copy" :class="{ done: copied }" title="复制拼接内容并保存版本"
          :aria-label="copied ? '已复制' : '复制'" :aria-disabled="busy" @click="action('copy')">
          <span class="roll" aria-hidden="true"><span><Copy /></span><span><Check :stroke-width="2.8" /></span></span>
          <span class="roll" aria-hidden="true"><span>复制</span><span>已复制</span></span>
        </button>
      </div>
    </header>
    <div class="work">
      <section class="draft" @dragover.capture="blockTreeDrop" @drop.capture="blockTreeDrop">
        <input v-model="titleModel" class="title" placeholder="未命名任务" aria-label="任务标题"
          @keydown.enter="!$event.isComposing && focusBody()" />
        <div class="metadata">
          <div class="tags">
            <Tag :size="14" />
            <span v-for="tag in selected.tags" :key="tag" class="tag">
              <span>{{ tag }}</span>
              <button :aria-label="`移除标签 ${tag}`" @click="patch({ tags: selected.tags.filter(t => t !== tag) })"><X /></button>
            </span>
            <input v-if="adding" ref="tagInput" placeholder="回车添加标签" aria-label="新标签"
              @keydown="tagKey" @blur="commitTags()" />
            <button v-else @click="addTag"><Plus />添加标签</button>
          </div>
          <div class="tools">
            <div class="mode" role="group" aria-label="正文编辑模式">
              <button :aria-pressed="!source" @click="setSource(false)">可视</button>
              <button :aria-pressed="source" @click="setSource(true)">源码</button>
            </div>
            <button title="在光标处插入本地文件路径" :disabled="picking" @click="pickFiles"><Paperclip />插入附件</button>
            <button class="panel-toggle" :aria-expanded="panelVisible" @click="togglePanel">
              <Layers />模板 {{ selected.templateIds.length }}
            </button>
          </div>
        </div>
        <RichBody v-if="!source" task v-model="bodyModel" ref="rich" @paste.capture="pasteBody" />
        <textarea v-else ref="body" v-model="bodyModel" aria-label="任务正文" spellcheck="false"
          @paste.capture="pasteBody"
          placeholder="在这里编写提示词…&#10;拖入文件可在光标处插入路径。" />
        <ImageLinks v-if="source" :text="bodyModel" />
        <footer>
          <span>{{ selected.body.length.toLocaleString() }} 字符</span>
          <span v-if="updated" class="time">更新于 {{ updated }}</span>
          <span><Check :size="14" />自动保存草稿</span>
        </footer>
      </section>
      <div v-if="narrow && drawer" class="shade" @click="drawer = false" />
      <div v-if="panelVisible" class="templates" :class="{ floating: narrow }">
        <button v-if="narrow" class="close" @click="drawer = false"><X />收起模板</button>
        <TemplatePanel @manage="drawer = false; $emit('templates')" />
      </div>
    </div>
    <HistoryDialog v-if="historyOpen" @close="historyOpen = false" />
    <dialog ref="previewDialog" aria-label="拼接预览" @close="preview = null">
      <div v-if="preview !== null" class="preview">
        <header class="commands">
          <strong>拼接预览</strong>
          <button aria-label="关闭预览" @click="previewDialog.close()"><X /></button>
        </header>
        <pre>{{ preview || '暂无拼接内容' }}</pre>
        <div class="commands">
          <span class="kind">{{ preview.length.toLocaleString() }} 字符</span>
          <button class="primary" :disabled="busy" @click="action('copy')"><Copy />复制并保存版本</button>
        </div>
      </div>
    </dialog>
  </main>
</template>

<style scoped>
.editor {
  flex: 1; min-width: 0; min-height: 0; display: flex; flex-direction: column;
  color: var(--ink); background: var(--panel); container-type: inline-size;
  --pad: clamp(12px, 2.2cqw, 32px);
}
.commands, .actions, .kind, .path, .path strong, .metadata, .tags, .tag, .tools, footer, footer span, button {
  display: flex; align-items: center; gap: 7px;
}
.commands {
  min-height: 68px; flex-shrink: 0; padding: 10px var(--pad);
  justify-content: space-between; border-bottom: 1px solid var(--line); background: var(--paper);
}
.path { flex: 1; min-width: 0; font-size: 13px; color: var(--muted); }
.path button, .path strong { min-width: 0; padding: 0; }
.path button { max-width: 43%; }
.path strong { color: var(--ink); font-weight: 600; }
.path svg { flex-shrink: 0; }
.path strong svg { color: var(--accent); }
.path button span, .path strong span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.kind { color: var(--muted); font-size: 13px; font-weight: 500; }
.actions { flex: none; margin-left: auto; gap: 10px; }
button {
  border: 1px solid transparent; background: transparent; padding: 0 11px; height: 36px;
  border-radius: 9px; color: inherit; cursor: pointer; font: inherit; font-size: 13px;
  white-space: nowrap; justify-content: center;
}
button svg { width: 16px; height: 16px; }
button:hover, button[aria-expanded=true] { background: var(--soft); color: var(--accent); }
button:disabled, button[aria-disabled=true] { opacity: .55; cursor: wait; }
.outline { border-color: var(--line); }
.primary { background: var(--accent); color: white; padding-inline: 17px; font-weight: 600; box-shadow: 0 3px 8px #315bdb29; }
.primary:hover { background: var(--accent); color: white; filter: brightness(.92); }
.copy { transition: background .3s, color .3s; }
.copy.done { background: var(--soft); color: var(--accent); box-shadow: none; }
.roll { display: grid; overflow: hidden; }
.roll > span { grid-area: 1 / 1; display: grid; place-items: center; }
.roll span:last-child { transform: translateY(100%); opacity: 0; }
.done .roll span:first-child { transform: translateY(-100%); opacity: 0; }
.done .roll span:last-child { transform: none; opacity: 1; }
@media (prefers-reduced-motion: no-preference) {
  .roll > span { transition: transform .4s cubic-bezier(.34, 1.56, .64, 1), opacity .25s; }
}
.work, .draft { flex: 1; display: flex; min-height: 0; min-width: 0; position: relative; }
.draft {
  container: sheet / inline-size; flex-direction: column; overflow: auto;
  margin: var(--pad); padding: var(--pad) var(--pad) 0; background: var(--paper);
  border: 1px solid var(--line); border-radius: 14px; box-shadow: var(--shadow);
}
.metadata { flex-wrap: wrap; gap: 10px; margin: 12px 0 16px; }
input, textarea {
  font: inherit; color: inherit; border: none; outline: none; background: transparent;
  box-sizing: border-box; padding: 0; width: 100%; min-width: 0;
}
.title { flex: none; font-size: clamp(22px, 4cqw, 28px); line-height: 1.45; font-weight: 650; caret-color: var(--accent); }
.tags { flex: 1 1 220px; min-width: 0; color: var(--muted); flex-wrap: wrap; max-height: 96px; overflow: auto; }
.tags button, .tools button, .close { height: 32px; padding: 0 7px; font-size: 12px; gap: 5px; }
.tags button { height: 26px; }
.tags > button { border: 1px dashed #c7d1e3; }
.tags button:focus-visible { outline-offset: -2px; }
.tags input { width: 110px; height: 27px; font-size: 12px; border-bottom: 1px solid var(--accent); }
.tag { font-size: 12px; border-radius: 5px; background: var(--soft); color: var(--accent); padding-left: 8px; gap: 0; max-width: 90%; }
.tag span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.tag button:hover { color: var(--ink); }
.tag svg { width: 12px; }
.tools { color: var(--muted); flex-wrap: wrap; }
.mode { display: flex; padding: 2px; background: var(--panel); border-radius: 9px; margin-right: auto; }
.mode button { height: 28px; border-radius: 7px; padding-inline: 10px; }
.mode button[aria-pressed=true] { background: var(--paper); color: var(--accent); box-shadow: 0 1px 4px #20335420; font-weight: 600; }
textarea {
  --wails-drop-target: drop; flex: 1; min-height: 150px; resize: none;
  font: 15px/1.9 Consolas, monospace; padding-block: 18px; user-select: text; border-top: 1px solid var(--line);
}
textarea.wails-drop-target-active { background: var(--soft); outline: 1px dashed var(--accent); }
::placeholder { color: var(--muted); opacity: .75; }
footer { font-size: 12px; color: var(--muted); padding: 13px 0; border-top: 1px solid var(--line); flex-wrap: wrap; gap: 14px; }
footer span:last-child { margin-left: auto; gap: 4px; }
footer svg { color: var(--accent); }
.templates { display: flex; width: 282px; min-height: 0; background: var(--panel); flex-shrink: 0; }
.shade { position: absolute; inset: 0; background: #15223d26; z-index: 1; }
.floating {
  position: absolute; inset: 0 0 0 auto; z-index: 2; flex-direction: column;
  max-width: 100%; box-shadow: -8px 0 24px #15223d14; overflow: auto;
}
.close { align-self: flex-end; margin: 6px; flex-shrink: 0; }
dialog {
  margin: auto; width: min(800px, 90vw); border: none; border-radius: 14px;
  box-shadow: 0 18px 70px #15223d2b; padding: 0; color: var(--ink);
}
dialog::backdrop { background: #15223d5c; }
.preview { display: flex; flex-direction: column; height: 80vh; }
.preview pre {
  flex: 1; margin: 0; padding: var(--pad); overflow: auto; white-space: pre-wrap;
  overflow-wrap: anywhere; font: inherit; line-height: 1.85; user-select: text;
}
.preview .commands:last-child { border-top: 1px solid var(--line); border-bottom: none; }
@container sheet (max-width: 540px) {
  .tools { width: 100%; }
}
@container sheet (max-width: 365px) {
  .time { display: none; }
}
@container (max-width: 650px) {
  .path { display: none; }
  .actions { gap: 4px; }
  .actions button { padding-inline: 7px; gap: 4px; }
}
@container (max-width: 350px) {
  .actions { flex: 1; flex-wrap: wrap; justify-content: space-between; }
  .actions button:not(.copy) svg { display: none; }
}
</style>
