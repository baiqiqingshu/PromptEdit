<script setup>
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ArrowLeft, Layers, Plus, Save, Search, Trash2 } from 'lucide-vue-next'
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
      <header>
        <button :disabled="busy" @click="close"><ArrowLeft :size="16" />返回任务</button>
        <Layers :size="19" />
        <h2>模板管理</h2>
        <span v-if="dirty" class="status">未保存</span>
        <button class="primary" :disabled="!canSave" title="保存模板 (Ctrl+S)" @click="save">
          <Save :size="15" />{{ changed ? '另存为新模板' : original ? '保存修改' : '创建模板' }}
          <small>Ctrl+S</small>
        </button>
      </header>
      <div class="workspace">
        <aside>
          <button class="create" :disabled="busy" @click="choose(null)"><Plus :size="16" />新建模板</button>
          <label class="search">
            <Search :size="15" />
            <input v-model="search" type="search" placeholder="搜索名称或内容" aria-label="搜索模板" />
          </label>
          <div class="list">
            <button v-for="item in results" :key="item.id" :aria-pressed="original?.id === item.id"
              :title="item.title" :disabled="busy" @click="choose(item)">
              <strong>{{ item.title }}</strong>
              <span>{{ item.body.slice(0, 100) }}</span>
            </button>
            <p v-if="!results.length">{{ templates.length ? '未找到匹配的模板' : '暂无模板' }}</p>
          </div>
        </aside>
        <form @submit.prevent="save">
          <div class="heading">
            <h3>{{ original ? '编辑模板' : '新建模板' }}</h3>
            <span v-if="original">{{ references }} 个节点引用</span>
            <button v-if="original" type="button" class="danger" :disabled="busy || changed" @click="removeTemplate">
              <Trash2 :size="15" />删除模板
            </button>
          </div>
          <div v-if="changed" class="warning" role="alert">
            原模板已被外部{{ latest ? '修改' : '删除' }}，当前内容仍保留在编辑区。
            <button type="button" :disabled="busy" @click="choose(latest)">
              {{ latest ? '加载最新版本' : '清空并新建' }}
            </button>
          </div>
          <label for="template-title">模板名称</label>
          <input id="template-title" ref="titleField" v-model="title" :disabled="busy" placeholder="例如：输出格式" required />
          <div class="body-heading">
            <span id="body-label">模板内容</span>
            <div class="modes" role="group" aria-label="编辑模式">
              <button type="button" :disabled="busy" :aria-pressed="!source" @click="source = false">可视</button>
              <button type="button" :disabled="busy" :aria-pressed="source" @click="source = true">源码</button>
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
  flex: 1; display: flex; flex-direction: column; height: 100vh; min-width: 0;
  overflow: hidden; color: var(--ink); background: white; font-size: 13px;
}
header, button, .search, .heading, .body-heading, .warning { display: flex; align-items: center; gap: 8px; }
header { padding: 12px 20px; border-bottom: 1px solid var(--line); color: var(--accent); }
header button:first-child { margin-right: 12px; color: var(--ink); }
header h2 { margin-right: auto; }
small { opacity: .8; }
h2, h3 { font-size: 16px; font-weight: 600; margin: 0; color: var(--ink); }
button, input, textarea, .search {
  box-sizing: border-box; font: inherit; color: inherit; border: 1px solid var(--line); border-radius: 7px; background: white;
}
button { padding: 0 14px; height: 34px; cursor: pointer; justify-content: center; flex: none; white-space: nowrap; }
button:hover:not(:disabled) { background: var(--soft); color: var(--accent); }
button:disabled { opacity: .5; cursor: default; }
.workspace { display: flex; flex: 1; min-height: 0; }
aside, form { display: flex; flex-direction: column; min-width: 0; }
aside { width: clamp(190px, 25vw, 320px); background: var(--panel); padding: 16px 12px; border-right: 1px solid var(--line); gap: 12px; }
.create { color: var(--accent); font-weight: 600; }
.search { padding: 0 10px; color: var(--muted); flex: none; }
.search input { flex: 1; min-width: 0; border: 0; padding: 0; height: 32px; color: var(--ink); outline: none; }
.list { overflow: auto; }
.list button { display: block; width: 100%; text-align: left; padding: 10px; height: auto; background: transparent; border: 0; margin-bottom: 3px; }
.list button[aria-pressed=true] { background: var(--soft); color: var(--accent); box-shadow: inset 3px 0 var(--accent); }
.list strong, .list span { display: block; text-overflow: ellipsis; overflow: hidden; }
.list strong { font-weight: 600; }
.list span, .heading span, .list p { color: var(--muted); font-size: 12px; }
.list span { margin-top: 5px; }
.list p { text-align: center; }
form { flex: 1; padding: 20px clamp(18px, 3vw, 48px) 24px; overflow: auto; }
.status { color: #986020; font-size: 12px; }
.warning { margin-top: 10px; padding: 8px 12px; color: #834c11; background: #fff6e6; border-radius: 7px; flex-wrap: wrap; }
.warning button, .danger { margin-left: auto; }
form label, .body-heading { margin: 14px 0 7px; font-weight: 500; justify-content: space-between; }
form input, textarea { padding: 9px 11px; width: 100%; font-size: 14px; }
form input:focus, .body-editor:focus-within, .search:focus-within { outline: none; border-color: var(--accent); box-shadow: 0 0 0 3px var(--soft); }
.modes { display: flex; padding: 3px; background: var(--panel); border-radius: 7px; }
.modes button { height: 26px; font-size: 12px; border: 0; background: transparent; color: var(--muted); }
.modes button[aria-pressed=true] { color: var(--accent); background: white; box-shadow: 0 1px 4px #16352520; }
.body-editor { display: flex; flex: 1; min-height: 200px; border: 1px solid var(--line); border-radius: 8px; overflow: hidden; }
.body-editor :deep(.scroll) { padding-inline: 18px; }
textarea { flex: 1; border: 0; outline: none; resize: none; padding: 14px 18px; line-height: 1.8; font-family: Consolas, monospace; }
.primary { color: white; background: var(--accent); border: 0; }
.primary:hover:not(:disabled) { color: white; background: var(--accent); filter: brightness(.92); }
.danger { color: #b44038; border: 0; padding: 0 7px; }
.danger:hover:not(:disabled) { color: #a2322b; background: #fff1ef; }
@media (max-width: 680px) {
  header, form, aside { padding: 12px; }
  small { display: none; }
  aside { width: 32%; }
  .heading { flex-wrap: wrap; }
}
</style>
