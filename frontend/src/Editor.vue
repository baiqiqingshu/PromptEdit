<script setup>
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  BookmarkPlus, Check, Copy, Eye, FileText, History, Layers, Paperclip,
  Plus, Tag, X
} from 'lucide-vue-next'
import TemplatePanel from './TemplatePanel.vue'
import HistoryDialog from './HistoryDialog.vue'
import RichBody from './RichBody.vue'
import ImageLinks from './ImageLinks.vue'
import { pasteImages } from './imagePaste.js'

defineEmits(['templates'])
const { state, selected, patch, run, notify } = inject('workspace')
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
  observer?.disconnect()
  window.runtime?.OnFileDropOff?.()
})

async function action(type) {
  if (busy.value || !current()) return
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
          if (await window.runtime.ClipboardSetText(clipboardText) === false) throw new Error()
        } else await navigator.clipboard.writeText(clipboardText)
        previewDialog.value?.close()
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
      <span class="kind"><FileText :size="16" />任务编辑</span>
      <div class="actions">
        <button title="版本历史" @click="historyOpen = true"><History />历史</button>
        <button title="保存版本" :disabled="busy" @click="action('save')"><BookmarkPlus />存版本</button>
        <button class="outline" :disabled="busy" @click="action('preview')"><Eye />预览</button>
        <button class="primary" title="复制拼接内容并保存版本" :disabled="busy" @click="action('copy')"><Copy />复制</button>
      </div>
    </header>
    <div class="work">
      <section class="draft" @dragover.capture="blockTreeDrop" @drop.capture="blockTreeDrop">
        <div class="metadata">
          <input v-model="titleModel" class="title" placeholder="未命名任务" aria-label="任务标题"
            @keydown.enter="!$event.isComposing && focusBody()" />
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
        </div>
        <div class="tools">
          <strong>正文</strong>
          <div class="mode" role="group" aria-label="正文编辑模式">
            <button :aria-pressed="!source" @click="setSource(false)">可视</button>
            <button :aria-pressed="source" @click="setSource(true)">源码</button>
          </div>
          <button title="在光标处插入本地文件路径" :disabled="picking" @click="pickFiles"><Paperclip />插入附件</button>
          <button class="panel-toggle" :aria-expanded="panelVisible" @click="togglePanel">
            <Layers />模板 {{ selected.templateIds.length }}
          </button>
        </div>
        <RichBody v-if="!source" v-model="bodyModel" ref="rich" @paste.capture="pasteBody" />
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
  color: var(--ink); background: white; container-type: inline-size;
  --pad: clamp(16px, 3cqw, 40px);
}
.commands, .actions, .kind, .tags, .tag, .tools, footer, footer span, button {
  display: flex; align-items: center; gap: 7px;
}
.commands {
  min-height: 66px; padding: 10px var(--pad); box-sizing: border-box; flex-wrap: wrap;
  justify-content: space-between; border-bottom: 1px solid var(--line);
}
.kind { color: var(--muted); font-size: 13px; font-weight: 500; }
.actions { flex-wrap: wrap; margin-left: auto; }
button {
  border: 1px solid transparent; background: transparent; padding: 0 10px; height: 33px;
  border-radius: 7px; color: inherit; cursor: pointer; font: inherit; font-size: 13px;
  white-space: nowrap; justify-content: center;
}
button svg { width: 15px; height: 15px; }
button:hover, button[aria-expanded=true] { background: var(--soft); color: var(--accent); }
button:disabled { opacity: .55; cursor: wait; }
.outline { border-color: var(--line); }
.primary { background: var(--accent); color: white; padding-inline: 16px; }
.primary:hover { background: var(--accent); color: white; filter: brightness(.92); }
.work, .draft { flex: 1; display: flex; min-height: 0; min-width: 0; position: relative; }
.draft { flex-direction: column; padding: 0 var(--pad); overflow: auto; }
.metadata { padding: 24px 0 17px; border-bottom: 1px solid var(--line); }
input, textarea {
  font: inherit; color: inherit; border: none; outline: none; background: transparent;
  box-sizing: border-box; padding: 0; width: 100%; min-width: 0;
}
.title { font-size: 24px; line-height: 1.5; font-weight: 650; }
.tags { margin-top: 10px; color: var(--muted); flex-wrap: wrap; max-height: 96px; overflow: auto; }
.tags button, .tools button, .close { height: 27px; padding: 0 6px; font-size: 12px; gap: 4px; }
.tags input { width: 110px; height: 27px; font-size: 12px; border-bottom: 1px solid var(--accent); }
.tag { font-size: 12px; border-radius: 5px; background: var(--soft); color: var(--accent); padding-left: 8px; gap: 0; max-width: 90%; }
.tag span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.tag button:hover { color: var(--ink); }
.tag svg { width: 12px; }
.tools { padding: 15px 0 10px; font-size: 13px; color: var(--muted); flex-wrap: wrap; }
.tools strong { color: var(--ink); }
.mode { display: flex; padding: 2px; background: var(--soft); border-radius: 7px; margin-right: auto; }
.mode button { height: 23px; border-radius: 5px; padding-inline: 9px; }
.mode button[aria-pressed=true] { background: white; color: var(--accent); box-shadow: 0 1px 3px #102b2320; }
textarea {
  --wails-drop-target: drop; flex: 1; min-height: 150px; resize: none;
  font-size: 15px; line-height: 1.95; padding-bottom: 20px; user-select: text;
}
textarea.wails-drop-target-active { background: var(--soft); outline: 1px dashed var(--accent); }
::placeholder { color: var(--muted); opacity: .75; }
footer { font-size: 12px; color: var(--muted); padding: 13px 0; border-top: 1px solid var(--line); flex-wrap: wrap; gap: 14px; }
footer span:last-child { margin-left: auto; gap: 4px; }
.templates { display: flex; min-height: 0; background: white; flex-shrink: 0; }
.shade { position: absolute; inset: 0; background: #102b231f; z-index: 1; }
.floating {
  position: absolute; inset: 0 0 0 auto; z-index: 2; flex-direction: column;
  max-width: 100%; box-shadow: -8px 0 24px #153a3112; overflow: auto;
}
.close { align-self: flex-end; margin: 6px; flex-shrink: 0; }
dialog {
  margin: auto; width: min(800px, 90vw); border: none; border-radius: 14px;
  box-shadow: 0 18px 70px #0b31292b; padding: 0; color: var(--ink);
}
dialog::backdrop { background: #102b235c; }
.preview { display: flex; flex-direction: column; height: 80vh; }
.preview pre {
  flex: 1; margin: 0; padding: var(--pad); overflow: auto; white-space: pre-wrap;
  overflow-wrap: anywhere; font: inherit; line-height: 1.85; user-select: text;
}
.preview .commands:last-child { border-top: 1px solid var(--line); border-bottom: none; }
@container (max-width: 660px) {
  .kind, .time { display: none; }
  .commands { min-height: 56px; }
  .actions { gap: 4px; }
  .actions button { padding-inline: 7px; gap: 4px; }
  .title { font-size: 21px; }
}
@container (max-width: 330px) {
  .actions button svg { display: none; }
}
</style>
