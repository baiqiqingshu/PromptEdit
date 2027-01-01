<script setup>
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ArrowLeft, Code2, FileText, Layers, Link2, PenLine, Plus, Save, Search, Trash2 } from 'lucide-vue-next'
import RichBody from './RichBody.vue'
import ImageLinks from './ImageLinks.vue'
import TemplateDeleteDialog from './TemplateDeleteDialog.vue'
import { pasteBodyData } from './imagePaste.js'
import { ChevronRight, Ellipsis, Folder, FolderPlus, ListPlus } from 'lucide-vue-next'
import { templateMoveRequest, useTemplateTree } from './templateTree.js'
import { readSession, writeSession } from './session.js'

const emit = defineEmits(['close', 'dirty', 'createTopic'])
const { state, run, notify } = inject('workspace')
const selectionKey = 'lastTemplateId'
const templateList = ref(null)
const deleteDialog = ref(null)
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
const title = ref('')
const body = ref('')
const dirty = computed(() => parentId.value !== initialParent.value ||
  title.value !== (original.value?.title ?? '') || body.value !== (original.value?.body ?? ''))
const referenceCount = id => state.value.nodes.filter(node => node.templateIds?.includes(id)).length
const references = computed(() => referenceCount(original.value?.id))
const busy = ref(false)
const latest = computed(() => templates.value.find(t => t.id === original.value?.id))
const changed = computed(() => !!original.value && (
  latest.value?.title !== original.value.title || latest.value?.body !== original.value.body ||
  latest.value?.kind !== original.value.kind || (latest.value?.parentId || '') !== initialParent.value
))
const missingParent = computed(() => !!parentId.value && !destinations.value.some(d => d.id === parentId.value))
const canSave = computed(() => !busy.value && dirty.value && !!title.value.trim() && (folder.value || !!body.value.trim()) &&
  !missingParent.value)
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
  title.value = item?.title ?? ''
  body.value = item?.body ?? ''
  if (!item) {
    nextTick(() => titleField.value?.focus())
    return
  }
  writeSession(selectionKey, item.id)
  reveal(item.id)
  nextTick(() => templateList.value?.querySelector('.entry.current')?.scrollIntoView({ block: 'nearest' }))
}

const lastId = readSession(selectionKey, '')
edit(templates.value.find(item => item.id === lastId) ?? templates.value[0])
watch(dirty, value => emit('dirty', value), { immediate: true })

async function requestClose() {
  return !busy.value && (!dirty.value || window.confirm(`当前${label.value}尚未保存，确定放弃修改？`))
}
function refreshCurrent() {
  if (busy.value || dirty.value || !changed.value) return
  editorKey.value++
  edit(latest.value ?? templates.value[0])
}

defineExpose({ requestClose, refreshCurrent, dirty, busy })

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
    await pasteBodyData(event, editor, field, insertPaths, notify)
  } catch (error) {
    notify(`无法粘贴图片：${error.message || error}`)
  }
}

async function choose(item, newFolder = false, target = '') {
  if (busy.value) return false
  if (item && original.value?.id === item.id && !changed.value) return true
  if (!await requestClose()) return false
  editorKey.value++ // 切换或重新加载时隔离撤销历史。
  collapsed.value.delete(target)
  edit(item, newFolder, target || '')
  return true
}

async function renameFolder(item) {
  if (item.id === original.value?.id && changed.value) return notify('请先处理当前目录的版本冲突')
  if (!await choose(item)) return
  await nextTick()
  titleField.value?.focus()
  titleField.value?.select()
}

async function close() {
  if (await requestClose()) emit('close')
}

async function createTopic(item) {
  if (await requestClose()) emit('createTopic', item.id)
}

const menu = ref(null)
const menuItem = ref(null)
let trigger

function dismissMenu(restore = false) {
  if (restore) trigger?.focus({ preventScroll: true })
  menuItem.value = null
  trigger = null
}

function menuAction(action) {
  const item = menuItem.value
  dismissMenu(true)
  action(item)
}

async function openMenu(event, item) {
  if (trigger === event.currentTarget) return dismissMenu(true)
  trigger = event.currentTarget
  const box = trigger.getBoundingClientRect()
  menuItem.value = item
  await nextTick()
  const el = menu.value
  if (!el) return
  el.style.left = `${Math.max(6, box.right - el.offsetWidth)}px`
  el.style.top = `${box.bottom + el.offsetHeight + 10 <= innerHeight ? box.bottom + 4 : Math.max(6, box.top - el.offsetHeight - 4)}px`
  el.querySelector('button:enabled')?.focus({ preventScroll: true })
}

function menuKey(event) {
  if (event.key === 'Escape' || event.key === 'Tab') {
    if (event.key === 'Escape') event.preventDefault()
    return dismissMenu(true)
  }
  const items = [...menu.value.querySelectorAll('button:enabled')]
  const i = items.indexOf(document.activeElement)
  const next = { ArrowDown: i + 1, ArrowUp: i - 1, Home: 0, End: -1 }[event.key]
  if (next == null) return
  event.preventDefault()
  items[(next + items.length) % items.length].focus()
}

watch(menuItem, (item, _, cleanup) => {
  if (!item) return
  const outside = e => {
    if (!trigger?.contains(e.target) && !menu.value?.contains(e.target)) dismissMenu()
  }
  const hide = () => dismissMenu()
  document.addEventListener('pointerdown', outside, true)
  window.addEventListener('blur', hide)
  window.addEventListener('resize', hide)
  cleanup(() => {
    document.removeEventListener('pointerdown', outside, true)
    window.removeEventListener('blur', hide)
    window.removeEventListener('resize', hide)
  })
})
watch([results, busy, () => state.value.revision], () => dismissMenu())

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

async function removeTemplate({ id, kind, title: name, parentId: parentKey }) {
  if (busy.value) return
  const current = id === original.value?.id
  const directory = kind === 'folder'
  const affected = directory && [initialParent.value, parentId.value, latest.value?.parentId].includes(id)
  if (changed.value && (current || affected)) return notify(`请先处理当前${label.value}的版本冲突`)
  const revision = state.value.revision
  const focus = document.activeElement
  const target = parentKey || ''
  let impact, draft
  if (directory) {
    const parent = templates.value.find(t => t.id === target)
    const destination = parent ? `「${parent.title}」` : '根目录'
    const children = templates.value.filter(t => t.parentId === id)
    const folders = children.filter(t => t.kind === 'folder').length
    const files = children.length - folders
    const contents = [folders && `${folders} 个子目录`, files && `${files} 个模板`].filter(Boolean).join('和')
    impact = contents
      ? `${contents}将移至${destination}，模板内容和引用不变。`
      : '这是一个空目录，不影响任何模板或引用。'
    if (!current && parentId.value === id && dirty.value) draft = `当前草稿会保留，所属目录改为${destination}。`
  } else {
    const count = referenceCount(id)
    impact = count ? `将同时移除 ${count} 个节点对该模板的引用。` : '目前没有节点引用此模板。'
  }
  // 从询问到提交共用同一把锁，避免快捷键保存、窗口关闭确认或重复删除。
  busy.value = true
  try {
    if (!await deleteDialog.value.ask({
      name, directory, label: directory ? '目录' : '模板', impact, draft, discard: current && dirty.value,
    })) return
    if (directory) {
      await run({ op: 'dissolveTemplateFolder', id }, revision)
      collapsed.value.delete(id)
    } else {
      await run({ op: 'deleteTemplate', id }, revision)
    }
    notify(directory ? '目录已删除' : '模板已删除')
    if (current) {
      search.value = ''
      editorKey.value++
      if (!templates.value.length) writeSession(selectionKey, '')
      edit(templates.value.find(t => t.id === target) || templates.value[0])
    } else if (affected) {
      // 只同步本次上移造成的父级变化，不重载编辑器或覆盖草稿中另选的目录。
      if (initialParent.value === id) {
        initialParent.value = target
        if (original.value) original.value.parentId = target
      }
      if (parentId.value === id) parentId.value = target
    }
  } catch {
    // run 已提示错误，保留当前选择。
  } finally {
    busy.value = false
    nextTick(() => {
      if (document.activeElement !== document.body) return
      const list = templateList.value
      const fallback = list?.querySelector('.current .item') || list?.querySelector('.item') || titleField.value
      // 编辑区的删除按钮可能已指向另一个模板。
      const restore = focus?.isConnected && focus.matches('button:enabled') && templates.value.some(t => t.id === id)
      const element = restore ? focus : fallback
      element?.focus()
    })
  }
}

const dragType = 'application/x-prompttree-template'
const dragging = ref(null)
const dropTarget = ref(null)
const inside = computed(() => {
  const move = dropTarget.value
  return move && !move.beforeId && !move.afterId ? move.parentId : null
})
let expandTimer

function startDrag(event, item) {
  if (busy.value) return event.preventDefault()
  if (original.value?.id === item.id && (dirty.value || changed.value)) {
    notify('请先保存修改或处理版本冲突，再移动当前项')
    return event.preventDefault()
  }
  event.dataTransfer.effectAllowed = 'move'
  event.dataTransfer.setData(dragType, item.id)
  dragging.value = { id: item.id, kind: item.kind, parentId: item.parentId, revision: state.value.revision }
}

function highlight(move) {
  const previous = inside.value
  dropTarget.value = move
  const id = inside.value
  if (previous === id) return
  clearTimeout(expandTimer)
  if (id && collapsed.value.has(id) && !search.value.trim()) {
    expandTimer = setTimeout(() => collapsed.value.delete(id), 500)
  }
}

function endDrag() {
  highlight(null)
  dragging.value = null
}
onBeforeUnmount(endDrag)
watch(() => state.value.revision, endDrag)

function leaveTarget(event) {
  if (!event.currentTarget.contains(event.relatedTarget)) highlight(null)
}

async function handleDrag(event, target) {
  const source = dragging.value
  if (!source || !event.dataTransfer.types.includes(dragType)) return
  event.preventDefault()
  const move = templateMoveRequest(event, source, target)
  if (!move || busy.value || (source.id === original.value?.id && (dirty.value || changed.value))) {
    highlight(null)
    event.dataTransfer.dropEffect = 'none'
    return
  }
  event.dataTransfer.dropEffect = 'move'
  if (event.type === 'dragover') return highlight(move)
  endDrag()
  busy.value = true
  try {
    await run(move, source.revision)
    reveal(source.id)
    if (original.value?.id === source.id) edit(latest.value)
    const side = move.beforeId ? '之前' : move.afterId ? '之后' : ''
    notify(`已移动到${target ? path(target) : '根目录'}${side}`)
  } catch {
    // run 已提示错误，保留当前草稿。
  } finally {
    busy.value = false
  }
}
</script>

<template>
    <main class="manager" aria-label="模板管理">
        <TemplateDeleteDialog ref="deleteDialog" />
        <aside aria-label="模板库">
          <div class="library">
            <Layers :size="20" />
            <h2>模板库</h2>
            <button class="back" :disabled="busy" @click="close"><ArrowLeft :size="16" />返回任务</button>
          </div>
          <label class="search">
            <Search :size="16" />
            <input v-model="search" type="search" placeholder="搜索名称或内容" aria-label="搜索模板" />
          </label>
          <div class="caption" :class="{ inside: inside === '' }"
            @dragover="handleDrag($event)" @drop="handleDrag($event)" @dragleave="leaveTarget">
            <strong>{{ dragging ? '拖到此处移至根级' : search.trim() ? '搜索结果' : '模板与目录' }}</strong>
            <span v-if="!dragging">{{ search.trim() ? results.length : rows.length }}</span>
            <button title="在根目录新建目录" :disabled="busy" @click="choose(null, true)"><FolderPlus :size="16" /></button>
            <button class="create" title="在根目录新建模板" :disabled="busy" @click="choose(null)"><Plus :size="17" /></button>
          </div>
          <div ref="templateList" class="list" @scroll="dismissMenu()"
            @dragover.self="handleDrag($event)" @drop.self="handleDrag($event)" @dragleave="leaveTarget">
            <div v-for="item in results" :key="item.id" class="entry"
              :class="{ current: original?.id === item.id, dragging: dragging?.id === item.id, inside: inside === item.id,
                before: dropTarget?.beforeId === item.id, after: dropTarget?.afterId === item.id }"
              :style="{ '--indent': (search.trim() ? 0 : Math.min(item.ancestors.length, 10) * 11) + 'px' }"
              :draggable="!busy" @dragstart="startDrag($event, item)" @dragend="endDrag" @dragleave="leaveTarget"
              @dragover="handleDrag($event, item)" @drop="handleDrag($event, item)">
              <button v-if="item.kind === 'folder' && !search.trim()" class="fold" :aria-label="`展开或收起 ${item.title}`"
                :aria-expanded="!collapsed.has(item.id)" @click="toggleFolder(item.id)"><ChevronRight :size="15" /></button>
              <button class="item" :aria-pressed="original?.id === item.id"
                :title="path(item)" :disabled="busy" @click="$event.detail < 2 && choose(item)"
                @keydown.f2.prevent="item.kind === 'folder' && renameFolder(item)"
                @dblclick="item.kind === 'folder' && !search.trim() && toggleFolder(item.id)">
                <Folder v-if="item.kind === 'folder'" :size="14" /><FileText v-else :size="14" />
                <span v-if="search.trim() && item.ancestors.length" class="prefix">{{ item.ancestors.map(a => a.title).join(' / ') }} /</span>
                <strong>{{ item.title }}</strong>
              </button>
              <button class="quick add" :title="item.kind === 'folder' ? '在此目录新建模板' : '新建同级模板'"
                :disabled="busy" @click="choose(null, false, item.kind === 'folder' ? item.id : item.parentId)"><Plus :size="15" /></button>
              <button v-if="item.kind === 'folder'" class="quick" title="目录操作：重命名、新建子目录、创建专题、删除目录"
                :aria-label="`目录操作：${path(item)}`" aria-haspopup="menu" :aria-expanded="menuItem?.id === item.id"
                :disabled="busy" @click="openMenu($event, item)" @keydown.down.prevent="openMenu($event, item)"><Ellipsis :size="17" /></button>
              <template v-else>
                <button class="quick" title="新建同级目录"
                  :disabled="busy" @click="choose(null, true, item.parentId)"><FolderPlus :size="15" /></button>
                <button class="quick remove" title="删除模板"
                  :disabled="busy || (original?.id === item.id && changed)" @click="removeTemplate(item)"><Trash2 :size="14" /></button>
              </template>
            </div>
            <p v-if="!results.length">{{ templates.length ? '未找到匹配的模板' : '暂无模板' }}</p>
          </div>
          <div v-if="menuItem" ref="menu" class="folder-menu" role="menu" :aria-label="path(menuItem)" @keydown="menuKey">
            <button role="menuitem" tabindex="-1" :disabled="original?.id === menuItem.id && changed"
              @click="menuAction(renameFolder)"><PenLine />重命名目录<span>F2</span></button>
            <button role="menuitem" tabindex="-1" @click="menuAction(item => choose(null, true, item.id))"><FolderPlus />新建子目录</button>
            <button role="menuitem" tabindex="-1" @click="menuAction(createTopic)"><ListPlus />从该目录创建专题</button>
            <button role="menuitem" tabindex="-1" class="danger" :disabled="original?.id === menuItem.id && changed"
              @click="menuAction(removeTemplate)"><Trash2 />删除目录</button>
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
            <button v-if="original" type="button" class="danger" :disabled="busy || changed" @click="removeTemplate(original)">
              <Trash2 :size="16" />删除{{ label }}
            </button>
          </div>
          <input id="template-title" ref="titleField" v-model="title" :disabled="busy" :placeholder="folder ? '输入目录名称，回车保存' : '例如：输出格式'" required />
          <label class="destination">所属目录
            <select v-model="parentId" :disabled="busy">
              <option value="">根目录</option>
              <option v-if="missingParent" :value="parentId" disabled>原目录已不可用，请重新选择</option>
              <option v-for="d in destinations" :key="d.id" :value="d.id">{{ path(d) }}</option>
            </select>
          </label>
          <p v-if="folder">在左侧目录的更多操作中可重命名、新建子目录、创建专题或删除目录。拖到同类项的上、下边缘可排序，拖到目录中部可移入，拖到顶部可移至根级。</p>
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
  --subtle: #afbfda;
  flex: 0 0 264px; color: #e2eafb; background: var(--nav);
}
.library, header { flex: 0 0 52px; border-bottom: 1px solid var(--line); }
.library { padding: 0 18px; border-color: #ffffff1a; }
.library > svg { color: #95b5ff; }
.back { margin-left: auto; color: #cbd8f1; background: #ffffff0d; font-size: 12px; height: 32px; }
.create, .primary { color: white; background: var(--accent); height: 34px; font-weight: 600; }
.create:hover:enabled, .primary:hover:enabled { filter: brightness(1.1); }
.search { margin: 2px 10px 0; padding: 0 9px; color: var(--subtle); border: 1px solid #ffffff26; background: #ffffff0a; border-radius: 8px; }
.search:focus-within { border-color: var(--focus); }
.search input { flex: 1; min-width: 0; border: 0; padding: 0; height: 27px; background: transparent; color: white; color-scheme: dark; outline: none; }
.search input::placeholder { color: #abbcd9; }
.caption { margin: 7px 10px 3px; padding-left: 4px; gap: 5px; color: var(--subtle); border-radius: 6px; }
.caption strong { letter-spacing: .6px; }
.caption span { font-variant-numeric: tabular-nums; }
.caption button, .entry button { width: 24px; height: 24px; padding: 0; border-radius: 6px; }
.caption button { width: 26px; height: 26px; }
.caption button:first-of-type { margin-left: auto; }
.list { flex: 1; min-height: 0; overflow: auto; padding: 1px 6px 10px; scrollbar-width: thin; }
.entry {
  position: relative; isolation: isolate; display: flex; align-items: center; height: 26px;
  margin: 1px 0; padding: 0 3px 0 calc(3px + var(--indent));
}
.entry::before {
  content: ''; position: absolute; inset: -1px auto -1px 11px; width: var(--indent); pointer-events: none;
  background: repeating-linear-gradient(to right, #c5d6ff38 0 1px, transparent 1px 11px);
}
/* 让高亮与拖放轮廓避开最靠右的层级线。 */
.entry::after {
  content: ''; position: absolute; inset: 0 0 0 calc(var(--indent) + min(4px, var(--indent)));
  z-index: -1; border-radius: 6px; pointer-events: none;
}
.back:hover:enabled, .caption button:not(.create):hover:enabled, .entry:hover::after,
.entry button:not(.item):hover:enabled { background: #ffffff13; }
.entry.current::after { background: var(--accent); }
.entry.dragging { opacity: .45; }
.entry.inside::after, .caption.inside { background: #29437b; outline: 2px solid var(--warm); }
.entry.before::after { box-shadow: inset 0 2px var(--warm); border-radius: 0; }
.entry.after::after { box-shadow: inset 0 -2px var(--warm); border-radius: 0; }
.entry .fold { width: 16px; }
.fold[aria-expanded=true] svg { transform: rotate(90deg); }
.entry .item { flex: 1; min-width: 0; justify-content: flex-start; height: 100%; gap: 5px; }
.item:first-child { margin-left: 16px; }
.item svg, .fold, .quick { flex: none; color: var(--subtle); }
.item strong, .prefix { font-weight: 400; text-overflow: ellipsis; overflow: hidden; }
.prefix { max-width: 45%; color: var(--subtle); }
.quick.add { color: var(--warm); background: #ffab7014; }
.current, .current svg, .current strong, .current .prefix { color: white; font-weight: 600; }
.current .add { background: #ffffff25; }
.entry button:focus-visible { outline-offset: -2px; }
.quick[aria-expanded=true] { color: white; background: #ffffff20; }
.entry .quick.add:hover:enabled { background: var(--warm); color: var(--nav); }
.entry .quick.remove:hover:enabled { background: #a2322b; color: white; }
.quick:hover svg { color: inherit; }
.list p { text-align: center; color: var(--subtle); margin: 38px auto; }
.folder-menu {
  position: fixed; z-index: 90; padding: 5px; width: 164px; max-height: calc(100vh - 12px); overflow: auto;
  color: var(--ink); background: var(--paper); border-radius: 10px; box-shadow: 0 8px 26px #13244838;
}
.folder-menu button { width: 100%; height: 30px; justify-content: start; padding: 0 8px; outline-offset: -2px; }
.folder-menu button:not(.danger):enabled:is(:hover, :focus-visible) { background: var(--soft); color: var(--accent); }
.folder-menu .danger:enabled:focus-visible { background: #fff1ef; }
.folder-menu svg { width: 15px; height: 15px; }
.folder-menu span { margin-left: auto; color: var(--muted); }
.destination { display: flex; align-items: center; gap: 10px; margin-top: 10px; }
.destination select { flex: 1; min-width: 0; padding: 6px; color: var(--ink); background: var(--panel); border: 1px solid var(--line); border-radius: 6px; font: inherit; }
form p { color: var(--muted); }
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
