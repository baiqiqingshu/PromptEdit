<script setup>
import { computed, inject, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  Check, ChevronRight, Database, Ellipsis, FilePlus2, FileText, Folder, FolderInput,
  FolderOpen, FolderPlus, GitFork, LayoutTemplate, Pencil, Plus, Search,
  Tags, Trash2, X
} from 'lucide-vue-next'

defineEmits(['templates', 'storage'])
const { state, selected, select, run } = inject('workspace')
const nodes = computed(() => state.value.nodes)
const byId = computed(() => new Map(nodes.value.map(n => [n.id, n])))
const children = computed(() => {
  const groups = new Map()
  for (const node of nodes.value) {
    if (!groups.has(node.parentId)) groups.set(node.parentId, [])
    groups.get(node.parentId).push(node)
  }
  return groups
})
function ancestors(node) {
  const path = []
  for (let p = byId.value.get(node.parentId); p; p = byId.value.get(p.parentId)) path.push(p)
  return path.reverse()
}

const query = ref('')
const tag = ref('')
const tags = computed(() => [...new Set(nodes.value.flatMap(n => n.tags))].sort((a, b) => a.localeCompare(b, 'zh-CN')))
const filtering = computed(() => !!(query.value.trim() || tag.value))
const collapsed = ref(new Set())
const filteredCollapsed = ref(new Set())
const hiddenBranches = computed(() => filtering.value ? filteredCollapsed.value : collapsed.value)
watch([query, tag], () => filteredCollapsed.value.clear())
watch(tags, list => { if (!list.includes(tag.value)) tag.value = '' })
function reset() {
  query.value = tag.value = ''
}
function toggle(id) {
  const set = hiddenBranches.value
  if (set.has(id)) set.delete(id)
  else set.add(id)
}
const matches = computed(() => {
  if (!filtering.value) return null
  const found = new Set()
  const keyword = query.value.trim().toLowerCase()
  for (const n of nodes.value) {
    if (tag.value && !n.tags.includes(tag.value)) continue
    if (keyword && ![n.title, n.body, ...n.tags].some(s => s.toLowerCase().includes(keyword))) continue
    found.add(n.id)
    for (const p of ancestors(n)) found.add(p.id)
  }
  return found
})
const rows = computed(() => {
  const result = []
  function visit(parentId, depth) {
    for (const node of children.value.get(parentId) || []) {
      if (matches.value && !matches.value.has(node.id)) continue
      const branch = children.value.get(node.id)?.some(n => !matches.value || matches.value.has(n.id))
      const open = branch && !hiddenBranches.value.has(node.id)
      result.push({ node, depth, branch, open })
      if (open) visit(node.id, depth + 1)
    }
  }
  visit('', 0)
  return result
})
const tree = ref(null)
watch(() => [selected.value?.id, selected.value?.parentId], async ([id, parent], previous) => {
  if (!id || (previous && id === previous[0] && parent === previous[1])) return
  if (matches.value && !matches.value.has(id)) reset()
  for (const p of ancestors(selected.value)) hiddenBranches.value.delete(p.id)
  await nextTick()
  tree.value?.querySelector('.current')?.scrollIntoView({ block: 'nearest' })
}, { immediate: true })

const popup = ref('')
const targetId = ref('')
const target = computed(() => byId.value.get(targetId.value))
const position = ref({})
const dialog = ref(null)
const mode = ref('')
const title = ref('')
const destination = ref('')
const busy = ref(false)
const dragType = 'application/x-prompttree-node'
const dragging = ref('')
const hint = ref(null)
function startDrag(event, node) {
  popup.value = ''
  event.dataTransfer.effectAllowed = 'move'
  event.dataTransfer.setData(dragType, node.id)
  dragging.value = node.id
}
function endDrag() {
  dragging.value = ''
  hint.value = null
}
function leaveTarget(event) {
  if (!event.currentTarget.contains(event.relatedTarget)) hint.value = null
}
function dropPosition(event, node, source) {
  if (!node) return { zone: 'root', parentId: '', beforeId: '' }
  if (node.id === source.id || ancestors(node).some(p => p.id === source.id)) return
  const { top, height } = event.currentTarget.getBoundingClientRect()
  const y = (event.clientY - top) / height
  const zone = y < 1 / 3 ? 'before' : y > 2 / 3 ? 'after' : 'inside'
  const parentId = zone === 'inside' ? node.id : node.parentId
  if (source.kind === 'topic' && byId.value.get(parentId)?.kind === 'task') return
  let beforeId = ''
  if (zone === 'before') beforeId = node.id
  if (zone === 'after') {
    const siblings = children.value.get(parentId).filter(n => n.id !== source.id)
    beforeId = siblings[siblings.indexOf(node) + 1]?.id || ''
  }
  return { zone, parentId, beforeId }
}
async function handleDrag(event, node) {
  const source = byId.value.get(dragging.value)
  if (!source || !event.dataTransfer.types.includes(dragType)) return
  event.stopPropagation()
  const position = dropPosition(event, node, source)
  if (!position || busy.value) {
    hint.value = null
    event.dataTransfer.dropEffect = 'none'
    return
  }
  event.preventDefault()
  event.dataTransfer.dropEffect = 'move'
  if (event.type === 'dragover') {
    hint.value = { id: node?.id, zone: position.zone }
    return
  }
  endDrag()
  const { parentId, beforeId } = position
  busy.value = true
  try {
    await run({ op: 'move', id: source.id, parentId, beforeId })
    hiddenBranches.value.delete(parentId)
  } catch { /* App 已提示 */ }
  finally { busy.value = false }
}
const labels = { rename: '重命名', move: '移动到', remove: '确认删除' }
const destinations = computed(() => nodes.value
  .filter(n => n.id !== targetId.value && (target.value?.kind === 'task' || n.kind === 'topic'))
  .map(n => ({ node: n, path: ancestors(n) }))
  .filter(({ path }) => !path.some(p => p.id === targetId.value)))
function closePopup(event) {
  if (!event?.target?.closest?.('[data-side-popup]')) popup.value = ''
}
function escape(event) {
  if (event.key === 'Escape') popup.value = ''
}
onMounted(() => {
  document.addEventListener('pointerdown', closePopup)
  document.addEventListener('keydown', escape)
  window.addEventListener('resize', closePopup)
})
onUnmounted(() => {
  document.removeEventListener('pointerdown', closePopup)
  document.removeEventListener('keydown', escape)
  window.removeEventListener('resize', closePopup)
})
function menu(event, node) {
  const box = event.currentTarget.getBoundingClientRect()
  const context = event.type === 'contextmenu'
  const left = context ? event.clientX : box.right - 155
  const top = context ? event.clientY : box.bottom + 4
  position.value = {
    left: Math.max(8, Math.min(left, window.innerWidth - 184)) + 'px',
    top: Math.max(8, Math.min(top, window.innerHeight - 228)) + 'px'
  }
  targetId.value = node.id
  popup.value = 'node'
}
async function create(kind, parentId = '') {
  popup.value = ''
  if (busy.value) return
  busy.value = true
  try {
    const { id } = await run({ op: 'create', kind, parentId })
    reset()
    await select(id)
  } catch { /* App 已提示 */ }
  finally { busy.value = false }
}
async function manage(action) {
  popup.value = ''
  mode.value = action
  title.value = target.value.title
  destination.value = target.value.parentId
  await nextTick()
  dialog.value.showModal()
  dialog.value.querySelector('input')?.select()
}
async function submit() {
  if (busy.value || !target.value) return
  const { id, parentId } = target.value
  busy.value = true
  try {
    if (mode.value === 'remove') {
      const active = selected.value?.id === id
      await run({ op: 'delete', id })
      if (active) await select(parentId || nodes.value[0]?.id || '')
    } else if (mode.value === 'move') {
      await run({ op: 'move', id, parentId: destination.value, beforeId: '' })
      await select(id)
    } else {
      await run({ op: 'update', id, title: title.value.trim() })
    }
    dialog.value.close()
  } catch { /* App 已提示 */ }
  finally { busy.value = false }
}
</script>

<template>
  <aside class="sidebar">
    <header><span class="logo"><GitFork :size="22" :stroke-width="2.3" /></span>PromptTree</header>
    <div class="tools">
      <label class="search">
        <Search :size="16" />
        <input v-model="query" type="search" aria-label="搜索" placeholder="搜索标题、正文、标签" />
      </label>
      <button class="filter" title="标签筛选" data-side-popup :class="{ chosen: tag || popup === 'tags' }"
        @click="popup = popup === 'tags' ? '' : 'tags'"><Tags :size="17" /></button>
      <div v-if="popup === 'tags'" data-side-popup class="popover tag-list">
        <button v-for="item in ['', ...tags]" :key="item" @click="tag = item; popup = ''">
          <span class="truncate">{{ item ? '#' + item : '全部标签' }}</span><Check v-if="tag === item" :size="15" />
        </button>
        <p v-if="!tags.length">还没有标签</p>
      </div>
    </div>
    <button v-if="tag" class="chip" title="清除标签筛选" @click="tag = ''"><span class="truncate"># {{ tag }}</span><X :size="13" /></button>
    <div class="section" :class="{ inside: hint?.zone === 'root' }"
      @dragover="handleDrag($event)" @drop="handleDrag($event)" @dragleave="leaveTarget">
      <strong>{{ dragging ? '拖到此处移至根级' : '工作空间' }}</strong>
      <button title="新建专题" @click="create('topic')"><FolderPlus :size="17" /></button>
      <button class="add" title="新建任务" @click="create('task')"><Plus :size="17" /></button>
    </div>
    <nav ref="tree" aria-label="专题和任务" @scroll="popup = ''">
      <div v-for="{ node, depth, branch, open } in rows" :key="node.id"
        class="row" :draggable="!busy"
        :class="[{ current: node.id === selected?.id, dragging: dragging === node.id }, hint?.id === node.id && hint.zone]"
        @dragstart="startDrag($event, node)" @dragend="endDrag" @dragleave="leaveTarget"
        @dragover="handleDrag($event, node)" @drop="handleDrag($event, node)"
        :style="{ paddingLeft: `${5 + Math.min(depth, 7) * 14}px` }"
        @contextmenu.prevent="menu($event, node)">
        <button v-if="branch" class="arrow" :aria-expanded="open" :title="open ? '收起' : '展开'" @click="toggle(node.id)">
          <ChevronRight :size="14" :class="{ open }" />
        </button>
        <span v-else class="arrow"></span>
        <button class="node" :title="node.title" @click="select(node.id)">
          <component :is="node.kind === 'topic' ? (open ? FolderOpen : Folder) : FileText" :size="16" />
          <span class="truncate">{{ node.title || '未命名' }}</span>
        </button>
        <div class="actions">
          <button title="新建子任务" @click="create('task', node.id)"><Plus :size="15" /></button>
          <button title="更多操作" @click="menu($event, node)"><Ellipsis :size="16" /></button>
        </div>
      </div>
      <div v-if="!rows.length" class="empty">
        <template v-if="filtering">未找到匹配项<button @click="reset">清除筛选</button></template>
        <template v-else>工作空间为空<button @click="create('topic')"><FolderPlus :size="15" />新建专题</button></template>
      </div>
    </nav>
    <footer>
      <button @click="$emit('templates')"><LayoutTemplate :size="17" />模板管理</button>
      <button @click="$emit('storage')"><Database :size="17" />数据存储</button>
    </footer>
    <Teleport to="body">
      <div v-if="popup === 'node' && target" class="popover node-menu" data-side-popup :style="position">
        <button @click="create('task', target.id)"><FilePlus2 />新建子任务</button>
        <button v-if="target.kind === 'topic'" @click="create('topic', target.id)"><FolderPlus />新建子专题</button>
        <hr />
        <button @click="manage('rename')"><Pencil />重命名</button>
        <button @click="manage('move')"><FolderInput />移动到…</button>
        <button class="danger" :disabled="children.has(target.id)" :title="children.has(target.id) ? '请先移动或删除子项' : ''" @click="manage('remove')"><Trash2 />删除</button>
      </div>
    </Teleport>
    <dialog ref="dialog" aria-labelledby="manage-title" @cancel="busy && $event.preventDefault()">
      <form @submit.prevent="submit">
        <h3 id="manage-title">{{ labels[mode] }}</h3>
        <input v-if="mode === 'rename'" v-model="title" aria-label="名称" required autofocus />
        <select v-else-if="mode === 'move'" v-model="destination" aria-label="目标位置">
          <option value="">工作空间（根目录）</option>
          <option v-for="{ node, path } in destinations" :key="node.id" :value="node.id">
            {{ [...path, node].map(n => n.title).join(' / ') }}
          </option>
        </select>
        <p v-else>确定删除「{{ target?.title }}」{{ target?.kind === 'task' ? '及其全部历史版本' : '' }}吗？此操作无法撤销。</p>
        <div class="buttons">
          <button type="button" :disabled="busy" @click="dialog.close()">取消</button>
          <button class="confirm" :class="{ remove: mode === 'remove' }"
            :disabled="busy || (mode === 'rename' && !title.trim()) || (mode === 'move' && destination === target?.parentId)">
            {{ mode === 'remove' ? '删除' : '确定' }}
          </button>
        </div>
      </form>
    </dialog>
  </aside>
</template>

<style scoped>
.sidebar {
  width: 268px; flex: 0 0 268px; box-sizing: border-box; display: flex; flex-direction: column;
  background: var(--panel); border-right: 1px solid var(--line); color: var(--ink); font-size: 13px;
}
header, .tools, .search, .section, .row, button, .actions, .buttons { display: flex; align-items: center; }
header { gap: 10px; padding: 23px 20px 22px; font: 700 20px 'Segoe UI', sans-serif; letter-spacing: -.65px; }
.logo { display: grid; place-items: center; width: 32px; height: 32px; color: white; border-radius: 9px; background: var(--accent); }
button { border: none; background: transparent; color: inherit; font: inherit; cursor: pointer; justify-content: center; gap: 8px; padding: 0; border-radius: 6px; }
button:disabled { opacity: .45; cursor: not-allowed; }
button:not(:disabled):hover, .row:hover { background: #164c3910; }
svg { flex-shrink: 0; }
.tools { margin: 0 15px; position: relative; gap: 7px; color: var(--muted); }
.search, .filter { box-sizing: border-box; background: white; border: 1px solid var(--line); border-radius: 8px; height: 34px; }
.search { flex: 1; min-width: 0; gap: 7px; padding: 0 9px; }
.search:focus-within { border-color: var(--accent); }
.search input { background: none; border: 0; outline: none; font: inherit; font-size: 12px; color: var(--ink); width: 100%; min-width: 0; padding: 0; }
.filter { width: 34px; }
.chosen, .chip, .row.current { color: var(--accent); background: var(--soft); }
.chip { align-self: flex-start; margin: 9px 16px 0; max-width: 230px; padding: 4px 8px; font-size: 12px; }
.section { margin: 19px 15px 7px 20px; gap: 5px; color: var(--muted); }
strong { flex: 1; font-size: 12px; letter-spacing: .6px; }
.section button { width: 25px; height: 25px; }
.add, .confirm { color: white; background: var(--accent); }
.add:not(:disabled):hover, .confirm:not(:disabled):hover { background: var(--accent); filter: brightness(1.1); }
nav { flex: 1; min-height: 0; overflow-y: auto; padding: 0 10px; scrollbar-width: thin; }
.row { height: 35px; border-radius: 7px; margin: 2px 0; padding-right: 6px; }
.row.dragging { opacity: .45; }
.row.before { box-shadow: 0 -2px var(--accent); }
.row.after { box-shadow: 0 2px var(--accent); }
.row.inside, .section.inside { background: var(--soft); outline: 2px solid var(--accent); border-radius: 7px; }
.current { font-weight: 600; }
.arrow { width: 19px; height: 24px; flex-shrink: 0; color: var(--muted); }
.open { transform: rotate(90deg); }
.node { justify-content: start; flex: 1; min-width: 0; height: 100%; }
.node:not(:disabled):hover { background: transparent; }
.node svg, footer svg { color: var(--muted); }
.current svg { color: var(--accent); }
.truncate { white-space: nowrap; text-overflow: ellipsis; overflow: hidden; }
.actions { width: 0; overflow: hidden; }
.row:hover .actions, .row:focus-within .actions { width: auto; }
.actions button { width: 22px; height: 24px; color: var(--muted); }
.empty { text-align: center; color: var(--muted); margin: 38px auto; }
.empty button { margin: 8px auto; padding: 6px; color: var(--accent); }
footer { border-top: 1px solid var(--line); padding: 11px 13px; }
footer button { width: 100%; justify-content: start; padding: 10px; gap: 10px; }
.popover, dialog { font-size: 13px; color: var(--ink); border: 1px solid var(--line); border-radius: 11px; background: white; box-shadow: 0 10px 35px #1239291c; }
.popover { padding: 5px; z-index: 90; }
.tag-list { position: absolute; top: 40px; left: 0; right: 0; max-height: 48vh; overflow: auto; }
.tag-list p { margin: 8px 10px; color: var(--muted); }
.node-menu { position: fixed; width: 160px; }
.popover button { width: 100%; height: 34px; justify-content: start; padding: 0 10px; }
.popover svg { width: 15px; height: 15px; }
hr { border: none; border-top: 1px solid var(--line); margin: 4px; }
.danger { color: #b63636; }
dialog { margin: auto; padding: 22px; width: 360px; }
dialog::backdrop { background: #10291e40; }
h3 { font-size: 16px; margin: 0 0 16px; }
dialog input, select { width: 100%; box-sizing: border-box; font: inherit; color: inherit; border: 1px solid var(--line); padding: 9px; border-radius: 6px; outline-color: var(--accent); }
dialog p { line-height: 1.7; overflow-wrap: anywhere; }
.buttons { justify-content: end; margin-top: 22px; gap: 8px; }
.buttons button { padding: 8px 17px; }
.confirm.remove, .confirm.remove:not(:disabled):hover { background: #bc3939; }
</style>
