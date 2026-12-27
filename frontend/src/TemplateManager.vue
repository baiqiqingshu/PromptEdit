<script setup>
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ArrowLeft, Code2, FileText, Layers, Link2, PenLine, Plus, Save, Search, Trash2 } from 'lucide-vue-next'
import RichBody from './RichBody.vue'
import ImageLinks from './ImageLinks.vue'
import { pasteImages } from './imagePaste.js'

const emit = defineEmits(['close', 'dirty'])
const { state, run, notify } = inject('workspace')
const titleField = ref(null)
const rich = ref(null)
const sourceField = ref(null)
const editorKey = ref(0)
const search = ref('')
const templates = computed(() => state.value.templates)
const results = computed(() => {
  const query = search.value.trim().toLowerCase()
  return templates.value.filter(t => !query || t.title.toLowerCase().includes(query) || t.body.toLowerCase().includes(query))
})
const original = ref(null)
const title = ref('')
const body = ref('')
const dirty = computed(() => title.value !== (original.value?.title ?? '') || body.value !== (original.value?.body ?? ''))
const references = computed(() => state.value.nodes.filter(node => node.templateIds?.includes(original.value?.id)).length)
const busy = ref(false)
const latest = computed(() => templates.value.find(t => t.id === original.value?.id))
const changed = computed(() => !!original.value && (
  latest.value?.title !== original.value.title || latest.value?.body !== original.value.body
))
const canSave = computed(() => !busy.value && dirty.value && !!title.value.trim() && !!body.value.trim())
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

function edit(item) {
  original.value = item ? { ...item } : null
  title.value = item?.title ?? ''
  body.value = item?.body ?? ''
  if (!item) nextTick(() => titleField.value?.focus())
}

edit(templates.value[0])
watch(dirty, value => emit('dirty', value), { immediate: true })

async function requestClose() {
  return !busy.value && (!dirty.value || window.confirm('当前模板尚未保存，确定放弃修改？'))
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

async function choose(item) {
  if (item && original.value?.id === item.id && !changed.value) return
  if (await requestClose()) {
    editorKey.value++ // 切换或重新加载时隔离撤销历史。
    edit(item)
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
  if (changed.value) throw new Error('模板已在外部变更，请先处理版本冲突')
  return original.value.id
}

async function save() {
  if (!canSave.value) return
  const update = !!original.value && !changed.value
  if (changed.value && !window.confirm('原模板已在外部变更，确定将当前内容另存为新模板？')) return
  busy.value = true
  try {
    const response = await run({
      op: 'template', get id() { return update ? guardedId() : undefined },
      title: title.value.trim(), body: body.value,
    })
    const id = update ? original.value.id : response.id
    search.value = ''
    edit(templates.value.find(t => t.id === id))
    notify(update ? '模板已保存' : '模板已创建')
  } catch {
    // run 已提示错误，保留表单供重试。
  } finally {
    busy.value = false
  }
}

async function removeTemplate() {
  if (busy.value || !original.value || changed.value) return
  const warning = dirty.value ? '未保存的修改也将丢失。' : ''
  if (!window.confirm(`确定永久删除「${original.value.title}」？\n将从引用它的 ${references.value} 个节点中移除此模板。${warning}此操作无法撤销。`)) return
  busy.value = true
  try {
    await run({ op: 'deleteTemplate', get id() { return guardedId() } })
    search.value = ''
    editorKey.value++
    edit(templates.value[0])
    notify('模板已删除')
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
          <button class="create" :disabled="busy" @click="choose(null)"><Plus :size="16" />新建模板</button>
          <label class="search">
            <Search :size="16" />
            <input v-model="search" type="search" placeholder="搜索名称或内容" aria-label="搜索模板" />
          </label>
          <div class="caption">{{ search.trim() ? '搜索结果' : '全部模板' }} <span>{{ results.length }}</span></div>
          <div class="list">
            <button v-for="item in results" :key="item.id" :aria-pressed="original?.id === item.id"
              :title="item.title" :disabled="busy" @click="choose(item)">
              <FileText :size="16" />
              <strong>{{ item.title }}</strong>
              <span>{{ item.body.slice(0, 100) }}</span>
            </button>
            <p v-if="!results.length">{{ templates.length ? '未找到匹配的模板' : '暂无模板' }}</p>
          </div>
        </aside>
      <div class="workspace">
          <header>
            <PenLine :size="18" />
            <h2>{{ original ? '编辑模板' : '新建模板' }}</h2>
            <span v-if="original" class="references"><Link2 :size="16" />{{ references }} 个节点引用</span>
            <span v-if="dirty" class="status">未保存</span>
            <button class="primary" :disabled="!canSave" title="保存模板 (Ctrl+S)" @click="save">
              <Save :size="16" />{{ changed ? '另存为新模板' : original ? '保存修改' : '创建模板' }}
              <small>Ctrl+S</small>
            </button>
          </header>
        <form @submit.prevent="save">
          <div v-if="changed" class="warning" role="alert">
            原模板已被外部{{ latest ? '修改' : '删除' }}，当前内容仍保留在编辑区。
            <button type="button" :disabled="busy" @click="choose(latest)">
              {{ latest ? '加载最新版本' : '清空并新建' }}
            </button>
          </div>
          <div class="heading">
            <label for="template-title">模板名称</label>
            <button v-if="original" type="button" class="danger" :disabled="busy || changed" @click="removeTemplate">
              <Trash2 :size="16" />删除模板
            </button>
          </div>
          <input id="template-title" ref="titleField" v-model="title" :disabled="busy" placeholder="例如：输出格式" required />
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
        </form>
      </div>
    </main>
</template>

<style scoped>
.manager {
  display: flex; height: 100vh; overflow: hidden; color: var(--ink); background: var(--panel); font-size: 13px;
  --gutter: clamp(18px, 2.2vw, 36px);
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
.library, header { flex: 0 0 68px; border-bottom: 1px solid var(--line); }
.library { padding: 0 18px; border-color: #ffffff1a; }
.library > svg { color: #95b5ff; }
.back { margin-left: auto; color: #cbd8f1; background: #ffffff0d; font-size: 12px; height: 32px; }
.create { margin: 18px 16px 12px; }
.create, .primary { color: white; background: var(--accent); height: 36px; font-weight: 600; }
.create:hover:enabled, .primary:hover:enabled { filter: brightness(1.1); }
.search { margin: 0 16px; padding: 0 10px; color: #abbcd9; border: 1px solid #ffffff26; background: #ffffff09; border-radius: 8px; }
.search:focus-within { border-color: var(--focus); }
.search input { flex: 1; min-width: 0; border: 0; padding: 0; height: 34px; background: transparent; color: white; color-scheme: dark; outline: none; }
.search input::placeholder { color: #abbcd9; }
.caption { margin: 22px 20px 6px; color: #afc0dd; font-size: 12px; }
.caption span { font-variant-numeric: tabular-nums; }
.list { overflow: auto; padding: 4px 12px 16px; }
.list button {
  display: grid; grid-template-columns: 16px minmax(0, 1fr); gap: 3px 10px; width: 100%; text-align: left;
  padding: 11px 12px; height: auto; margin-bottom: 4px; color: #e3ebfe; border-radius: 10px;
}
.back:hover:enabled, .list button:hover:enabled { background: #ffffff10; }
.list button[aria-pressed=true] { background: #2b4270; color: white; box-shadow: inset 3px 0 #80a6ff; }
.list svg { color: #9fbaff; }
.list strong, .list span { text-overflow: ellipsis; overflow: hidden; }
.list strong { font-weight: 600; font-size: 14px; }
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
  flex: 1; margin: 22px var(--gutter) 26px; padding: 22px clamp(22px, 3vw, 52px) 28px; overflow: auto;
  background: var(--paper); border: 1px solid var(--line); border-radius: 14px; box-shadow: var(--shadow);
}
.warning { margin-bottom: 12px; padding: 8px 12px; color: #834c11; background: #fff6e6; border-radius: 8px; flex-wrap: wrap; }
.warning button { margin-left: auto; background: var(--paper); }
.heading, .body-heading { min-height: 32px; justify-content: space-between; }
.body-heading { margin: 18px 0 10px; }
form label, #body-label { font-weight: 600; }
form input { padding: 8px 0 14px; font-size: 22px; font-weight: 600; border: 0; border-bottom: 1px solid var(--line); }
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
@media (max-width: 1150px), (max-height: 740px) {
  .manager { --gutter: 18px; }
  form { margin-block: 14px 18px; padding: 14px 22px 20px; }
  .body-heading { margin-block: 12px 8px; }
}
</style>
