<script setup>
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ArrowLeft, Code2, FileText, Layers, Link2, PenLine, Plus, Save, Search, Trash2 } from 'lucide-vue-next'
import RichBody from './RichBody.vue'
import ImageLinks from './ImageLinks.vue'
import { pasteImages } from './imagePaste.js'
import { ChevronRight, Folder, FolderPlus } from 'lucide-vue-next'
import { useTemplateTree } from './templateTree.js'

const emit = defineEmits(['close', 'dirty'])
const { state, run, notify } = inject('workspace')
const titleField = ref(null)
const rich = ref(null)
const sourceField = ref(null)
const editorKey = ref(0)
const search = ref('')
const templates = computed(() => state.value.templates)
const { rows, visible, collapsed, toggleFolder, reveal, path } = useTemplateTree(templates)
const results = computed(() => {
  const query = search.value.trim().toLowerCase()
  return query ? rows.value.filter(t => t.title.toLowerCase().includes(query) || t.body?.toLowerCase().includes(query)) : visible.value
})
const original = ref(null)
const folder = ref(false)
const label = computed(() => folder.value ? '目录' : '模板')
const parentId = ref('')
const initialParent = ref('')
const destinations = computed(() => rows.value.filter(item => item.kind === 'folder' &&
  item.id !== original.value?.id && !item.ancestors.some(a => a.id === original.value?.id)))
const nonempty = computed(() => folder.value && original.value && templates.value.some(t => t.parentId === original.value.id))
const title = ref('')
const body = ref('')
const dirty = computed(() => parentId.value !== initialParent.value ||
  title.value !== (original.value?.title ?? '') || body.value !== (original.value?.body ?? ''))
const references = computed(() => state.value.nodes.filter(node => node.templateIds?.includes(original.value?.id)).length)
const busy = ref(false)
const latest = computed(() => templates.value.find(t => t.id === original.value?.id))
const changed = computed(() => !!original.value && (
  latest.value?.title !== original.value.title || latest.value?.body !== original.value.body ||
  latest.value?.kind !== original.value.kind || latest.value?.parentId !== original.value.parentId
))
const canSave = computed(() => !busy.value && dirty.value && !!title.value.trim() && (folder.value || !!body.value.trim()) &&
  (!parentId.value || destinations.value.some(d => d.id === parentId.value)))
const modeKey = 'prompttree.templateBodyMode'
const source = ref(false)
try {
  source.value = localStorage.getItem(modeKey) === 'source'
} catch { /* 存储不可用时默认使用可视模式。 */ }

watch(source, enabled => {
  try {
    localStorage.setItem(modeKey, enabled ? 'source' : 'visual')
  } catch { /* 仍可在当前页面切换。 */ }
})

function edit(item, newFolder = false, target = '') {
  original.value = item ? { ...item } : null
  folder.value = item ? item.kind === 'folder' : newFolder
  parentId.value = initialParent.value = item ? item.parentId || '' : target
  if (item) reveal(item.id)
  title.value = item?.title ?? ''
  body.value = item?.body ?? ''
  if (!item) nextTick(() => titleField.value?.focus())
}

edit(templates.value[0])
watch(dirty, value => emit('dirty', value), { immediate: true })

async function requestClose() {
  return !busy.value && (!dirty.value || window.confirm(`当前${label.value}尚未保存，确定放弃修改？`))
}
defineExpose({ requestClose })

async function pasteBody(event) {
  const key = editorKey.value
  const template = original.value
  const editor = rich.value
  const field = sourceField.value
  const start = field?.selectionStart
  const end = field?.selectionEnd
  const text = body.value
  const focus = document.activeElement
  const selection = document.getSelection()
  const anchor = selection?.anchorNode
  const offset = selection?.anchorOffset

  function insertPaths(paths) {
    if (!paths?.length) return
    // 落盘期间可能重新编辑了同一个模板、切换模式或离开页面。
    if (busy.value || key !== editorKey.value || template !== original.value ||
        editor !== rich.value || field !== sourceField.value || body.value !== text ||
        focus !== document.activeElement) return false
    if (editor) {
      if (selection?.anchorNode !== anchor || selection?.anchorOffset !== offset) return false
      return editor.insertPaths(paths)
    }
    if (!field || field.selectionStart !== start || field.selectionEnd !== end) return false
    const before = start && field.value[start - 1] !== '\n' ? '\n' : ''
    const after = end < field.value.length && field.value[end] !== '\n' ? '\n' : ''
    field.setRangeText(before + paths.join('\n') + after, start, end, 'end')
    body.value = field.value
  }

  try {
    await pasteImages(event, insertPaths, notify)
  } catch (error) {
    notify(`无法粘贴图片：${error.message || error}`)
  }
}

async function choose(item, newFolder = false) {
  if (item && original.value?.id === item.id && !changed.value) return
  if (await requestClose()) {
    editorKey.value++ // 切换或重新加载时隔离撤销历史。
    const target = original.value?.kind === 'folder' ? original.value.id : initialParent.value
    edit(item, newFolder, rows.value.some(t => t.id === target && t.kind === 'folder') ? target : '')
  }
}

async function close() {
  if (await requestClose()) emit('close')
}

function shortcut(event) {
  if (!(event.ctrlKey || event.metaKey) || event.key.toLowerCase() !== 's') return
  event.preventDefault()
  if (!event.isComposing) save()
}
onMounted(() => window.addEventListener('keydown', shortcut))
onBeforeUnmount(() => window.removeEventListener('keydown', shortcut))

// run 在队列中展开请求参数；此时重新检查，避免排队期间刷新了版本号却覆盖外部修改。
function guardedId() {
  if (changed.value) throw new Error('内容已在外部变更，请先处理版本冲突')
  return original.value.id
}

async function save() {
  if (!canSave.value) return
  const update = !!original.value && !changed.value
  if (changed.value && !window.confirm(`原${label.value}已在外部变更，确定另存为新${label.value}？${folder.value ? '不包含子项。' : ''}`)) return
  busy.value = true
  try {
    const payload = {
      op: 'template',
      title: title.value.trim(), body: folder.value ? '' : body.value,
      kind: folder.value ? 'folder' : '', parentId: parentId.value,
    }
    const response = await run(update ? { ...payload, get id() { return guardedId() } } : payload)
    const id = update ? original.value.id : response.id
    search.value = ''
    edit(templates.value.find(t => t.id === id))
    notify(label.value + (update ? '已保存' : '已创建'))
  } catch {
    // run 已提示错误，保留表单供重试。
  } finally {
    busy.value = false
  }
}

async function removeTemplate() {
  if (busy.value || !original.value || changed.value || nonempty.value) return
  const warning = dirty.value ? '未保存的修改也将丢失。' : ''
  const impact = folder.value ? '' : `将从引用它的 ${references.value} 个节点中移除此模板。`
  if (!window.confirm(`确定永久删除「${original.value.title}」？\n${impact}${warning}此操作无法撤销。`)) return
  busy.value = true
  try {
    await run({ op: 'deleteTemplate', get id() { return guardedId() } })
    search.value = ''
    editorKey.value++
    notify(label.value + '已删除')
    edit(templates.value.find(t => t.id === initialParent.value) || templates.value[0])
  } catch {
    // run 已提示错误，保留当前选择。
  } finally {
    busy.value = false
  }
}
</script>

<template>
    <main class="manager" aria-label="模板管理">
        <aside aria-label="模板库">
          <div class="library">
            <Layers :size="20" />
            <h2>模板库</h2>
            <button class="back" :disabled="busy" @click="close"><ArrowLeft :size="16" />返回任务</button>
          </div>
          <div class="actions">
            <button class="create" :disabled="busy" @click="choose(null)"><Plus :size="16" />新建模板</button>
            <button :disabled="busy" @click="choose(null, true)"><FolderPlus :size="16" />新建目录</button>
          </div>
          <label class="search">
            <Search :size="16" />
            <input v-model="search" type="search" placeholder="搜索名称或内容" aria-label="搜索模板" />
          </label>
          <div class="caption">{{ search.trim() ? '搜索结果' : '模板与目录' }} <span>{{ search.trim() ? results.length : rows.length }}</span></div>
          <div class="list">
            <div v-for="item in results" :key="item.id" class="entry"
              :style="{ paddingLeft: search.trim() ? 0 : Math.min(item.ancestors.length, 8) * 13 + 'px' }">
              <button v-if="item.kind === 'folder' && !search.trim()" class="fold" :aria-label="`展开或收起 ${item.title}`"
                :aria-expanded="!collapsed.has(item.id)" @click="toggleFolder(item.id)"><ChevronRight :size="15" /></button>
              <button class="item" :aria-pressed="original?.id === item.id"
                :title="path(item)" :disabled="busy" @click="choose(item)">
                <Folder v-if="item.kind === 'folder'" :size="16" /><FileText v-else :size="16" />
                <strong>{{ search.trim() ? path(item) : item.title }}</strong>
              </button>
            </div>
            <p v-if="!results.length">{{ templates.length ? '未找到匹配的模板' : '暂无模板' }}</p>
          </div>
        </aside>
      <div class="workspace">
          <header>
            <PenLine :size="18" />
            <h2>{{ original ? '编辑' : '新建' }}{{ label }}</h2>
            <span v-if="original && !folder" class="references"><Link2 :size="16" />{{ references }} 个节点引用</span>
            <span v-if="dirty" class="status">未保存</span>
            <button class="primary" :disabled="!canSave" title="保存 (Ctrl+S)" @click="save">
              <Save :size="16" />{{ changed ? '另存为新' + label : original ? '保存修改' : '创建' + label }}
              <small>Ctrl+S</small>
            </button>
          </header>
        <form @submit.prevent="save">
          <div v-if="changed" class="warning" role="alert">
            原{{ label }}已被外部{{ latest ? '修改' : '删除' }}，当前内容仍保留在编辑区。
            <button type="button" :disabled="busy" @click="choose(latest)">
              {{ latest ? '加载最新版本' : '清空并新建' }}
            </button>
          </div>
          <div class="heading">
            <label for="template-title">{{ label }}名称</label>
            <button v-if="original" type="button" class="danger" :disabled="busy || changed || nonempty" @click="removeTemplate">
              <Trash2 :size="16" />{{ nonempty ? '请先清空目录' : '删除' + label }}
            </button>
          </div>
          <input id="template-title" ref="titleField" v-model="title" :disabled="busy" :placeholder="folder ? '输入目录名称，回车保存' : '例如：输出格式'" required />
          <label class="destination">所属目录
            <select v-model="parentId" :disabled="busy">
              <option value="">根目录</option>
              <option v-for="d in destinations" :key="d.id" :value="d.id">{{ path(d) }}</option>
            </select>
          </label>
          <p v-if="folder">保存后，选中此目录再新建即可添加子目录或模板。修改所属目录并保存可移动整个目录。</p>
          <template v-else>
          <div class="body-heading">
            <span id="body-label">模板内容</span>
            <div class="modes" role="group" aria-label="编辑模式">
              <button type="button" :disabled="busy" :aria-pressed="!source" @click="source = false"><FileText :size="16" />可视</button>
              <button type="button" :disabled="busy" :aria-pressed="source" @click="source = true"><Code2 :size="16" />源码</button>
            </div>
          </div>
          <div :key="editorKey" class="body-editor" :inert="busy" role="group" aria-labelledby="body-label"
            @paste.capture="pasteBody">
            <RichBody v-if="!source" ref="rich" v-model="body" />
            <textarea v-else ref="sourceField" v-model="body" aria-labelledby="body-label" spellcheck="false"
              placeholder="输入需要重复使用的提示词或约束…" required></textarea>
          </div>
          <ImageLinks v-if="source" :text="body" />
          </template>
        </form>
      </div>
    </main>
</template>

<style scoped>
.manager {
  display: flex; height: 100vh; overflow: hidden; color: var(--ink); background: var(--panel); font-size: 13px;
  --gutter: 14px;
}
header, button, .library, .caption, .search, .heading, .body-heading, .warning, .references, .status {
  display: flex; align-items: center; gap: 8px;
}
button { padding: 0 12px; height: 34px; border-radius: 8px; justify-content: center; flex: none; white-space: nowrap; }
h2 { font-size: 17px; font-weight: 600; margin: 0; }
aside, .workspace, form { display: flex; flex-direction: column; min-width: 0; }
aside {
  --focus: #adcbff; --scroll-thumb: #435675; --scroll-hover: #6981a5;
  flex: 0 0 clamp(264px, 22vw, 312px); color: #eff4ff; background: var(--nav);
}
.library, header { flex: 0 0 52px; border-bottom: 1px solid var(--line); }
.library { padding: 0 18px; border-color: #ffffff1a; }
.library > svg { color: #95b5ff; }
.back { margin-left: auto; color: #cbd8f1; background: #ffffff0d; font-size: 12px; height: 32px; }
.actions { display: flex; gap: 6px; margin: 10px 16px; }
.actions button { flex: 1; padding: 0 5px; border: 1px solid #ffffff26; }
.create, .primary { color: white; background: var(--accent); height: 34px; font-weight: 600; }
.create:hover:enabled, .primary:hover:enabled { filter: brightness(1.1); }
.search { margin: 0 16px; padding: 0 10px; color: #abbcd9; border: 1px solid #ffffff26; background: #ffffff09; border-radius: 8px; }
.search:focus-within { border-color: var(--focus); }
.search input { flex: 1; min-width: 0; border: 0; padding: 0; height: 34px; background: transparent; color: white; color-scheme: dark; outline: none; }
.search input::placeholder { color: #abbcd9; }
.caption { margin: 10px 20px 2px; color: #afc0dd; font-size: 12px; }
.caption span { font-variant-numeric: tabular-nums; }
.list { overflow: auto; padding: 4px 12px 16px; }
.entry { display: flex; align-items: center; }
.fold { width: 22px; padding: 0; }
.fold[aria-expanded=true] svg { transform: rotate(90deg); }
.item { flex: 1; min-width: 0; justify-content: flex-start; height: 31px; padding: 0 6px; color: #e3ebfe; }
.item:only-child { margin-left: 22px; }
.item svg { flex: none; }
.destination { display: flex; align-items: center; gap: 10px; margin-top: 10px; }
.destination select { flex: 1; min-width: 0; padding: 6px; color: var(--ink); background: var(--panel); border: 1px solid var(--line); border-radius: 6px; font: inherit; }
form p { color: var(--muted); }
.back:hover:enabled, .list button:hover:enabled { background: #ffffff10; }
.list button[aria-pressed=true] { background: #2b4270; color: white; box-shadow: inset 3px 0 #80a6ff; }
.list svg { color: #9fbaff; }
.list strong, .list span { text-overflow: ellipsis; overflow: hidden; }
.list strong { font-weight: 500; font-size: 13px; }
.list span, .list p { grid-column: 2; color: #afbfdb; font-size: 12px; }
.list p { text-align: center; }
.workspace { flex: 1; }
header { padding: 0 var(--gutter); }
header > svg { color: var(--accent); }
.references { padding-left: 16px; margin-left: 8px; border-left: 1px solid var(--line); color: var(--muted); font-size: 12px; }
.status { margin-left: auto; margin-right: 8px; color: #90501c; font-size: 12px; }
.status::before { content: ''; width: 7px; height: 7px; background: var(--warm); border-radius: 50%; }
.primary { margin-left: auto; }
.status + .primary { margin-left: 0; }
small { background: #ffffff20; font-weight: 400; border-radius: 5px; padding: 0 5px; }
form {
  flex: 1; margin: 12px var(--gutter); padding: 12px 16px; overflow: auto;
  background: var(--paper); border: 1px solid var(--line); border-radius: 14px; box-shadow: var(--shadow);
}
.warning { margin-bottom: 12px; padding: 8px 12px; color: #834c11; background: #fff6e6; border-radius: 8px; flex-wrap: wrap; }
.warning button { margin-left: auto; background: var(--paper); }
.heading, .body-heading { min-height: 32px; justify-content: space-between; }
.body-heading { margin: 8px 0; }
form label, #body-label { font-weight: 600; }
form input { padding: 4px 0 8px; font-size: 18px; font-weight: 600; border: 0; border-bottom: 1px solid var(--line); }
form input::placeholder { color: #95a3ba; font-weight: 400; }
form input:focus { outline: none; border-color: var(--accent); }
.body-editor:focus-within { border-color: var(--accent); box-shadow: 0 0 0 3px var(--soft); }
.modes { display: flex; padding: 3px; background: var(--panel); border-radius: 10px; }
.modes button { height: 32px; gap: 6px; color: var(--muted); }
.modes button:hover:enabled { color: var(--accent); }
.modes button[aria-pressed=true] { color: var(--accent); background: var(--paper); box-shadow: 0 1px 5px #2033541a; }
.body-editor { display: flex; flex: 1; min-height: 200px; border: 1px solid var(--line); border-radius: 10px; overflow: hidden; }
.body-editor :deep(.format) { border-radius: 0; padding: 6px 10px; border-bottom: 1px solid var(--line); }
.body-editor :deep(.scroll) { padding-inline: 18px; }
textarea { flex: 1; border: 0; outline: none; resize: none; padding: 14px 18px; font: 14px/1.8 Consolas, monospace; }
.danger { color: #ac443f; padding: 0 8px; font-size: 12px; }
.danger:hover:not(:disabled) { color: #a2322b; background: #fff1ef; }
</style>
