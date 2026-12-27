<script setup>
/*!
 * DawnUI — Sidebar Toggle (Vue adaptation)
 * Required Notice: Copyright 2026 清晨方白晓 (Fang Baixiao in the morning)
 * PolyForm Noncommercial License 1.0.0 — see repository root /DAWNUI-LICENSE.md
 * https://polyformproject.org/licenses/noncommercial/1.0.0
 * Commercial use requires prior permission from the author.
 */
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
const sidebar = ref(null)
const searchInput = ref(null)
const preference = 'prompttree.sidebar.mini'
const mini = ref(false)
try { mini.value = localStorage.getItem(preference) === 'true' } catch { /* 存储不可用时默认展开 */ }
const toggleLabel = computed(() => mini.value ? '展开侧栏' : '收起侧栏')

function toggleSidebar() {
  popup.value = ''
  mini.value = !mini.value
  try { localStorage.setItem(preference, String(mini.value)) } catch { /* 本次会话仍可切换 */ }
}
async function openFilter(tagsOnly) {
  toggleSidebar()
  await nextTick()
  if (tagsOnly) popup.value = 'tags'
  else searchInput.value?.focus({ preventScroll: true })
}
function onKeydown(event) {
  if (event.key === 'Escape') popup.value = ''
  if (event.defaultPrevented || event.isComposing || !event.ctrlKey || event.altKey || event.shiftKey || event.metaKey) return
  if (event.key !== '\\' || !sidebar.value?.getClientRects().length || document.querySelector('dialog[open]')) return
  event.preventDefault()
  if (!event.repeat) toggleSidebar()
}
onMounted(() => {
  document.addEventListener('pointerdown', closePopup)
  document.addEventListener('keydown', onKeydown)
  window.addEventListener('resize', closePopup)
})
onUnmounted(() => {
  document.removeEventListener('pointerdown', closePopup)
  document.removeEventListener('keydown', onKeydown)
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
  <aside ref="sidebar" class="sidebar" :class="{ mini }" aria-label="PromptTree">
    <header>
      <div class="brand fade"><GitFork :size="24" :stroke-width="2.3" />PromptTree</div>
      <button class="toggle" :title="toggleLabel + ' (Ctrl+\\)'" :aria-label="toggleLabel"
        :aria-expanded="!mini" @click="toggleSidebar"><b aria-hidden="true"><i /></b></button>
    </header>
    <div v-if="mini" class="rail">
      <button title="搜索" aria-label="搜索" :class="{ chosen: query.trim() }" @click="openFilter(false)"><Search :size="17" /></button>
      <button title="标签筛选" aria-label="标签筛选" :class="{ chosen: tag }" @click="openFilter(true)"><Tags :size="17" /></button>
      <button title="新建专题" aria-label="新建专题" @click="create('topic')"><FolderPlus :size="18" /></button>
      <button class="add" title="新建任务" aria-label="新建任务" @click="create('task')"><Plus :size="20" /></button>
    </div>
    <!-- 保持树挂载且视口尺寸不变，收起时保留筛选与滚动位置。 -->
    <div class="browser fade" :inert="mini">
    <div class="tools">
      <label class="search">
        <Search :size="16" />
        <input ref="searchInput" v-model="query" type="search" aria-label="搜索" placeholder="搜索标题、正文、标签" />
      </label>
      <button class="filter" title="标签筛选" aria-label="标签筛选" data-side-popup :class="{ chosen: tag || popup === 'tags' }"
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
      <button class="add" title="新建任务" @click="create('task')"><Plus :size="20" /></button>
    </div>
    <nav ref="tree" aria-label="专题和任务" @scroll="popup = ''">
      <div v-for="{ node, depth, branch, open } in rows" :key="node.id"
        class="row" :draggable="!busy"
        :class="[{ current: node.id === selected?.id, dragging: dragging === node.id }, hint?.id === node.id && hint.zone]"
        @dragstart="startDrag($event, node)" @dragend="endDrag" @dragleave="leaveTarget"
        @dragover="handleDrag($event, node)" @drop="handleDrag($event, node)"
        :style="{ '--indent': `${Math.min(depth, 7) * 14}px` }"
        @contextmenu.prevent="menu($event, node)">
        <button v-if="branch" class="arrow" :aria-expanded="open" :title="open ? '收起' : '展开'" @click="toggle(node.id)">
          <ChevronRight :size="14" :class="{ open }" />
        </button>
        <span v-else class="arrow"></span>
        <button class="node" :title="node.title" :aria-current="node.id === selected?.id" @click="select(node.id)">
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
    </div>
    <footer>
      <button title="模板管理" aria-label="模板管理" @click="$emit('templates')"><LayoutTemplate :size="18" /><span class="fade">模板管理</span></button>
      <button title="数据存储" aria-label="数据存储" @click="$emit('storage')"><Database :size="18" /><span class="fade">数据存储</span></button>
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
  --fold: cubic-bezier(.3, 1.2, .5, 1);
  --subtle: #afbfda;
  --hover: #ffffff13;
  position: relative; width: 264px; flex: none; display: flex; flex-direction: column;
  overflow: clip; background: var(--nav); color: #e2eafb; font-size: 13px;
  transition: width .5s var(--fold);
}
.sidebar.mini { width: 64px; }
.fade { transition: opacity .2s; }
.mini .fade { opacity: 0; pointer-events: none; }
header, .tools, .search, .section, .row, button, .actions, .buttons { display: flex; align-items: center; }
header { flex: 0 0 68px; padding: 0 15px; justify-content: end; }
.brand { position: absolute; left: 19px; display: flex; align-items: center; gap: 10px; color: white; font: 700 20px 'Segoe UI', sans-serif; letter-spacing: -.5px; }
.brand svg { color: var(--warm); }
.toggle { position: relative; width: 34px; height: 34px; flex: none; color: var(--subtle); }
.toggle b { position: relative; width: 19px; height: 15px; border-radius: 4px; box-shadow: inset 0 0 0 1.6px currentColor; overflow: hidden; }
.toggle i { position: absolute; inset: 0 auto 0 0; width: 8px; background: currentColor; transition: width .45s var(--fold); }
.mini .toggle i { width: 3px; }
.rail { position: absolute; top: 76px; left: 14px; display: grid; gap: 9px; z-index: 1; }
.rail button { width: 36px; height: 36px; }
.browser { display: flex; flex-direction: column; width: 264px; flex: 1; min-height: 0; }
button { border: none; background: transparent; color: inherit; font: inherit; cursor: pointer; justify-content: center; gap: 8px; padding: 0; border-radius: 6px; }
button:disabled { opacity: .45; cursor: not-allowed; }
button:enabled:hover, .row:hover { background: var(--hover, var(--soft)); }
svg { flex-shrink: 0; }
.tools { margin: 8px 15px 0; position: relative; gap: 7px; color: var(--subtle); }
.search, .filter { background: #ffffff0a; border: 1px solid #ffffff26; border-radius: 8px; height: 36px; }
.search { flex: 1; min-width: 0; gap: 7px; padding: 0 9px; }
.search:focus-within { border-color: #90afff; }
.search input { background: none; border: 0; outline: none; font-size: 12px; color: white; color-scheme: dark; width: 100%; min-width: 0; padding: 0; }
.search input::placeholder { color: var(--subtle); }
.filter { width: 36px; }
.chosen, .chip { color: var(--warm); background: #ffab701a; }
.chip { align-self: flex-start; margin: 9px 16px 0; max-width: 230px; padding: 4px 8px; font-size: 12px; }
.section { margin: 19px 15px 7px 20px; gap: 5px; color: var(--subtle); }
strong { flex: 1; font-size: 12px; letter-spacing: .6px; }
.section button { width: 32px; height: 32px; }
.add, .confirm, .row.current { color: white; background: var(--accent); }
.add:enabled:hover, .confirm:enabled:hover { background: #406bef; }
nav { flex: 1; min-height: 0; overflow-y: auto; padding: 0 10px; scrollbar-width: thin; }
.row { position: relative; height: 36px; border-radius: 8px; margin: 2px 0; padding: 0 5px 0 calc(5px + var(--indent)); }
.row::before {
  content: ''; position: absolute; left: 14px; top: -1px; bottom: -1px; width: var(--indent);
  background: repeating-linear-gradient(to right, #c5d6ff38 0 1px, transparent 1px 14px);
  pointer-events: none;
}
.row.dragging { opacity: .45; }
.row.before { box-shadow: 0 -2px var(--warm); }
.row.after { box-shadow: 0 2px var(--warm); }
.row.inside, .section.inside { background: #29437b; outline: 2px solid var(--warm); border-radius: 8px; }
.current { font-weight: 600; }
.arrow { width: 19px; height: 24px; flex-shrink: 0; color: var(--subtle); }
.open { transform: rotate(90deg); }
.node { justify-content: start; flex: 1; min-width: 0; height: 100%; }
.node:not(:disabled):hover { background: transparent; }
.node svg, footer svg { color: var(--subtle); }
.current svg { color: white; }
.truncate { white-space: nowrap; text-overflow: ellipsis; overflow: hidden; }
.actions { flex: none; }
.actions button { width: 24px; height: 24px; }
.actions button:first-child { color: var(--warm); background: #ffab7014; }
.current .actions button:first-child { background: #ffffff25; }
.actions button:first-child:hover { background: var(--warm); color: var(--nav); }
.actions button:first-child:hover svg { color: inherit; }
.row:not(:hover):not(:focus-within):not(.current) .actions button:last-child { opacity: .65; }
.empty { text-align: center; color: var(--subtle); margin: 38px auto; }
.empty button { margin: 8px auto; padding: 6px; color: var(--warm); }
footer { border-top: 1px solid #ffffff1c; padding: 12px 14px; }
footer button { width: 100%; height: 36px; justify-content: start; padding: 0 9px; gap: 10px; white-space: nowrap; overflow: hidden; }
.popover, dialog {
  --hover: var(--soft); --focus: var(--accent); --scroll-thumb: #becbe0;
  font-size: 14px; color: var(--ink); border: 1px solid var(--line); border-radius: 12px;
  background: var(--paper); box-shadow: 0 12px 38px #13244826;
}
.popover { padding: 5px; z-index: 90; }
.tag-list { position: absolute; top: 40px; left: 0; right: 0; max-height: 48vh; overflow: auto; }
.tag-list p { margin: 8px 10px; color: var(--muted); }
.node-menu { position: fixed; width: 160px; }
.popover button { width: 100%; height: 34px; justify-content: start; padding: 0 10px; }
.popover svg { width: 15px; height: 15px; }
hr { border: none; border-top: 1px solid var(--line); margin: 4px; }
.danger { color: #b63636; }
dialog { margin: auto; padding: 24px; width: 400px; }
dialog::backdrop { background: #101d3766; }
h3 { font-size: 18px; margin: 0 0 16px; }
dialog input, select { width: 100%; border: 1px solid var(--line); padding: 9px 12px; border-radius: 8px; background: var(--paper); }
dialog p { line-height: 1.7; overflow-wrap: anywhere; }
.buttons { justify-content: end; margin-top: 22px; gap: 8px; }
.buttons button { height: 36px; padding: 0 18px; border-radius: 8px; }
.buttons button[type="button"] { border: 1px solid var(--line); }
.confirm.remove, .confirm.remove:not(:disabled):hover { background: #bc3939; }
</style>
