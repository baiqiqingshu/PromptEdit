<script setup>
import { computed, nextTick, onMounted, onUnmounted, provide, ref, watch } from 'vue'
import { AlertCircle, CheckCircle2, FilePlus2, FolderPlus, GitFork, Save, X } from 'lucide-vue-next'
import Sidebar from './Sidebar.vue'
import NodeTabs from './NodeTabs.vue'
import Editor from './Editor.vue'
import Topic from './Topic.vue'
import TemplateManager from './TemplateManager.vue'
import StorageSettings from './StorageSettings.vue'
import ImagePreview from './ImagePreview.vue'
import WindowControls from './WindowControls.vue'
import { useWorkspace } from './workspace.js'
import { useTemplateTree } from './templateTree.js'
import './style.css'

const frameless = /^Win/i.test(navigator.platform)

function onWorkspaceDoubleClick(event) {
  const target = event.target
  if (!frameless || event.defaultPrevented || !(target instanceof Element)) return
  if (target.closest('button, a, input, textarea, select, label, svg, [contenteditable], [role="button"]')) return
  if (getComputedStyle(target).getPropertyValue('--wails-draggable').trim() === 'drag') {
    window.runtime?.WindowToggleMaximise?.()
  }
}

const page = ref('')
const fontKey = 'prompttree.font'
const font = ref('')
try { font.value = localStorage.getItem(fontKey) || '' } catch { /* 使用默认字体 */ }
watch(font, (family, previous) => {
  const style = document.documentElement.style
  if (family) style.setProperty('--user-font', `"${CSS.escape(family)}", var(--default-font)`)
  else style.removeProperty('--user-font')
  if (previous === undefined) return
  try {
    if (family) localStorage.setItem(fontKey, family)
    else localStorage.removeItem(fontKey)
  } catch { /* 存储不可用时仍在本次会话中生效 */ }
}, { immediate: true })

const fontSizeKey = 'prompttree.fontSize'
const fontSize = ref(13)
try {
  const saved = Number(localStorage.getItem(fontSizeKey))
  if (Number.isInteger(saved) && saved >= 10 && saved <= 36) fontSize.value = saved
} catch { /* 使用默认字号 */ }
watch(fontSize, (size, previous) => {
  document.documentElement.style.setProperty('--body-size', `${size}px`)
  if (previous === undefined) return
  try {
    if (size === 13) localStorage.removeItem(fontSizeKey)
    else localStorage.setItem(fontSizeKey, String(size))
  } catch { /* 存储不可用时仍在本次会话中生效 */ }
}, { immediate: true })

const opening = ref(false)
const sidebarRef = ref(null)
const editorRef = ref(null)
const templateManager = ref(null)
const { workspace, ready, closing, switching, tabs, closeTab, message, error, conflict, resolve, refresh, setTemplateDirty } =
  useWorkspace(confirmClose)
const { state, selected, createNode, select, flush } = workspace
const { rows: templateRows } = useTemplateTree(computed(() => state.value.templates))
provide('workspace', workspace)
const creating = ref(false)
let composing = false

function checkWindow() {
  if (switching.value) throw new Error('正在切换工作区')
  if (closing.value) throw new Error('窗口正在关闭')
  if (conflict.value) throw new Error('请先处理草稿冲突')
  if (document.querySelector('dialog[open], [aria-modal="true"]')) throw new Error('请先关闭弹窗')
  if (composing) throw new Error('请先完成输入')
  if (creating.value || editorRef.value?.editorBusy || templateManager.value?.busy ||
      document.querySelector('.settings > header button:disabled')) {
    throw new Error('窗口正在处理其他操作')
  }
}

function checkOpen() {
  checkWindow()
  if (templateManager.value?.dirty) throw new Error('模板有未保存的修改，请先保存或手动关闭')
  if (document.querySelector('.params input[name="paramName"]')?.value) {
    throw new Error('请先完成新增专题参数')
  }
}

async function updateWindow(op, id) {
  if (opening.value) throw new Error('窗口正在切换页面')
  if (op === 'refresh') {
    checkWindow()
    await refresh('window', checkWindow)
    templateManager.value?.refreshCurrent()
    await nextTick()
    return
  }
  if (!id) throw new Error('缺少任务或专题 ID')
  checkOpen()
  opening.value = true
  try {
    // 专题名称、参数名和标签在失焦时才写入草稿。
    document.activeElement?.blur?.()
    await refresh('window', checkOpen)
    if (!workspace.state.value.nodes.some(node => node.id === id)) throw new Error('找不到指定的任务或专题')
    await select(id)
    checkOpen()
    if (selected.value?.id !== id) throw new Error('任务或专题已不存在')
    closePage()
    await nextTick()
    editorRef.value?.showBody()
    await sidebarRef.value?.revealCurrent()
  } finally {
    opening.value = false
  }
}

async function windowCommand({ token, op, id }) {
  let failure = ''
  try {
    if (op === 'open' || op === 'refresh') await updateWindow(op, id)
    else if (op !== 'windows' && op !== 'focus') throw new Error('未知窗口命令')
  } catch (reason) {
    failure = reason?.message || String(reason || '窗口命令执行失败')
  } finally {
    const node = selected.value
    await window.go.main.App.CompleteWindowCommand(
      String(token), node?.id ?? '', page.value || node?.kind || 'empty', failure)
  }
}

let unsubscribe
onMounted(() => { unsubscribe = window.runtime?.EventsOn?.('window-command', windowCommand) })
onUnmounted(() => unsubscribe?.())

async function openPage(name) {
  if (opening.value || closing.value || switching.value) return
  opening.value = true
  try {
    await flush()
    if (!closing.value) page.value = name
  } catch {
    // Keep the editor mounted until the draft is saved.
  } finally {
    opening.value = false
  }
}

async function useTab(id, scope) {
  if (opening.value || closing.value || switching.value || conflict.value) return
  document.activeElement?.blur?.()
  try {
    if (scope) await closeTab(id, scope)
    else await select(id)
  } catch { /* 保存失败时保留当前编辑器，错误由队列显示 */ }
}

function closePage() {
  if (page.value === 'templates') setTemplateDirty(false)
  page.value = ''
}

async function confirmClose() {
  if (page.value !== 'templates') return true
  if (await templateManager.value?.requestClose() !== true) return false
  closePage()
  return true
}

function createTopic(folderId) {
  const folder = templateRows.value.find(item => item.id === folderId && item.kind === 'folder')
  if (!folder) {
    error.value = '模板目录已不存在，请刷新后重试'
    return
  }
  const templateIds = templateRows.value
    .filter(item => item.kind !== 'folder' && item.ancestors.some(parent => parent.id === folderId))
    .map(item => item.id)
  return create('topic', { title: folder.title, templateIds, revision: state.value.revision })
}

async function create(kind, options) {
  if (creating.value || opening.value || closing.value) return
  creating.value = true
  try {
    await createNode(kind, '', options)
    if (options) {
      closePage()
      await nextTick()
      await sidebarRef.value?.revealCurrent()
    }
  } catch {
    // The request queue displays the error.
  } finally {
    creating.value = false
  }
}
</script>

<template>
  <div class="workspace" :class="{ frameless }" :inert="opening || closing || switching || !!conflict"
    @dblclick="onWorkspaceDoubleClick"
    @compositionstart.capture="composing = true" @compositionend.capture="composing = false"
    @focusout.capture="composing = false">
    <div v-show="!page" class="sidebar-slot">
      <Sidebar ref="sidebarRef" @templates="openPage('templates')" @storage="openPage('storage')" />
    </div>
    <TemplateManager v-if="page === 'templates'" ref="templateManager" class="pane"
      :inert="creating" @dirty="setTemplateDirty" @close="closePage" @create-topic="createTopic" />
    <StorageSettings v-else-if="page === 'storage'" v-model:font="font" v-model:font-size="fontSize"
      class="pane" @close="closePage" />
    <div v-else-if="selected" class="documents pane">
      <NodeTabs :tabs="tabs" :active="selected.id" @select="useTab"
        @close="(id, scope = 'single') => useTab(id, scope)" />
      <Editor v-if="selected.kind === 'task'" ref="editorRef" :key="selected.id" class="pane" @templates="openPage('templates')" />
      <Topic v-else :key="selected.id" class="pane" />
    </div>
    <main v-else class="pane empty">
      <div class="mark" aria-hidden="true"><GitFork :size="42" /></div>
      <template v-if="ready">
        <h1>{{ state.nodes.length ? '未打开标签' : '创建第一个任务' }}</h1>
        <p>{{ state.nodes.length ? '从侧栏选择任务或专题。' : '用任务编写提示词，或新建专题整理相关任务。' }}</p>
        <div class="actions">
          <button class="primary" :disabled="creating" @click="create('task')"><FilePlus2 />新建任务</button>
          <button :disabled="creating" @click="create('topic')"><FolderPlus />新建专题</button>
        </div>
      </template>
      <p v-else>{{ error ? '工作区暂时无法打开' : '正在打开工作区…' }}</p>
    </main>
  </div>
  <WindowControls v-if="frameless" :class="{ compact: selected && !page }" :inert="switching" />
  <div v-if="conflict" role="alertdialog" aria-modal="true" aria-labelledby="conflict-title"
    aria-describedby="conflict-description" class="veil">
    <section>
      <h2 id="conflict-title"><AlertCircle :size="20" />{{ conflict.deleted ? '当前节点已被外部删除' : '外部修改与草稿冲突' }}</h2>
      <p id="conflict-description">「{{ selected?.title }}」的草稿尚未保存。采用外部版本将丢弃本地未保存的更改。</p>
      <p v-if="error" class="failure" role="alert">{{ error }}</p>
      <div class="actions">
        <button @click="resolve(false)">采用外部版本</button>
        <button class="primary" @click="resolve(true)">{{ conflict.deleted ? '另存到根目录' : '保留本地修改' }}</button>
      </div>
    </section>
  </div>
  <div v-else-if="error && !switching" class="notice failure" role="alert">
    <AlertCircle /><span>{{ error }}</span>
    <button @click="refresh()">刷新</button>
    <button class="dismiss" aria-label="关闭提示" @click="error = ''"><X /></button>
  </div>
  <div v-else-if="message || closing" class="notice" role="status">
    <Save v-if="closing" /><CheckCircle2 v-else />
    <span>{{ closing ? '正在保存并退出…' : message }}</span>
  </div>
  <ImagePreview />
</template>

<style scoped>
.workspace { display: flex; height: 100vh; overflow: hidden; background: var(--panel); }
.sidebar-slot {
  flex: 0 0 auto;
  background: var(--nav);
  --focus: var(--warm);
  --scroll-thumb: #445679;
  --scroll-hover: #687da3;
}
.sidebar-slot > :deep(*) { height: 100%; }
.pane { flex: 1; min-width: 0; min-height: 0; }
.documents { display: flex; flex-direction: column; }
.workspace, .compact { --tabs-height: 40px; }
.window-controls.compact { height: var(--tabs-height); }
.documents :deep(.editor > header .path) { overflow: hidden; }
.documents :deep(.editor > header .tools) { flex: none; }
.empty, .veil { display: grid; place-content: center; justify-items: center; }
.empty { overflow: auto; padding: 24px 24px 9vh; text-align: center; }
.mark {
  display: grid;
  place-items: center;
  width: 72px;
  height: 72px;
  margin-bottom: 20px;
  color: var(--warm);
  background: var(--nav);
  border-radius: 14px;
  box-shadow: 0 6px 16px #15223d20;
}
.mark :deep(circle) { fill: var(--paper); stroke: var(--paper); }
h1, h2 { margin: 0; line-height: 1.4; font-weight: 600; }
h1 { font-size: 20px; }
p { margin: 7px 0 16px; color: var(--muted); overflow-wrap: anywhere; }
.actions, .notice, button, h2 { display: flex; align-items: center; gap: 8px; }
.actions { gap: 12px; }
button {
  height: 30px;
  padding: 0 12px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--paper);
  white-space: nowrap;
  transition: background-color .15s, border-color .15s;
}
button:enabled:hover { background: var(--soft); border-color: #c3d1fa; }
.primary { color: var(--paper); background: var(--accent); border-color: var(--accent); }
.primary:enabled:hover { background: #264bc2; border-color: #264bc2; }
button svg, .notice svg { flex: none; width: 16px; height: 16px; }
.veil, .notice { position: fixed; z-index: 10000; }
.veil { inset: 0; background: #15223d66; }
section {
  width: min(440px, 94vw);
  max-height: 90vh;
  overflow: auto;
  padding: 24px;
  background: var(--paper);
  border-radius: 14px;
  box-shadow: 0 16px 48px #15223d33;
}
h2 { font-size: 16px; }
h2 svg { color: #b95818; }
section p { line-height: 1.5; }
section .actions { justify-content: flex-end; }
.notice {
  left: 50%;
  bottom: 24px;
  transform: translateX(-50%);
  width: max-content;
  max-width: min(600px, 94vw);
  padding: 10px 16px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper);
  box-shadow: 0 6px 22px #15223d1a;
}
.notice span { overflow-wrap: anywhere; max-height: 35vh; overflow: auto; }
.notice:not(.failure) svg { color: var(--accent); }
.failure { color: #a13628; background: #fff4f0; border: 1px solid #f5d1c8; }
p.failure { padding: 10px 12px; border-radius: 8px; }
.failure button { height: 32px; padding: 0 10px; border-color: #f5d1c8; }
.failure .dismiss { padding: 0 7px; background: transparent; border-color: transparent; }
.failure button:hover { background: #ffe4db; border-color: #f5d1c8; }
</style>
