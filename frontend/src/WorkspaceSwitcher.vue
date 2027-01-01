<script setup>
import { computed, inject, ref, watch } from 'vue'
import { Check, ChevronsUpDown, ExternalLink, FolderOpen, FolderPlus, Folders, Lock, X } from 'lucide-vue-next'
import { storageInfo } from './session.js'

defineProps({ mini: Boolean })
const { changeStorage } = inject('workspace')
const app = () => window.go.main.App
const preference = 'prompttree.workspaces.v1'
const dialog = ref(null)
const trigger = ref(null)
const entries = ref([])
const busy = ref(false)
const error = ref('')
const warning = ref('')
const pendingDir = ref('')
const locked = computed(() => storageInfo.value?.mode === 'env')
const current = computed(() => storageInfo.value?.dir || '')
const title = computed(() => `工作区：${current.value || '未加载'}`)

function key(dir) {
  const windows = /^(?:[a-z]:[\\/]|\\\\)/i.test(dir)
  const path = windows ? dir.replaceAll('\\', '/').toLowerCase() : dir
  return path.replace(/\/+$/, '') || '/'
}

function name(dir) {
  return dir.split(/[\\/]/).filter(Boolean).pop() || dir
}

function readList() {
  try {
    const saved = JSON.parse(localStorage.getItem(preference) || '[]')
    if (!Array.isArray(saved)) return []
    const seen = new Set()
    return saved.filter(item => {
      if (typeof item?.dir !== 'string' || !item.dir.trim() || seen.has(key(item.dir))) return false
      seen.add(key(item.dir))
      return true
    })
  } catch {
    return entries.value
  }
}

// 每次变更前重新读取，保留其他窗口刚添加的目录。
function update(dir, mode = 'custom', remove = false) {
  const list = warning.value ? entries.value : readList()
  const rest = list.filter(item => key(item.dir) !== key(dir))
  // 新窗口使用 env 锁定，不改变主窗口已记住的默认或便携模式。
  if (mode === 'env') mode = list.find(item => key(item.dir) === key(dir))?.mode || 'custom'
  entries.value = remove ? rest : [{ dir, mode }, ...rest]
  try {
    localStorage.setItem(preference, JSON.stringify(entries.value))
    warning.value = ''
  } catch {
    warning.value = '无法保存列表，本次修改可能在刷新后丢失。'
  }
}

function remember() {
  if (current.value) update(current.value, storageInfo.value.mode)
}
watch(storageInfo, remember, { immediate: true })
const others = computed(() => entries.value.filter(item => key(item.dir) !== key(current.value)))

function show() {
  if (!warning.value) entries.value = readList()
  error.value = pendingDir.value = ''
  const rect = trigger.value.getBoundingClientRect()
  dialog.value.style.bottom = `${window.innerHeight - rect.top + 5}px`
  dialog.value.showModal()
}

async function perform(task) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    await task()
  } catch (reason) {
    error.value = String(reason?.message || reason || '操作失败，请重试')
  } finally {
    busy.value = false
  }
}

async function pick(create) {
  if (create && locked.value) return
  const dir = await app().PickDirectory()
  if (!dir) return
  if (key(dir) === key(current.value)) throw new Error('这是当前工作区。')
  if (create) {
    pendingDir.value = dir
    return
  }
  await app().CheckWorkspace(dir)
  if (entries.value.some(item => key(item.dir) === key(dir))) throw new Error('该工作区已在列表中。')
  update(dir)
}

async function switchTo({ dir, mode }, existingOnly) {
  if (!dir || locked.value || !storageInfo.value) return
  // 默认、便携路径可能随电脑或程序位置变化，不能把旧记录重定向到别处。
  const builtin = (mode === 'default' || mode === 'portable') && storageInfo.value[`${mode}Dir`] === dir
  remember()
  await changeStorage(builtin ? mode : 'custom', dir, false, existingOnly)
  window.location.reload()
}

async function openWindow(dir) {
  await app().OpenWorkspaceWindow(dir)
  dialog.value.close()
}
</script>

<template>
  <button ref="trigger" class="switcher" :title="title" :aria-label="title" aria-haspopup="dialog"
    :disabled="!storageInfo" @click="show">
    <Folders :size="18" />
    <template v-if="!mini">
      <span>工作区 · {{ name(current) || '未加载' }}</span>
      <component :is="locked ? Lock : ChevronsUpDown" :size="14" />
    </template>
  </button>
  <Teleport to="body">
    <dialog ref="dialog" aria-label="工作区" :aria-busy="busy" @cancel="busy && $event.preventDefault()"
      @click.self="!busy && dialog.close()" @keydown.stop>
      <div class="panel">
        <header>
          <strong>{{ pendingDir ? '新建工作区' : '工作区' }}</strong>
          <button autofocus title="关闭" aria-label="关闭" :disabled="busy" @click="dialog.close()"><X :size="16" /></button>
        </header>
        <template v-if="pendingDir">
          <p>请确认选择的是空目录。将在此初始化工作区并切换，不复制当前数据。若已有工作区，将直接打开，不会覆盖。</p>
          <p class="path">{{ pendingDir }}</p>
          <div class="actions">
            <button :disabled="busy" @click="pendingDir = error = ''">取消</button>
            <button class="primary" :disabled="busy || locked"
              @click="perform(() => switchTo({ dir: pendingDir }, false))">确认新建并切换</button>
          </div>
        </template>
        <template v-else>
          <p v-if="locked">环境变量已锁定当前工作区，无法切换或新建。优先使用 PROMPTEDIT_HOME，未设置时使用旧变量 PROMPTTREE_HOME。</p>
          <div v-if="current" class="row active">
            <Check :size="16" />
            <div class="info" :title="current">
              <strong>当前 · {{ name(current) }}</strong>
              <small>{{ current }}</small>
            </div>
            <button title="在新窗口打开" aria-label="在新窗口打开当前工作区" :disabled="busy"
              @click="perform(() => openWindow(current))"><ExternalLink :size="15" /></button>
          </div>
          <div class="list">
            <div v-for="item in others" :key="key(item.dir)" class="row">
              <button class="info" :title="item.dir" :disabled="busy || locked"
                @click="perform(() => switchTo(item, true))">
                <strong>{{ name(item.dir) }}</strong>
                <small>{{ item.dir }}</small>
              </button>
              <button title="在新窗口打开" :aria-label="`在新窗口打开 ${item.dir}`" :disabled="busy"
                @click="perform(() => openWindow(item.dir))"><ExternalLink :size="15" /></button>
              <button title="从列表移除（不删除文件）" :aria-label="`从列表移除 ${item.dir}（不删除文件）`"
                :disabled="busy" @click="update(item.dir, item.mode, true); error = ''"><X :size="15" /></button>
            </div>
          </div>
          <div class="actions">
            <button :disabled="busy" @click="perform(() => pick(false))"><FolderOpen :size="16" />添加已有工作区</button>
            <button :disabled="busy || locked" @click="perform(() => pick(true))"><FolderPlus :size="16" />从空目录新建</button>
          </div>
        </template>
        <p v-if="warning">{{ warning }}</p>
        <p v-if="error" class="error" role="alert">{{ error }}</p>
      </div>
    </dialog>
  </Teleport>
</template>

<style scoped>
button, header, .row, .actions { display: flex; align-items: center; }
button { border-radius: 6px; justify-content: center; gap: 6px; }
button:enabled:hover { background: #ffffff17; }
svg { flex: none; color: #afbfda; }
.switcher { width: 100%; height: 30px; margin-top: 3px; padding: 0 9px; background: #ffffff0c; }
.switcher span, strong, small { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.switcher span { flex: 1; text-align: left; }
dialog {
  position: fixed; inset: auto auto 40px 10px; width: min(350px, 100vw - 20px);
  margin: 0; padding: 0; max-height: calc(100vh - 64px); border: 1px solid #41506b;
  border-radius: 11px; background: var(--nav); color: #e2eafb; font-size: var(--compact-size);
  box-shadow: 0 10px 35px #08142b55; --focus: #a3bcff; --scroll-thumb: #596986;
}
dialog::backdrop { background: transparent; }
.panel { padding: 7px; }
header { justify-content: space-between; padding: 0 3px 5px 8px; }
dialog button { min-width: 28px; min-height: 28px; }
.list { max-height: 42vh; overflow: auto; }
.row { padding: 2px 3px; border-radius: 7px; }
.active { padding-left: 9px; gap: 8px; background: #315bdb52; }
.info { flex: 1; min-width: 0; display: block; padding: 6px; text-align: left; }
small { margin-top: 2px; font-size: 11px; color: #afbfda; }
.actions { margin-top: 6px; padding-top: 6px; border-top: 1px solid #ffffff21; flex-wrap: wrap; }
.actions button { flex: auto; padding: 0 6px; }
.primary { background: var(--accent); }
.primary:enabled:hover { background: #416be7; }
p { margin: 6px 8px; color: #c1cde4; overflow-wrap: anywhere; }
.path { color: white; user-select: text; }
.error { color: #ffb6ac; }
</style>
