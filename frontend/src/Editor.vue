<script setup>
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  BookmarkPlus, Braces, Check, ChevronRight, Copy, Eye, FileText, Folder, History, Layers, Paperclip,
  Plus, SquareCode, Tag, X
} from 'lucide-vue-next'
import TemplatePanel from './TemplatePanel.vue'
import TopicParams from './TopicParams.vue'
import { sourceDropPoint, templateType } from './templateInsertion.js'
import { insertSourcePaths } from './sourcePathDrop.js'
import HistoryDialog from './HistoryDialog.vue'
import RichBody from './RichBody.vue'
import KeepHandle from './KeepHandle.vue'
import { codeBlockKey, codeBlockTitle, wrapSourceCode } from './codeBlock.js'
import SkillMenu from './SkillMenu.vue'
import { sourceSkillCursor } from './skillCursor.js'
import ImageLinks from './ImageLinks.vue'
import { pasteBodyData } from './imagePaste.js'
import { cleanClipboard as clean } from './orderedPrompt.js'
import { effectiveIds } from './topicTemplates.js'
import { matchTaskShortcut, shortcutTitle } from './taskShortcuts.js'
import { isDateShortcut } from './dateShortcut.js'
import { readSession, writeSession } from './session.js'

defineEmits(['templates'])
const { state, selected, select, patch, run, flush, notify } = inject('workspace')
const id = selected.value.id
const root = ref(null)
const body = ref(null)
const rich = ref(null)
const skillMenu = ref(null)
const modeKey = 'prompttree.bodyMode'
const source = ref(false)
const keepKey = `keepLines:${id}`
let savedKeepLines = readSession(keepKey, 0)
const keepLines = ref(savedKeepLines)
try {
  source.value = localStorage.getItem(modeKey) === 'source'
} catch {
  // Storage may be disabled in the webview.
}
const titleModel = computed({ get: () => selected.value.title, set: title => patch({ title }) })
const bodyModel = computed({
  get: () => selected.value.body,
  set(text) {
    if (body.value && keepLines.value) trackSourceEdit(text)
    patch({ body: text })
  }
})
const tagInput = ref(null)
const adding = ref(false)
const narrow = ref(false)
const drawer = ref(false)
const collapsed = ref(false)
const panelVisible = computed(() => narrow.value ? drawer.value : !collapsed.value)
const historyOpen = ref(false)
const paramsDialog = ref(null)
const paramsOpen = ref(false)
const paramCount = computed(() => Object.keys(selected.value.params ?? {}).length)
const confirmation = ref(null)
const pending = ref(null)
const clearing = ref(false)
const preview = ref(null)
const previewDialog = ref(null)
const busy = ref(false)
const parent = computed(() => state.value.nodes.find(node => node.id === selected.value?.parentId))
const templateCount = computed(() => effectiveIds(state.value.nodes, selected.value).length)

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
const editorBusy = computed(() => busy.value || picking.value)

function showBody() {
  historyOpen.value = false
  drawer.value = false
}

defineExpose({ showBody, editorBusy })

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

function sourceCaret(field) {
  return field.selectionDirection === 'backward' ? field.selectionStart : field.selectionEnd
}

const keptSource = computed(() => {
  if (!keepLines.value) return ''
  const text = bodyModel.value.replace(/\r\n?/g, '\n')
  let end = 0
  for (let i = 0; i < keepLines.value; i++) {
    const newline = text.indexOf('\n', end)
    if (newline < 0) break
    end = newline + 1
  }
  return text.slice(0, end)
})

// One block per logical line: its height includes all soft wraps. Empty
// blocks get a zero-width character so even a trailing newline has a row.
const sourceLines = computed(() => bodyModel.value.split(/\r\n?|\n/))
// The old keyed editor can still be alive when selection has already changed.
const keepLimit = computed(() => selected.value?.id === id && keepLines.value
  ? sourceLines.value.length - 1 : 0)
watch([keepLines, keepLimit], ([value, limit]) => {
  if (selected.value?.id !== id) return
  const lines = Number.isInteger(value) && value >= 0 ? Math.min(value, limit) : 0
  keepLines.value = lines
  if (lines !== savedKeepLines) {
    writeSession(keepKey, lines)
    savedKeepLines = lines
  }
}, { immediate: true })
const sourceMirror = ref(null)
const sourceTop = ref(0)
const sourceRight = ref(0)
const sourceScroller = () => body.value

function scrollSource() {
  const field = body.value
  const row = sourceMirror.value?.children[keepLines.value]
  if (!field || !row) return
  sourceTop.value = row.getBoundingClientRect().top - field.getBoundingClientRect().top - field.scrollTop
}

function sourceLineAtY(clientY) {
  const rows = sourceMirror.value.children
  const y = clientY + body.value.scrollTop
  let low = 0
  let high = rows.length - 1
  while (low < high) {
    const mid = Math.floor((low + high) / 2)
    const rect = rows[mid].getBoundingClientRect()
    if (y < rect.top + rect.height / 2) high = mid
    else low = mid + 1
  }
  return low
}

watch([() => source.value && sourceLines.value, keepLines], scrollSource, { flush: 'post' })
watch(body, (field, _, onCleanup) => {
  if (!field) return
  let frame
  function syncMirror() {
    frame = null
    if (field !== body.value) return
    const style = getComputedStyle(field)
    sourceRight.value = field.offsetWidth - field.clientWidth
    Object.assign(sourceMirror.value.style, {
      width: `${field.clientWidth}px`,
      top: `${field.clientTop + parseFloat(style.paddingTop)}px`,
      letterSpacing: style.letterSpacing,
      whiteSpace: style.whiteSpace, overflowWrap: style.overflowWrap, tabSize: style.tabSize
    })
    scrollSource()
  }
  // Change mirror dimensions outside resize delivery; its own observer only measures.
  const resize = new ResizeObserver(() => {
    if (frame == null) frame = requestAnimationFrame(syncMirror)
  })
  const measure = new ResizeObserver(scrollSource)
  resize.observe(field)
  measure.observe(sourceMirror.value)
  syncMirror()
  onCleanup(() => {
    resize.disconnect()
    measure.disconnect()
    cancelAnimationFrame(frame)
  })
}, { flush: 'post' })

function trackSourceEdit(text) {
  const prefix = keptSource.value
  const previous = bodyModel.value.replace(/\r\n?/g, '\n')
  const caret = body.value.selectionEnd
  // The caret ends the replacement. Match from there rather than diffing
  // identical blank lines on opposite sides of the separator.
  const oldEnd = previous.length - (text.length - caret)
  // Code-block insertion leaves the caret inside the replacement.
  if (oldEnd < prefix.length && (!text.startsWith(prefix) ||
      (oldEnd >= 0 && previous.slice(oldEnd) === text.slice(caret)))) {
    const delta = text.split('\n').length - previous.split('\n').length
    keepLines.value = Math.max(0, keepLines.value + delta)
  } else if (!text.startsWith(prefix)) {
    // A selection deleted the separator itself: snap to the merged line.
    keepLines.value = text.slice(0, caret).split('\n').length - 1
  }
}

function guardSourceBackspace(event) {
  if (!keepLines.value || event.isComposing || event.currentTarget.composing) return
  if (event.key !== 'Backspace' && !/^delete.*Backward$/.test(event.inputType)) return
  const { selectionStart, selectionEnd } = event.currentTarget
  if (selectionStart === selectionEnd && selectionStart === keptSource.value.length) {
    event.preventDefault()
    return true
  }
}

function sourceKey(event) {
  if (event.defaultPrevented || event.isComposing || event.keyCode === 229) return
  if (guardSourceBackspace(event)) return
  if (!(event.ctrlKey || event.metaKey) || event.altKey || event.shiftKey || event.key.toLowerCase() !== 'a') {
    return codeBlockKey(event, insertSourceCode)
  }
  if (!keepLines.value) return
  event.preventDefault()
  const field = body.value
  const split = keptSource.value.length
  if (sourceCaret(field) < split) field.setSelectionRange(0, split - 1)
  else field.setSelectionRange(split, field.value.length)
}

function skillContext() {
  if (!current() || historyOpen.value || clearing.value) return
  if (!source.value) return rich.value?.skillCursor()
  return sourceSkillCursor(body.value, text => { bodyModel.value = text })
}

function setSource(enabled) {
  historyOpen.value = false
  source.value = enabled
  try {
    localStorage.setItem(modeKey, enabled ? 'source' : 'visual')
  } catch {
    // Switching still works without persistence.
  }
  nextTick(focusBody)
}

const templateDrag = ref(null)
const dropCaret = ref(null)
function setTemplateDrag(read) {
  templateDrag.value = read
  dropCaret.value = null
}

function canInsertTemplate() {
  return current() && !clearing.value && !paramsOpen.value && !confirmation.value?.open && preview.value === null
}

function draftDrag(event) {
  const data = event.dataTransfer
  if (!data || data.types.includes('Files')) return
  const tree = data.types.includes('application/x-prompttree-node')
  if (!tree && !data.types.includes(templateType)) return
  // Capture before textarea/ProseMirror handling, including rejected drops.
  event.preventDefault()
  event.stopPropagation()
  data.dropEffect = 'none'
  dropCaret.value = null
  if (tree || !templateDrag.value || historyOpen.value || !canInsertTemplate()) return
  const point = source.value
    ? event.target === body.value && sourceDropPoint(body.value, event.clientX, event.clientY)
    : rich.value?.dropPoint(event)
  if (!point) return
  if (event.type === 'dragover') {
    data.dropEffect = 'copy'
    const { left, top, bottom } = point.rect
    dropCaret.value = { left: `${left}px`, top: `${top}px`, height: `${bottom - top}px` }
    return
  }
  const text = templateDrag.value(data)
  setTemplateDrag(null)
  if (!text) return
  data.dropEffect = 'copy'
  drawer.value = false
  writeTemplate(text, point.pos)
}

function insertTemplate(text) {
  if (!text || !canInsertTemplate()) return
  drawer.value = false
  historyOpen.value = false
  nextTick(() => {
    if (canInsertTemplate()) writeTemplate(text)
  })
}

function writeTemplate(text, pos) {
  if (!source.value) return rich.value?.insertText(text, pos)
  const field = body.value
  field.focus()
  field.setRangeText(text, pos ?? field.selectionStart, pos ?? field.selectionEnd, 'end')
  bodyModel.value = field.value
}

function insertSourceCode() {
  const field = body.value
  if (!field || historyOpen.value || !canInsertTemplate()) return
  if (!wrapSourceCode(field)) return notify('光标或选区边界已在代码块内')
  bodyModel.value = field.value
}

function dropPaths(x, y, paths) {
  if (historyOpen.value || !canInsertTemplate()) return
  const target = document.elementFromPoint(x, y)
  if (!target) return
  const point = source.value
    ? target === body.value && sourceDropPoint(body.value, x, y)
    : rich.value?.dropPoint({ clientX: x, clientY: y, target })
  // A failed hit test must never fall back to the previous selection.
  if (point?.pos != null) insertPaths(paths, point.pos)
}

function insertPaths(paths, pos) {
  if (!paths?.length || historyOpen.value || !canInsertTemplate()) return
  if (!source.value) return rich.value?.insertPaths(paths, pos)
  // Mutate the live textarea before patching so saving never resets its selection.
  const field = body.value
  if (!field) return
  insertSourcePaths(field, paths, pos)
  bodyModel.value = field.value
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

  return pasteBodyData(event, editor, field, paths => {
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
  window.addEventListener('keydown', shortcut, true)
  window.runtime?.OnFileDrop?.(dropPaths, true)
})
onBeforeUnmount(() => {
  resetCopy()
  window.removeEventListener('keydown', shortcut, true)
  observer?.disconnect()
  window.runtime?.OnFileDropOff?.()
})

function shortcut(event) {
  if (!current() || event.defaultPrevented || event.isComposing || event.keyCode === 229 ||
      !(event.ctrlKey || event.metaKey || event.altKey) || root.value.closest('[inert]') ||
      document.querySelector('dialog[open], [aria-modal="true"]') ||
      (event.target !== document.body && !root.value.contains(event.target)) ||
      event.target.closest?.('.templates, .tags input')) return
  if (isDateShortcut(event) && (event.target.isContentEditable ||
      event.target.matches?.('input:read-write, textarea:read-write'))) return
  const type = matchTaskShortcut(event)
  if (!type) return
  event.preventDefault()
  event.stopPropagation()
  // History can leave focus on the mode button or body, outside the timeline.
  if (!historyOpen.value && !event.repeat) action(type)
}

async function writeClipboard(text) {
  const value = /^Win/i.test(navigator.platform) ? text.replace(/\n/g, '\r\n') : text
  if (window.runtime?.ClipboardSetText) {
    if (!await window.runtime.ClipboardSetText(value)) throw new Error()
  } else await navigator.clipboard.writeText(value)
}

async function copyOriginal(body) {
  const text = clean(body)
  if (!text) return notify('正文原稿为空')
  try {
    await writeClipboard(text)
    notify('已复制正文原稿')
  } catch {
    notify('复制失败，请选中原稿手动复制')
  }
}

async function confirmChange(item) {
  if (busy.value || !current() || !item) return
  const before = bodyModel.value
  busy.value = true
  try {
    await flush()
    if (!current() || before !== bodyModel.value) return
    pending.value = { item, before, revision: state.value.revision }
    confirmation.value.showModal()
  } catch {
    // Workspace reports flush errors.
  } finally {
    busy.value = false
  }
}

function acceptChange() {
  const { item, before, revision } = pending.value
  confirmation.value.close()
  if (!current() || before !== bodyModel.value || revision !== state.value.revision) {
    return notify('工作区已变化，请重新确认')
  }
  keepLines.value = 0
  patch({ body: item.body })
  setSource(source.value)
  notify('已应用正文原稿')
}

async function action(type) {
  if (busy.value || !current() || (type === 'clear' && !clean(bodyModel.value))) return
  if (type === 'copy') resetCopy()
  clearing.value = type === 'clear'
  busy.value = true
  try {
    if (type === 'clear') {
      const before = bodyModel.value
      await flush()
      if (!current() || before !== bodyModel.value) return
      const retained = keepLines.value
      await run({ op: 'snapshot', id, clear: true, keepLines: retained }, state.value.revision)
      clearing.value = false
      historyOpen.value = false
      await nextTick()
      if (current()) {
        if (!retained) focusBody()
        else if (!source.value) rich.value.focusEnd()
        else {
          const field = body.value
          field.focus()
          field.setSelectionRange(field.value.length, field.value.length)
          field.scrollTop = field.scrollHeight
        }
      }
      return notify(retained ? `已保存版本并保留前 ${retained} 行` : '已保存版本并清空正文')
    }
    const op = type === 'preview' ? 'preview' : 'snapshot'
    const result = await run({ op, id })
    if (type === 'save') return notify('已保存版本')
    const text = clean(result.text || '')
    if (type === 'preview') {
      if (current()) {
        preview.value = text
        previewDialog.value.showModal()
      }
    } else {
      if (!text) return notify('已保存版本，拼接内容为空，未复制')
      try {
        await writeClipboard(text)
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
    clearing.value = false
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
      <div class="tools">
        <button title="在光标处插入本地文件路径" :disabled="picking || historyOpen" @click="pickFiles"><Paperclip />插入附件</button>
        <button type="button" class="outline" aria-haspopup="dialog" :disabled="editorBusy"
          :title="`任务属性（本地 ${paramCount} 项）`" @click="paramsOpen = true; paramsDialog.showModal()">
          <Braces />属性 {{ paramCount }}
        </button>
        <button class="panel-toggle" :aria-expanded="panelVisible" @click="togglePanel">
          <Layers />模板 {{ templateCount }}
        </button>
      </div>
    </header>
    <div class="work" :class="{ 'template-drag': templateDrag }">
      <section class="draft" :class="{ 'drop-ready': dropCaret }" :inert="clearing"
        @dragover.capture="draftDrag" @drop.capture="draftDrag" @dragleave.capture="dropCaret = null"
        @keydown.capture="skillMenu.keydown($event)" @focusout="skillMenu?.close()"
        @compositionstart.capture="skillMenu.close()" @compositionend.capture="skillMenu.input($event)"
        @input.capture="skillMenu.input($event)">
        <SkillMenu ref="skillMenu" :context="skillContext" />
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
              <button :aria-pressed="!historyOpen && !source" @click="setSource(false)">可视</button>
              <button :aria-pressed="!historyOpen && source" @click="setSource(true)">源码</button>
              <button :aria-pressed="historyOpen" @click="historyOpen = !historyOpen"><History />历史</button>
            </div>
            <div class="actions">
              <button :title="shortcutTitle('save', '快速存版本')" :disabled="busy" @click="action('save')"><BookmarkPlus />存版本</button>
              <button class="clear" title="保存版本并清空不清空线下方的正文" :disabled="busy || !clean(bodyModel)" @click="action('clear')">保存并清空</button>
              <button class="outline" :disabled="busy" @click="action('preview')"><Eye />预览</button>
              <button class="primary copy" :class="{ done: copied }" :title="shortcutTitle('copy', '复制拼接内容并保存版本')"
                :aria-label="copied ? '已复制' : '复制'" :aria-disabled="busy" @click="action('copy')">
                <span class="roll" aria-hidden="true"><span><Copy /></span><span><Check :stroke-width="2.8" /></span></span>
                <span class="roll" aria-hidden="true"><span>复制</span><span>已复制</span></span>
              </button>
            </div>
          </div>
        </div>
        <HistoryDialog v-if="historyOpen" @close="setSource(source)" @apply="confirmChange" @copy="copyOriginal" />
        <RichBody v-if="!source" v-show="!historyOpen" task v-model="bodyModel" v-model:keep-lines="keepLines" ref="rich" @paste.capture="pasteBody" />
        <div v-else v-show="!historyOpen" class="source-body">
          <textarea ref="body" v-model="bodyModel" aria-label="任务正文" spellcheck="false"
            @keydown="sourceKey" @beforeinput="guardSourceBackspace" @scroll="scrollSource"
            @paste.capture="pasteBody"
            placeholder="在这里编写提示词…&#10;拖入文件可在光标处插入路径。" />
          <div ref="sourceMirror" v-memo="[sourceLines]" class="source-mirror" aria-hidden="true">
            <div v-for="(line, index) in sourceLines" :key="index">{{ line || '\u200b' }}</div>
          </div>
          <KeepHandle v-model="keepLines" :top="sourceTop" :right="sourceRight" :max="sourceLines.length - 1"
            :line-at-y="sourceLineAtY" :scroller="sourceScroller" />
        </div>
        <ImageLinks v-if="source && !historyOpen" :text="bodyModel" />
        <footer>
          <button v-if="source && !historyOpen" type="button" :title="codeBlockTitle()"
            @mousedown.prevent @click="insertSourceCode"><SquareCode />多行代码块</button>
          <span>{{ selected.body.length.toLocaleString() }} 字符</span>
          <span v-if="updated" class="time">更新于 {{ updated }}</span>
          <span><Check :size="14" />自动保存草稿</span>
        </footer>
      </section>
      <div v-if="narrow && drawer" class="shade" @click="drawer = false" />
      <div v-if="panelVisible" class="templates" :class="{ floating: narrow }">
        <button v-if="narrow" class="close" @click="drawer = false"><X />收起模板</button>
        <TemplatePanel @insert="insertTemplate" @template-drag="setTemplateDrag" @manage="drawer = false; $emit('templates')" />
      </div>
      <Teleport to="body">
        <span v-if="dropCaret" class="drop-caret" :style="dropCaret" aria-hidden="true" />
      </Teleport>
    </div>
    <dialog ref="paramsDialog" class="params-dialog" aria-label="任务属性"
      @keydown.esc.stop @close="paramsOpen = false">
      <button type="button" autofocus aria-label="关闭任务属性" @click="paramsDialog.close()"><X /></button>
      <TopicParams v-if="paramsOpen" />
    </dialog>
    <dialog ref="confirmation" class="confirm" aria-labelledby="change-title">
      <strong id="change-title">应用正文原稿？</strong>
      <p>将用「{{ pending?.item.title || '未命名任务' }}」的历史原稿覆盖当前任务正文。需要保留当前内容时，请先存版本。</p>
      <div class="actions">
        <button autofocus @click="confirmation.close()">取消</button>
        <button class="primary" @click="acceptChange">确认覆盖</button>
      </div>
    </dialog>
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
.actions { flex: none; margin-left: auto; gap: 10px; flex-wrap: wrap; max-width: 100%; }
.actions .clear { color: #b44924; }
.confirm { width: min(400px, 90vw); padding: 24px; background: var(--paper); }
.confirm p { line-height: 1.7; overflow-wrap: anywhere; }
.confirm .actions { justify-content: flex-end; }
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
.source-body { position: relative; display: flex; flex: 1; min-height: 150px; overflow: clip; }
.source-mirror {
  position: absolute; left: 0; pointer-events: none; user-select: none;
  visibility: hidden;
  font: var(--body-size)/var(--body-leading) var(--user-text-font, Consolas, monospace);
}
textarea {
  --wails-drop-target: drop; flex: 1; min-height: 150px; resize: none;
  font: 15px/1.9 Consolas, monospace; padding-block: 18px; user-select: text; border-top: 1px solid var(--line);
}
textarea.wails-drop-target-active { background: var(--soft); outline: 1px dashed var(--accent); }
::placeholder { color: var(--muted); opacity: .75; }
footer { font-size: 12px; color: var(--muted); padding: 13px 0; border-top: 1px solid var(--line); flex-wrap: wrap; gap: 14px; }
footer span:last-child { margin-left: auto; gap: 4px; }
footer button { height: 26px; padding: 0 4px; font-size: inherit; }
footer svg { color: var(--accent); }
.templates { display: flex; width: 282px; min-height: 0; background: var(--panel); flex-shrink: 0; }
.shade { position: absolute; inset: 0; background: #15223d26; z-index: 1; }
.template-drag :is(.shade, .floating) { opacity: 0; pointer-events: none; }
.template-drag .source-body textarea, .template-drag :deep(.rich-body .scroll) {
  outline: 1px dashed var(--accent); outline-offset: -1px;
}
.drop-ready .source-body textarea, .drop-ready :deep(.rich-body .scroll) { background: var(--soft); }
.drop-caret {
  position: fixed; pointer-events: none; z-index: 10; width: 3px; min-height: 12px;
  background: var(--accent); border-radius: 2px;
}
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
.params-dialog {
  width: min(620px, 94vw); max-height: 85vh; overflow: auto;
  padding: 12px; background: var(--paper);
}
.params-dialog > button {
  position: absolute; top: 16px; right: 20px; width: 32px; height: 32px;
  padding: 0; color: var(--muted);
}
.params-dialog > button:hover { color: var(--accent); }
.params-dialog :deep(h2) { padding-right: 36px; }
.params-dialog :deep(.params) { max-height: none; }
@container (max-width: 540px) {
  .editor > .commands { flex-wrap: wrap; }
  .editor > .commands .path { flex-basis: 100%; }
  .editor > .commands .tools { gap: 3px; }
}
.preview { display: flex; flex-direction: column; height: 80vh; }
.preview pre {
  flex: 1; margin: 0; padding: var(--pad); overflow: auto; white-space: pre-wrap;
  overflow-wrap: anywhere; font: inherit; line-height: 1.85; user-select: text;
}
.preview .commands:last-child { border-top: 1px solid var(--line); border-bottom: none; }
@container sheet (max-width: 365px) {
  .time { display: none; }
}
@container sheet (max-width: 450px) {
  .metadata .tools { width: 100%; }
  .actions button:not(.copy) svg { display: none; }
}
</style>
