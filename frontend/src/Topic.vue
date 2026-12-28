<script setup>
import { computed, inject, ref } from 'vue'
import TemplatePanel from './TemplatePanel.vue'
import TopicParams from './TopicParams.vue'
import { ChevronRight, Clock3, FileText, Folder, FolderOpen, FolderPlus, GitFork, ListTree, Pencil, Plus, Tags } from 'lucide-vue-next'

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
      <nav aria-label="专题路径">
        <FolderOpen :size="16" />
        <span>工作空间</span>
        <template v-for="n in ancestors" :key="n.id">
          <ChevronRight :size="14" />
          <button class="crumb truncate" :title="n.title" @click="select(n.id)">{{ n.title }}</button>
        </template>
        <template v-if="selected">
          <ChevronRight :size="14" />
          <span class="here truncate" :title="selected.title" aria-current="page">{{ selected.title }}</span>
        </template>
      </nav>
      <div v-if="selected || state.nodes.length" class="actions">
        <button class="secondary" :disabled="creating" @click="create('topic')"><FolderPlus :size="16" />{{ selected ? '新建子专题' : '新建专题' }}</button>
        <button class="primary" :disabled="creating" @click="create('task')"><Plus :size="16" />新建任务</button>
      </div>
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
        <section class="summary">
          <div class="heading">
            <span class="symbol"><FolderOpen :size="23" /></span>
            <label v-if="selected" class="title" title="编辑专题名称">
              <input aria-label="专题名称" :value="selected.title"
                @change="rename" @keydown.enter="!$event.isComposing && $event.target.blur()"
                @keydown.esc="$event.target.value = selected.title; $event.target.blur()" />
              <Pencil :size="16" />
            </label>
            <h1 v-else>工作空间</h1>
          </div>
          <textarea v-if="selected" :value="selected.body" aria-label="专题说明" rows="2" placeholder="添加专题说明，写下目标、背景或研究思路…"
            @input="patch({ body: $event.target.value })"></textarea>
          <div v-if="overview.topics.length" class="folders">
            <h2>{{ selected ? '子专题' : '专题' }}</h2>
            <button v-for="topic in overview.topics" :key="topic.id" class="folder" :title="topic.title" @click="select(topic.id)">
              <Folder :size="16" /><span class="truncate">{{ topic.title }}</span><ChevronRight :size="14" />
            </button>
          </div>
        </section>
        <section v-if="selected" class="defaults">
          <TemplatePanel />
          <TopicParams />
        </section>
        <section class="tasks">
          <h2><ListTree :size="18" />全部任务 <span class="count">{{ overview.tasks.length }}</span></h2>
          <div v-if="overview.tasks.length" class="table">
            <div class="line columns"><span>任务名称</span><span><Tags :size="14" />标签</span><span><Clock3 :size="14" />最近更新</span></div>
            <button v-for="{ node, path } in overview.tasks" :key="node.id" class="line task"
              :title="[path, node.title].filter(Boolean).join(' / ')" @click="select(node.id)">
              <span class="name"><span class="file"><FileText :size="16" /></span>
                <span class="details"><span class="truncate">{{ node.title }}</span><small v-if="path" class="truncate">{{ path }}</small></span>
              </span>
              <span class="tags" :title="node.tags.join('、')">
                <span v-for="tag in node.tags.slice(0, 2)" :key="tag" class="truncate">{{ tag }}</span>
                <small v-if="node.tags.length > 2">+{{ node.tags.length - 2 }}</small>
              </span>
              <time :datetime="node.updatedAt">{{ formatDate(node.updatedAt) }}</time>
              <ChevronRight class="go" :size="16" />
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
.topic { flex: 1; min-width: 0; display: flex; flex-direction: column; background: var(--panel); font-size: 12px; }
header, nav, .heading, .title, .actions, .name, .tags, .folders, .columns span, h2, button { display: flex; align-items: center; gap: 6px; }
header { flex: 0 0 var(--bar-height); padding: 0 14px; background: var(--paper); border-bottom: 1px solid var(--line); justify-content: space-between; gap: 12px; }
nav { color: var(--muted); overflow: auto; scrollbar-width: none; padding: 5px 3px; }
svg, nav > span:first-of-type, .actions { flex-shrink: 0; }
button { text-align: left; transition: background .14s, color .14s, border-color .14s; }
.truncate { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; }
.crumb { display: block; min-width: 48px; max-width: 140px; padding: 5px; border-radius: 8px; }
.crumb:hover { color: var(--accent); background: var(--soft); }
.here { color: var(--ink); min-width: 72px; }
.scroll { overflow: auto; flex: 1; }
.content { margin: auto; max-width: 1160px; padding: 10px clamp(10px, 1.3vw, 20px) 24px; }
section { background: var(--paper); border: 1px solid var(--line); border-radius: 14px; box-shadow: var(--shadow); }
.summary { padding: 10px 12px; }
.symbol { display: grid; place-items: center; color: var(--accent); background: var(--soft); width: 34px; height: 34px; border-radius: 10px; flex-shrink: 0; }
h1, input { font-size: 18px; font-weight: 650; margin: 0; color: var(--ink); }
.title { flex: 1; min-width: 0; padding: 2px 10px; color: var(--muted); cursor: text; }
input { width: 100%; min-width: 0; outline: 0; border: none; background: transparent; padding: 0; }
textarea { resize: vertical; width: 100%; display: block; min-height: 44px; line-height: 18px; padding: 4px 8px; margin-top: 4px; outline: none; }
.title, textarea { border: 1px solid transparent; border-radius: 8px; }
.title:hover, textarea:hover { background: var(--panel); }
.title:focus-within, textarea:focus { border-color: var(--accent); background: var(--paper); box-shadow: 0 0 0 3px var(--soft); }
.title:focus-within svg { color: var(--accent); }
textarea::placeholder, small, time { color: var(--muted); }
.folders { margin-top: 6px; padding-top: 7px; border-top: 1px solid var(--line); flex-wrap: wrap; }
h2 { font-size: 14px; margin: 0; font-weight: 600; }
.folders h2 { font-size: 13px; color: var(--muted); margin-right: 6px; }
.folder { max-width: 220px; border: 1px solid var(--line); border-radius: 7px; padding: 0 8px; height: 27px; }
.folder svg:first-child { color: #d57b36; fill: var(--warm); }
.folder svg:last-child, .go { color: var(--muted); }
.defaults { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 300px), 1fr)); gap: 8px; margin-top: 10px; overflow: hidden; }
.tasks { overflow: hidden; margin-top: 10px; }
.tasks h2 { padding: 7px 12px; }
.tasks h2 svg { color: var(--accent); }
.count { color: var(--accent); background: var(--soft); padding: 2px 7px; font-size: 12px; border-radius: 12px; }
.secondary, .primary { border-radius: 8px; height: 28px; padding: 0 9px; gap: 5px; }
.secondary { border: 1px solid var(--line); background: var(--paper); }
.primary { color: white; background: var(--accent); }
.primary:enabled:hover { background: #244ac0; }
.secondary:enabled:hover, .folder:hover { background: var(--soft); border-color: #b7c9fb; color: var(--accent); }
.line { width: 100%; display: grid; grid-template-columns: minmax(0, 1fr) 24% 128px 16px; gap: 8px; align-items: center; padding: 0 12px; }
.columns { font-size: 12px; color: var(--muted); height: 26px; background: var(--panel); }
.task { border-top: 1px solid var(--line); min-height: 33px; padding-block: 3px; outline-offset: -2px; }
.task:hover, .task:focus-visible { background: #f5f8ff; box-shadow: inset 3px 0 var(--accent); }
.task:hover .go, .task:hover .name { color: var(--accent); }
.name { font-size: 13px; gap: 6px; font-weight: 500; }
.file { display: grid; place-items: center; flex: none; width: 23px; height: 23px; border-radius: 6px; color: var(--accent); background: var(--soft); }
.details { display: grid; min-width: 0; line-height: 1.3; }
.details small { font-weight: 400; }
small, time { font-size: 12px; font-variant-numeric: tabular-nums; }
.tags { gap: 5px; }
.tags span { font-size: 12px; color: var(--accent); background: var(--soft); padding: 3px 7px; border-radius: 5px; }
.empty { display: flex; flex-direction: column; align-items: center; justify-content: center; color: var(--muted); }
.welcome { flex: 1; padding-bottom: 7vh; }
.welcome .symbol { width: 62px; height: 62px; margin-bottom: 22px; border-radius: 18px; }
.welcome .actions { margin-top: 24px; color: var(--ink); }
.placeholder { border-top: 1px solid var(--line); padding: 38px 0; }
h3 { margin: 13px 0 0; font-size: 15px; color: var(--ink); }
p { margin: 8px 0 0; }
</style>
