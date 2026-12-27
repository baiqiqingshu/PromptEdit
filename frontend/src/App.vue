<script setup>
import { provide, ref } from 'vue'
import { AlertCircle, CheckCircle2, FilePlus2, FolderPlus, Sprout, X } from 'lucide-vue-next'
import Sidebar from './Sidebar.vue'
import Editor from './Editor.vue'
import Topic from './Topic.vue'
import TemplateManager from './TemplateManager.vue'
import StorageSettings from './StorageSettings.vue'
import ImagePreview from './ImagePreview.vue'
import { useWorkspace } from './workspace.js'
import './style.css'

const page = ref('')
const opening = ref(false)
const templateManager = ref(null)
const { workspace, ready, closing, message, error, conflict, resolve, refresh, setTemplateDirty } =
  useWorkspace(confirmClose)
const { selected, run, select, flush } = workspace
provide('workspace', workspace)
const creating = ref(false)

async function openPage(name) {
  if (opening.value || closing.value) return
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

async function create(kind) {
  creating.value = true
  try {
    const { id } = await run({ op: 'create', kind, parentId: '' })
    await select(id)
  } catch {
    // The request queue displays the error.
  } finally {
    creating.value = false
  }
}
</script>

<template>
  <div class="workspace" :inert="opening || closing || !!conflict">
    <div v-show="!page" class="sidebar-slot">
      <Sidebar @templates="openPage('templates')" @storage="openPage('storage')" />
    </div>
    <TemplateManager v-if="page === 'templates'" ref="templateManager" class="pane"
      @dirty="setTemplateDirty" @close="closePage" />
    <StorageSettings v-else-if="page === 'storage'" class="pane" @close="closePage" />
    <Editor v-else-if="selected?.kind === 'task'" :key="selected.id" class="pane" @templates="openPage('templates')" />
    <Topic v-else-if="selected" :key="selected.id" class="pane" />
    <main v-else class="pane empty">
      <Sprout :size="42" :stroke-width="1.5" />
      <template v-if="ready">
        <h1>创建第一个任务</h1>
        <p>用任务编写提示词，或新建专题整理相关任务。</p>
        <div class="actions">
          <button class="primary" :disabled="creating" @click="create('task')"><FilePlus2 />新建任务</button>
          <button :disabled="creating" @click="create('topic')"><FolderPlus />新建专题</button>
        </div>
      </template>
      <p v-else>{{ error ? '工作区暂时无法打开' : '正在打开工作区…' }}</p>
    </main>
  </div>
  <div v-if="conflict" role="alertdialog" aria-modal="true" aria-label="草稿冲突" class="veil">
    <section>
      <h2>{{ conflict.deleted ? '当前节点已被外部删除' : '外部修改与草稿冲突' }}</h2>
      <p>「{{ selected?.title }}」的草稿尚未保存。采用外部版本将丢弃本地未保存的更改。</p>
      <p v-if="error">{{ error }}</p>
      <div class="actions">
        <button @click="resolve(false)">采用外部版本</button>
        <button class="primary" @click="resolve(true)">{{ conflict.deleted ? '另存到根目录' : '保留本地修改' }}</button>
      </div>
    </section>
  </div>
  <div v-else-if="error" class="notice failure" role="alert">
    <AlertCircle />{{ error }}
    <button @click="refresh()">刷新</button>
    <button aria-label="关闭提示" @click="error = ''"><X /></button>
  </div>
  <div v-else-if="message || closing" class="notice" role="status">
    <CheckCircle2 />{{ closing ? '正在保存并退出…' : message }}
  </div>
  <ImagePreview />
</template>

<style scoped>
.workspace { display: flex; height: 100vh; overflow: hidden; }
.sidebar-slot { flex: 0 0 268px; min-width: 0; background: var(--panel); }
.sidebar-slot > :deep(*) { height: 100%; }
.pane { flex: 1; min-width: 0; min-height: 0; }
.empty, .veil { display: grid; place-content: center; justify-items: center; }
.empty { color: var(--accent); overflow: auto; }
h1, h2 { font-size: 19px; margin: 16px 0 0; color: var(--ink); }
p { margin: 10px 0 22px; color: var(--muted); overflow-wrap: anywhere; }
.actions, .notice, button { display: flex; align-items: center; gap: 8px; }
button { border: 1px solid var(--line); background: white; border-radius: 7px; padding: 8px 13px; white-space: nowrap; }
button:hover { background: var(--soft); }
.primary, .notice { color: white; background: var(--accent); border-color: var(--accent); }
.primary:hover { background: #115442; }
button svg, .notice svg { flex: none; width: 16px; height: 16px; }
.veil, .notice { position: fixed; z-index: 10000; }
.veil { inset: 0; background: #172e2855; }
section { background: white; border-radius: 14px; padding: 12px 26px 26px; width: min(420px, 94vw); }
section .actions { justify-content: flex-end; }
.notice { left: 50%; bottom: 26px; transform: translateX(-50%); padding: 10px 16px; border-radius: 8px; box-shadow: 0 5px 22px #19382f24; overflow-wrap: anywhere; }
.failure { color: #922e20; background: #fff3ef; border: 1px solid #f1cec3; }
.failure button { padding: 4px 6px; }
</style>
