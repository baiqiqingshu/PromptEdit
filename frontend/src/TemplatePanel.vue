<script setup>
import { computed, inject, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { ArrowDown, ArrowUp, Check, ChevronDown, Copy, Folder, GripVertical, Layers, Settings2 } from 'lucide-vue-next'
import { cleanClipboard } from './orderedPrompt.js'
import { startTemplateDrag } from './templateInsertion.js'
import { appendFolderTemplates, useTemplateTree } from './templateTree.js'
import { effectiveParams, replaceParams, templateSource } from './topicTemplates.js'

const props = defineProps({ writeClipboard: Function })
const emit = defineEmits(['manage', 'templateDrag'])
const { state, selected, patch, run, notify } = inject('workspace')
const expanded = ref(null)
const list = ref(null)
const { rows, visible, collapsed, toggleFolder, path } = useTemplateTree(computed(() => state.value.templates))
const templates = computed(() => rows.value.filter(item => item.kind !== 'folder'))
const topic = computed(() => selected.value?.kind === 'topic')
const source = computed(() => templateSource(state.value.nodes, selected.value))
const local = computed(() => source.value === selected.value)
const ids = computed(() => (topic.value ? selected.value : source.value)?.templateIds ?? [])
const params = computed(() => effectiveParams(state.value.nodes, selected.value))
const renderBody = item => replaceParams(item.body ?? '', params.value)
const groups = computed(() => {
  const byId = new Map(templates.value.map(item => [item.id, item]))
  const active = ids.value.map(id => byId.get(id)).filter(Boolean)
  const available = templates.value.filter(item => !ids.value.includes(item.id))
  const shown = new Set(available.flatMap(item => [item.id, ...item.ancestors.map(a => a.id)]))
  return [
    { title: '已选模板', active: true, count: active.length, items: active },
    { title: '可用模板', active: false, count: available.length, items: visible.value.filter(item => shown.has(item.id)) },
  ]
})

const copiedId = ref(null)
let copyTimer
let copyRequest = 0
function resetCopy() {
  copyRequest++
  clearTimeout(copyTimer)
  copiedId.value = null
}
onBeforeUnmount(resetCopy)
watch(() => selected.value?.id, resetCopy)

async function copyTemplate(item) {
  resetCopy()
  const request = copyRequest
  const text = cleanClipboard(renderBody(item))
  if (!text) return notify('模板内容为空，未复制')
  try {
    await props.writeClipboard(text)
  } catch {
    if (request === copyRequest) notify('复制失败，请展开模板手动复制')
    return
  }
  if (request !== copyRequest) return
  copiedId.value = item.id
  copyTimer = setTimeout(resetCopy, 1600)
}

const dragging = ref(null)
const hint = ref(null)
const sortType = 'application/x-prompttree-template-sort'
let suppressClick = false
function startDrag(event, item, active, sortOnly = false) {
  if (event.target !== event.currentTarget) return
  suppressClick = true
  const folder = item.kind === 'folder'
  const text = !sortOnly && !topic.value && !folder && renderBody(item)
  dragging.value = {
    id: item.id, active, folder, parentId: item.parentId || '',
    nodeId: selected.value.id, revision: state.value.revision, insertable: !!text,
  }
  const data = event.dataTransfer
  if (text) emit('templateDrag', startTemplateDrag(data, text))
  data.setData(sortType, item.id)
  data.effectAllowed = text || folder ? 'copyMove' : 'move'
}

function endDrag() {
  if (dragging.value === null) return
  hint.value = null
  if (dragging.value.insertable) emit('templateDrag', null)
  dragging.value = null
}
onBeforeUnmount(endDrag)
watch(() => selected.value?.id, endDrag)

function leaveTarget(event) {
  if (!event.currentTarget.contains(event.relatedTarget)) hint.value = null
}

function handleFolderDrop(event) {
  const source = dragging.value
  if (!source?.folder || source.active || source.nodeId !== selected.value?.id ||
      !event.dataTransfer.types.includes(sortType)) return
  event.stopPropagation()
  event.preventDefault()
  event.dataTransfer.dropEffect = 'copy'
  if (event.type === 'dragover') {
    hint.value = { zone: 'append' }
    return
  }
  endDrag()
  const next = appendFolderTemplates(templates.value, ids.value, source.id)
  if (next !== ids.value) choose(next)
}

async function handleDrag(event, item, active) {
  const source = dragging.value
  if (!source || !event.dataTransfer.types.includes(sortType)) return
  event.stopPropagation()
  const { id, parentId, folder, revision } = source
  if (source.nodeId !== selected.value?.id || source.active !== active || id === item.id ||
      (!active && (parentId !== (item.parentId || '') || folder !== (item.kind === 'folder')))) {
    hint.value = null
    event.dataTransfer.dropEffect = 'none'
    return
  }
  event.preventDefault()
  event.dataTransfer.dropEffect = 'move'
  const { top, height } = event.currentTarget.getBoundingClientRect()
  const after = event.clientY >= top + height / 2
  if (event.type === 'dragover') {
    hint.value = { id: item.id, zone: after ? 'after' : 'before' }
    return
  }
  endDrag()
  if (active) {
    const next = ids.value.filter(key => key !== id)
    const index = next.indexOf(item.id)
    if (index < 0 || next.length === ids.value.length) return
    next.splice(index + Number(after), 0, id)
    if (next.some((key, i) => key !== ids.value[i])) choose(next)
    return
  }
  try {
    await run({ op: 'moveTemplate', id, parentId, [after ? 'afterId' : 'beforeId']: item.id }, revision)
  } catch { /* run 已提示错误 */ }
}

function guardClick(event) {
  // A fresh pointerdown starts a new click; keyboard activation has detail 0.
  if (suppressClick && event.detail) {
    event.preventDefault()
    event.stopPropagation()
  }
}

function choose(templateIds) {
  patch(topic.value ? { templateIds } : { templateIds, templateOverride: true })
}

async function toggle(id, event) {
  const focused = document.activeElement === event.target
  const current = ids.value
  choose(current.includes(id) ? current.filter(key => key !== id) : [...current, id])
  // 跨分组后复选框会重新挂载，键盘操作时跟随原模板。
  await nextTick()
  if (focused && document.activeElement === document.body) {
    list.value?.querySelector(`input[value="${CSS.escape(String(id))}"]`)?.focus()
  }
}

async function move(id, offset, event) {
  const button = event.currentTarget
  const focused = document.activeElement === button
  const next = [...ids.value]
  const index = next.indexOf(id)
  const target = index + offset
  if (index < 0 || target < 0 || target >= next.length) return
  next.splice(target, 0, ...next.splice(index, 1))
  choose(next)
  await nextTick()
  if (focused && button.isConnected && document.activeElement === document.body) {
    const targetButton = button.disabled ? button.parentElement.querySelector('button:enabled') : button
    targetButton?.focus()
  }
}
</script>

<template>
  <aside :class="topic ? 'topic-panel' : 'template-panel'" aria-label="模板选择">
    <header>
      <Layers :size="18" />
      <h2>{{ topic ? '专题模板' : '提示词模板' }}</h2>
      <span class="count" aria-label="模板总数">{{ templates.length }}</span>
      <button v-if="!topic" class="manage" @click="$emit('manage')"><Settings2 :size="16" />管理</button>
    </header>
    <div ref="list" class="scroll">
      <section class="source">
        <p v-if="local && topic">本专题模板 · 清空后继承上级</p>
        <p v-else-if="local">{{ ids.length ? '手动覆盖' : '手动清空' }} · 不继承上级模板</p>
        <p v-else-if="source">
          继承自{{ source.kind === 'task' ? '任务' : '专题' }}：{{ source.title }}
          <span v-if="!source.templateIds?.length">（已手动清空）</span>
        </p>
        <p v-else>暂无可继承的上级模板</p>
        <p v-if="topic" class="note">下方仅编辑本专题选择，子任务默认使用最近一组模板。</p>
        <div v-else class="controls">
          <button v-if="local" @click="patch({ templateIds: [], templateOverride: false })">恢复继承</button>
          <button v-else @click="choose(ids)">手动覆盖</button>
          <button :disabled="local && !ids.length" @click="choose([])">清空模板</button>
        </div>
      </section>
      <section v-for="group in groups" :key="group.title"
        :class="{ 'folder-target': group.active && hint?.zone === 'append' }"
        @dragover.capture="group.active && handleFolderDrop($event)"
        @drop.capture="group.active && handleFolderDrop($event)"
        @dragleave="group.active && leaveTarget($event)">
        <h3>{{ group.title }} <span>{{ group.count }}</span></h3>
        <p v-if="group.active" class="hint">拖入目录批量追加，拖动模板调整顺序</p>
        <p v-else-if="group.items.length" class="hint">同级模板或目录可分别排序</p>
        <p v-if="!group.items.length" class="empty">
          {{ group.active ? '暂未选择模板' : templates.length ? '所有模板均已选用' : '暂无可用模板' }}
          <button v-if="!topic && !group.active && !templates.length" @click="$emit('manage')">创建模板</button>
        </p>
        <div v-for="(item, i) in group.items" :key="item.id"
          :class="[{ dragging: dragging?.id === item.id }, hint?.id === item.id && hint.zone]"
          @pointerdown.capture="suppressClick = false" @click.capture="guardClick"
          @dragover="handleDrag($event, item, group.active)" @drop="handleDrag($event, item, group.active)"
          @dragleave="hint?.zone !== 'append' && leaveTarget($event)" @dragend="endDrag"
          :style="{ marginLeft: group.active ? 0 : Math.min(item.ancestors.length, 6) * 10 + 'px' }">
        <button v-if="item.kind === 'folder'" class="folder" :title="path(item)"
          draggable="true" @dragstart="startDrag($event, item, group.active)"
          :aria-expanded="!collapsed.has(item.id)" @click="$event.detail < 2 && toggleFolder(item.id)">
          <ChevronDown :size="14" /><Folder :size="15" /><span class="name">{{ item.title }}</span>
        </button>
        <article v-else :class="{ active: group.active }">
          <div class="row" draggable="true" @dragstart="startDrag($event, item, group.active)">
            <span v-if="!topic" class="sort-handle" draggable="true" title="拖动排序"
              @dragstart.stop="startDrag($event, item, group.active, true)">
              <GripVertical :size="16" />
            </span>
            <label>
              <span v-if="group.active" class="order" aria-hidden="true">{{ String(i + 1).padStart(2, '0') }}</span>
              <span class="name" :title="topic ? path(item) : `${path(item)} · 拖到正文插入`">{{ item.title }}</span>
              <span class="selection">
                <input type="checkbox" :value="item.id" :aria-label="item.title" :checked="group.active" @change="toggle(item.id, $event)" />
                <span class="box"><Check v-if="group.active" :size="12" :stroke-width="3" /></span>
              </span>
            </label>
            <div v-if="group.active" class="sort">
              <button title="上移" :aria-label="`上移 ${item.title}`" :disabled="!i" @click="move(item.id, -1, $event)">
                <ArrowUp :size="16" />
              </button>
              <button title="下移" :aria-label="`下移 ${item.title}`" :disabled="i === group.items.length - 1" @click="move(item.id, 1, $event)">
                <ArrowDown :size="16" />
              </button>
            </div>
            <button v-if="!topic" type="button" class="copy" :class="{ done: copiedId === item.id }"
              :aria-label="`${copiedId === item.id ? '已复制模板' : '复制模板'} ${item.title}`"
              :title="copiedId === item.id ? '已复制' : '复制模板内容'"
              @mousedown.prevent @click.stop="copyTemplate(item)">
              <Copy :size="16" aria-hidden="true" />
              <Check :size="16" :stroke-width="2.8" aria-hidden="true" />
            </button>
            <button :aria-expanded="expanded === item.id" :aria-label="`查看 ${item.title}`"
              :title="expanded === item.id ? '收起内容' : '查看内容'"
              @click="expanded = expanded === item.id ? null : item.id">
              <ChevronDown :size="16" />
            </button>
          </div>
          <div v-if="expanded === item.id" class="body">{{ renderBody(item) || '暂无内容' }}</div>
        </article>
        </div>
      </section>
    </div>
  </aside>
</template>

<style scoped>
.topic-panel { min-width: 0; display: flex; flex-direction: column; max-height: 330px; }
.topic-panel header { flex-basis: 40px; }
.source { overflow-wrap: anywhere; color: var(--accent); }
.note, .controls { margin-top: 5px; color: var(--muted); font-size: 12px; }
.controls { display: flex; gap: 6px; flex-wrap: wrap; }
.controls button { padding-inline: 8px; color: var(--accent); border: 1px solid var(--line); background: var(--paper); }
.template-panel {
  flex: 1 0 auto; width: 282px; max-width: 100%; min-height: 0;
  display: flex; flex-direction: column; background: var(--panel); border-left: 1px solid var(--line);
  color: var(--ink); font-size: 13px;
}
header, h3, button, .row, label, .selection, .box, .sort { display: flex; align-items: center; }
header { flex: 0 0 50px; padding: 0 12px; gap: 8px; color: var(--accent); border-bottom: 1px solid var(--line); }
h2, h3, p { margin: 0; }
h2 { color: var(--ink); font-size: 15px; font-weight: 600; }
.count { font-size: 12px; font-weight: 600; background: var(--soft); border-radius: 8px; padding: 1px 7px; }
button { justify-content: center; border-radius: 6px; color: var(--muted); height: 26px; min-width: 23px; padding: 0; }
.manage, .empty button { color: var(--accent); gap: 6px; padding: 0 10px; margin-left: auto; }
.manage { background: var(--paper); border: 1px solid var(--line); box-shadow: var(--shadow); }
button:hover:not(:disabled) { color: var(--accent); background: var(--soft); }
button:disabled { opacity: .32; cursor: default; }
.row button[aria-expanded=true] svg { transform: rotate(180deg); }
.folder { width: 100%; justify-content: flex-start; gap: 6px; padding-inline: 5px; font-weight: 600; height: 30px; }
.folder svg { flex: none; }
.folder[aria-expanded=false] svg:first-child { transform: rotate(-90deg); }
/*! Adapted from DawnUI · 02 Instant · Copy Done (copy-done).
 * Required Notice: Copyright 2026 清晨方白晓 (Fang Baixiao in the morning)
 * PolyForm Noncommercial License 1.0.0 — see /DAWNUI-LICENSE.md.
 * Commercial use requires prior permission from the author.
 */
.copy { display: grid; overflow: hidden; color: var(--accent); flex: none; }
.copy svg { grid-area: 1 / 1; }
.copy svg:last-child { transform: translateY(100%); opacity: 0; }
.copy.done svg:first-child { transform: translateY(-100%); opacity: 0; }
.copy.done svg:last-child { transform: none; opacity: 1; }
@media (prefers-reduced-motion: no-preference) {
  .copy svg { transition: transform .4s cubic-bezier(.34, 1.56, .64, 1), opacity .25s; }
}
@media (hover: hover) {
  .row:not(:hover):not(:focus-within) .copy:not(.done) { opacity: 0; pointer-events: none; }
}
.folder, .row, .row label { cursor: grab; user-select: none; }
.sort-handle { display: none; flex: none; align-items: center; width: 20px; height: 28px; color: var(--muted); }
.floating .sort-handle { display: flex; }
.sort-handle:hover { color: var(--accent); }
.sort-handle svg { pointer-events: none; }
.dragging { opacity: .5; }
.folder-target { outline: 2px dashed var(--accent); border-radius: 8px; background: var(--soft); }
.before { box-shadow: 0 -2px var(--accent); }
.after { box-shadow: 0 2px var(--accent); }
.scroll { flex: 1; overflow: auto; padding: 0 9px 12px; }
section { padding: 10px 0; }
section + section { border-top: 1px solid var(--line); }
h3 { gap: 7px; font-size: 13px; margin-bottom: 8px; }
h3 span { color: var(--muted); font-size: 12px; font-weight: 500; }
.hint, .empty { color: var(--muted); font-size: 12px; }
.hint { margin: -3px 0 6px; }
.empty { padding: 7px 0; text-align: center; border: 1px dashed var(--line); border-radius: 8px; }
.empty button { margin: 4px auto 0; }
article { border: 1px solid transparent; border-radius: 11px; }
article:hover, article:focus-within, article:has(.body) { background: var(--paper); border-color: var(--line); }
article.active { margin-top: 4px; border-color: #d2def9; background: var(--paper); }
.row { padding: 2px 3px 2px 6px; }
label { flex: 1; min-width: 0; gap: 5px; cursor: pointer; min-height: 28px; }
.selection { order: -1; gap: 7px; position: relative; font-size: 12px; color: var(--accent); }
input { position: absolute; opacity: 0; width: 16px; height: 16px; margin: 0; cursor: pointer; }
.box { justify-content: center; width: 16px; height: 16px; border: 1px solid #adbbd2; background: var(--paper); border-radius: 5px; }
label:hover .box { border-color: var(--accent); }
input:focus-visible + .box { outline: 2px solid var(--accent); outline-offset: 2px; }
.order { color: var(--accent); font: 600 12px/20px 'Segoe UI', sans-serif; }
.active .name { font-weight: 600; }
.active .box { background: var(--accent); border-color: var(--accent); color: white; }
.name { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.body { margin-inline: 11px; padding-block: 10px; border-top: 1px solid var(--line); white-space: pre-wrap; overflow-wrap: anywhere; font-size: 12px; line-height: 1.8; user-select: text; }
</style>
