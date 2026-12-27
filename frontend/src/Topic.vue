<script setup>
import { computed, inject, ref } from 'vue'
import { ChevronRight, FileText, Folder, FolderOpen, FolderPlus, GitFork, ListTree, Plus } from 'lucide-vue-next'

const { state, selected, select, run, patch } = inject('workspace')
const creating = ref(false)
const ancestors = computed(() => {
  const nodes = new Map(state.value.nodes.map(n => [n.id, n]))
  const path = []
  for (let p = nodes.get(selected.value?.parentId); p; p = nodes.get(p.parentId)) path.unshift(p)
  return path
})
const overview = computed(() => {
  const groups = new Map()
  for (const n of state.value.nodes) {
    if (!groups.has(n.parentId)) groups.set(n.parentId, [])
    groups.get(n.parentId).push(n)
  }
  const id = selected.value?.id || ''
  const tasks = []
  function collect(parent, path) {
    for (const n of groups.get(parent) || []) {
      if (n.kind === 'task') tasks.push({ node: n, path: path.join(' / ') })
      collect(n.id, [...path, n.title])
    }
  }
  collect(id, [])
  tasks.sort((a, b) => Date.parse(b.node.updatedAt) - Date.parse(a.node.updatedAt))
  return { topics: (groups.get(id) || []).filter(n => n.kind === 'topic'), tasks }
})
const dateFormat = new Intl.DateTimeFormat('zh-CN', {
  year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false
})
function formatDate(value) {
  const time = Date.parse(value)
  return Number.isFinite(time) ? dateFormat.format(time) : '—'
}
async function create(kind) {
  if (creating.value) return
  creating.value = true
  try {
    const { id } = await run({ op: 'create', kind, parentId: selected.value?.id || '' })
    await select(id)
  } catch { /* App 已提示 */ }
  finally { creating.value = false }
}
function rename(event) {
  const name = event.target.value.trim()
  if (name && name !== selected.value.title) patch({ title: name })
  event.target.value = name || selected.value.title
}
</script>

<template>
  <main class="topic">
    <header>
      <FolderOpen :size="16" />
      <span>工作空间</span>
      <template v-for="n in ancestors" :key="n.id">
        <ChevronRight :size="14" />
        <button class="crumb truncate" :title="n.title" @click="select(n.id)">{{ n.title }}</button>
      </template>
      <template v-if="selected">
        <ChevronRight :size="14" />
        <span class="here truncate">{{ selected.title }}</span>
      </template>
    </header>
    <div v-if="!selected && !state.nodes.length" class="welcome empty">
      <div class="symbol"><GitFork :size="32" /></div>
      <h1>开始使用 PromptTree</h1>
      <p>用专题整理相关任务，也可以直接创建一条任务。</p>
      <div class="actions">
        <button class="secondary" @click="create('topic')"><FolderPlus :size="16" />新建专题</button>
        <button class="primary" @click="create('task')"><Plus :size="16" />新建任务</button>
      </div>
    </div>
    <div v-else class="scroll">
      <div class="content">
        <div class="heading">
          <span class="symbol"><FolderOpen :size="23" /></span>
          <input v-if="selected" aria-label="专题名称" :value="selected.title"
            @change="rename" @keydown.enter="!$event.isComposing && $event.target.blur()"
            @keydown.esc="$event.target.value = selected.title; $event.target.blur()" />
          <h1 v-else>工作空间</h1>
        </div>
        <section v-if="selected">
          <h2>专题说明</h2>
          <textarea :value="selected.body" aria-label="专题说明" rows="4" placeholder="写下专题的目标、背景或研究思路…"
            @input="patch({ body: $event.target.value })"></textarea>
        </section>
        <div v-if="overview.topics.length" class="folders">
          <button v-for="topic in overview.topics" :key="topic.id" class="secondary" :title="topic.title" @click="select(topic.id)">
            <Folder :size="15" /><span class="truncate">{{ topic.title }}</span><ChevronRight :size="13" />
          </button>
        </div>
        <section>
          <div class="bar">
            <h2>全部任务 <span class="count">{{ overview.tasks.length }}</span></h2>
            <div class="actions">
              <button class="secondary" @click="create('topic')"><FolderPlus :size="16" />{{ selected ? '新建子专题' : '新建专题' }}</button>
              <button class="primary" @click="create('task')"><Plus :size="16" />新建任务</button>
            </div>
          </div>
          <div v-if="overview.tasks.length" class="table">
            <div class="line columns"><span>任务名称</span><span>标签</span><span>最近更新</span></div>
            <button v-for="{ node, path } in overview.tasks" :key="node.id" class="line task"
              :title="[path, node.title].filter(Boolean).join(' / ')" @click="select(node.id)">
              <span class="name"><FileText :size="17" />
                <span class="details"><span class="truncate">{{ node.title }}</span><small v-if="path" class="truncate">{{ path }}</small></span>
              </span>
              <span class="tags" :title="node.tags.join('、')">
                <span v-for="tag in node.tags.slice(0, 2)" :key="tag" class="truncate">{{ tag }}</span>
                <small v-if="node.tags.length > 2">+{{ node.tags.length - 2 }}</small>
              </span>
              <time :datetime="node.updatedAt">{{ formatDate(node.updatedAt) }}</time>
            </button>
          </div>
          <div v-else class="empty placeholder">
            <ListTree :size="32" :stroke-width="1.5" />
            <h3>还没有任务</h3>
            <p>点击「新建任务」开始编写提示词。</p>
          </div>
        </section>
      </div>
    </div>
  </main>
</template>

<style scoped>
.topic { flex: 1; min-width: 0; display: flex; flex-direction: column; background: white; color: var(--ink); font-size: 13px; }
header, .heading, .actions, .bar, .name, .tags, .folders, h2, button { display: flex; align-items: center; gap: 8px; }
header { min-height: 56px; padding: 0 28px; color: var(--muted); border-bottom: 1px solid var(--line); overflow: hidden; }
svg, header > span:first-of-type { flex-shrink: 0; }
button { background: none; font: inherit; color: inherit; border: none; cursor: pointer; padding: 0; text-align: left; }
.truncate { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; }
.crumb { display: block; max-width: 140px; }
.crumb:hover { color: var(--accent); }
.here { color: var(--ink); }
.scroll { overflow: auto; flex: 1; }
.content { margin: auto; max-width: 1040px; padding: 36px clamp(24px, 4vw, 66px) 60px; }
.heading { gap: 12px; }
.symbol { display: grid; place-items: center; color: var(--accent); background: var(--soft); width: 42px; height: 42px; border-radius: 12px; flex-shrink: 0; }
h1, input { font: inherit; font-size: 25px; font-weight: 650; margin: 0; color: var(--ink); }
input { width: 100%; min-width: 0; outline: 0; border: none; padding: 5px 2px; }
input:focus { box-shadow: 0 1px var(--accent); }
section { margin-top: 30px; }
h2 { font-size: 15px; margin: 0; font-weight: 600; }
textarea { font: inherit; font-size: 14px; line-height: 1.8; color: inherit; resize: vertical; width: 100%; min-height: 88px; display: block; box-sizing: border-box; border-radius: 9px; border: 1px solid var(--line); padding: 13px 16px; margin-top: 12px; outline: none; }
textarea:focus { border-color: var(--accent); }
textarea::placeholder, small, time { color: var(--muted); }
.folders { margin-top: 16px; flex-wrap: wrap; }
.folders button { max-width: 240px; color: var(--accent); }
.bar { justify-content: space-between; margin-bottom: 14px; flex-wrap: wrap; }
.count { color: var(--accent); background: var(--soft); padding: 2px 7px; font-size: 12px; border-radius: 12px; }
.secondary, .primary { border-radius: 7px; height: 34px; padding: 0 13px; gap: 6px; }
.secondary { border: 1px solid var(--line); }
.primary { color: white; background: var(--accent); }
.primary:hover { filter: brightness(1.1); }
.secondary:hover, .task:hover { background: var(--panel); }
.table { border: 1px solid var(--line); border-radius: 10px; overflow: hidden; }
.line { width: 100%; display: grid; grid-template-columns: minmax(0, 1fr) minmax(60px, 25%) 128px; gap: 16px; box-sizing: border-box; align-items: center; padding: 0 16px; }
.columns { font-size: 12px; color: var(--muted); height: 37px; background: var(--panel); }
.task { border-top: 1px solid var(--line); min-height: 56px; padding-block: 11px; }
.name { font-size: 14px; gap: 10px; }
.name svg { color: var(--accent); }
.details { display: grid; min-width: 0; gap: 3px; }
small, time { font-size: 12px; font-variant-numeric: tabular-nums; }
.tags { gap: 5px; }
.tags span { font-size: 12px; color: var(--accent); background: var(--soft); padding: 3px 7px; border-radius: 5px; }
.empty { display: flex; flex-direction: column; align-items: center; justify-content: center; color: var(--muted); }
.welcome { flex: 1; padding-bottom: 7vh; }
.welcome .symbol { width: 62px; height: 62px; margin-bottom: 22px; border-radius: 18px; }
.welcome .actions { margin-top: 24px; color: var(--ink); }
.placeholder { border: 1px dashed var(--line); border-radius: 10px; padding: 46px 0; }
h3 { margin: 13px 0 0; font-size: 15px; color: var(--ink); }
p { margin: 8px 0 0; }
</style>
