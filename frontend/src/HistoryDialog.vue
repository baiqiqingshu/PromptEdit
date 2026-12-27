<script setup>
import { computed, inject, onMounted, ref, watch } from 'vue'
import { diffLines } from 'diff'
import { AlertCircle, CheckCircle2, Clock3, Columns2, FileText, History, Layers, Loader2, X } from 'lucide-vue-next'

const emit = defineEmits(['close'])
const { state, selected, run } = inject('workspace')
const rootId = selected.value.id
const dialog = ref(null)
const descendants = ref(false)
const activeId = ref('')
const mode = ref('text')
const target = ref(null)
const failed = ref(false)
const tabs = {
  text: { name: '拼接快照', icon: Layers },
  body: { name: '正文原稿', icon: FileText },
  diff: { name: '对比当前', icon: Columns2 }
}

const records = computed(() => {
  const ids = new Set([rootId])
  if (descendants.value) {
    const children = new Map()
    for (const node of state.value.nodes) {
      if (!children.has(node.parentId)) children.set(node.parentId, [])
      children.get(node.parentId).push(node.id)
    }
    for (const id of ids) {
      for (const child of children.get(id) || []) ids.add(child)
    }
  }
  return state.value.history.filter(item => ids.has(item.nodeId))
    .sort((a, b) => Date.parse(b.createdAt) - Date.parse(a.createdAt))
})
const active = computed(() => records.value.find(item => item.id === activeId.value) || records.value[0])
const dateFormat = new Intl.DateTimeFormat('zh-CN', {
  year: 'numeric', month: '2-digit', day: '2-digit',
  hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false
})

// Diff each snapshot against its own task, including when browsing descendants.
const compareId = computed(() => mode.value === 'diff' ? active.value?.nodeId : null)
let sequence = 0
async function compare(id) {
  const key = ++sequence
  target.value = null
  failed.value = false
  if (!id) return
  try {
    const result = await run({ op: 'preview', id })
    if (key === sequence) target.value = result.text
  } catch {
    if (key === sequence) failed.value = true
  }
}
watch(compareId, compare)
const changes = computed(() => {
  const oldText = active.value.text
  const newText = target.value
  return diffLines(oldText, newText, { maxEditLength: 1500, timeout: 300 }) ||
    [{ removed: true, value: oldText }, { added: true, value: newText }]
})
onMounted(() => dialog.value.showModal())
</script>

<template>
  <dialog ref="dialog" aria-label="版本历史" @close="emit('close')">
    <div class="history">
      <header>
        <strong><History :size="20" />版本历史</strong>
        <span class="count">{{ records.length }} 条</span>
        <label><input v-model="descendants" type="checkbox" />包含子任务</label>
        <button aria-label="关闭历史" title="关闭 (Esc)" @click="dialog.close()"><X :size="18" /></button>
      </header>
      <div v-if="!active" class="empty">
        <Clock3 :size="30" />
        <strong>还没有版本</strong>
        复制内容或点击「存版本」即可保留快照
      </div>
      <div v-else class="layout">
        <aside aria-label="历史时间线">
          <button v-for="item in records" :key="item.id" :aria-pressed="item.id === active.id"
            @click="activeId = item.id">
            <time :datetime="item.createdAt">{{ dateFormat.format(new Date(item.createdAt)) }}</time>
            <span :title="item.title"><small v-if="item.nodeId !== rootId">子任务</small>{{ item.title || '未命名任务' }}</span>
          </button>
        </aside>
        <section>
          <h3>{{ active.title || '未命名任务' }}</h3>
          <nav aria-label="历史查看方式">
            <button v-for="(tab, key) in tabs" :key="key" :aria-pressed="mode === key"
              @click="mode = key"><component :is="tab.icon" :size="16" />{{ tab.name }}</button>
          </nav>
          <div :key="active.id + mode" class="content">
            <template v-if="mode !== 'diff'">
              <pre v-if="active[mode]">{{ active[mode] }}</pre>
              <div v-else class="empty"><FileText :size="28" />{{ tabs[mode].name }}为空</div>
            </template>
            <div v-else-if="failed" class="empty" role="alert">
              <AlertCircle :size="28" />
              无法读取当前拼接内容
              <button @click="compare(compareId)">重试</button>
            </div>
            <div v-else-if="target === null" class="empty" role="status">
              <Loader2 class="spinner" :size="24" />正在获取当前内容…
            </div>
            <div v-else-if="active.text === target" class="empty" role="status">
              <CheckCircle2 :size="28" />该任务的当前拼接内容与快照一致
            </div>
            <template v-else>
              <div class="legend">
                <span class="removed">− 已删除 · 历史拼接</span>
                <span class="added">+ 新增 · 当前拼接</span>
              </div>
              <pre v-for="(part, i) in changes" :key="i" class="chunk"
                :class="{ added: part.added, removed: part.removed }">{{ part.value }}</pre>
            </template>
          </div>
        </section>
      </div>
    </div>
  </dialog>
</template>

<style scoped>
dialog {
  border: 0; padding: 0; margin: auto; background: var(--paper); color: var(--ink);
  border-radius: 14px; box-shadow: 0 20px 70px #101f3d40; width: min(1040px, 94vw);
}
dialog::backdrop { background: #101e3b66; }
.history, section, aside, .empty { display: flex; flex-direction: column; }
.history { height: 84vh; font-size: 13px; }
header, strong, label, nav, .legend { display: flex; align-items: center; gap: 9px; }
header { height: 68px; padding: 0 20px; border-bottom: 1px solid var(--line); color: var(--muted); }
strong { font-size: 16px; color: var(--ink); }
strong svg, .empty svg { color: var(--accent); }
.count { padding: 2px 9px; background: var(--panel); border-radius: 12px; font-size: 12px; }
label { gap: 5px; margin-left: auto; cursor: pointer; }
input { width: 15px; height: 15px; }
button {
  border-radius: 8px; padding: 0 12px; min-height: 34px;
  display: flex; align-items: center; gap: 6px;
}
header button { padding: 8px; margin-left: 8px; }
button:hover { background: var(--soft); color: var(--accent); }
button[aria-pressed=true] { font-weight: 600; }
.empty { flex: 1; align-items: center; justify-content: center; gap: 12px; color: var(--muted); padding: 30px 10px; }
.empty[role=alert] svg { color: #bc5b22; }
.empty button { background: var(--accent); color: white; padding-inline: 18px; }
.empty button:hover { background: #234ac1; }
@media (prefers-reduced-motion: no-preference) {
  .spinner { animation: spin 1s linear infinite; }
}
@keyframes spin { to { transform: rotate(360deg); } }
.layout { display: flex; flex: 1; min-height: 0; }
aside {
  flex: 0 0 264px; padding: 16px 12px 16px 32px; overflow: auto; gap: 6px; background: var(--panel);
  border-right: 1px solid var(--line);
}
aside button { position: relative; display: block; flex: none; text-align: left; padding: 11px 12px; border: 1px solid transparent; }
aside button:not(:last-child)::before {
  content: ''; position: absolute; left: -14px; top: 21px; height: calc(100% + 8px);
  width: 1px; background: #cdd7e8;
}
aside button::after {
  content: ''; position: absolute; left: -18px; top: 16px; width: 9px; height: 9px;
  border-radius: 50%; border: 2px solid #a9b9d1; background: var(--paper);
}
aside button[aria-pressed=true] { background: var(--paper); border-color: #bdcdf9; box-shadow: var(--shadow); }
aside button[aria-pressed=true]::after { background: var(--accent); border-color: var(--accent); box-shadow: 0 0 0 4px #dce6ff; }
aside button[aria-pressed=true] time { color: var(--accent); }
small { margin-right: 6px; padding: 2px 5px; border-radius: 5px; background: #ffebdb; color: #914615; }
aside span { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
time { display: block; font-size: 12px; margin-bottom: 6px; font-variant-numeric: tabular-nums; color: var(--muted); }
section { flex: 1; min-width: 0; min-height: 0; }
h3 { font-size: 17px; margin: 20px 26px 12px; overflow-wrap: anywhere; max-height: 58px; overflow: auto; }
nav { margin: 0 26px 16px; padding: 3px; align-self: flex-start; gap: 3px; border-radius: 10px; background: var(--panel); color: var(--muted); }
nav button[aria-pressed=true] { background: var(--accent); color: white; }
.content { flex: 1; overflow: auto; padding: 0 26px 22px; border-top: 1px solid var(--line); }
.content > pre:first-child { padding-top: 18px; }
.content .empty { min-height: 100%; }
pre {
  font: inherit; font-size: 14px; line-height: 1.85; white-space: pre-wrap; overflow-wrap: anywhere;
  margin: 0; user-select: text;
}
.legend { position: sticky; top: 0; z-index: 1; padding: 12px 0; background: var(--paper); font-size: 12px; }
.legend span { padding: 4px 8px; border-radius: 8px; }
.chunk { position: relative; padding: 0 8px 0 30px; border-left: 3px solid transparent; }
.chunk.removed { border-color: #de7772; }
.chunk.added { border-color: #42ab80; }
.removed { background: #fff0ef; color: #9e3735; }
.added { background: #e2f7eb; color: #17633d; }
.chunk.removed::before, .chunk.added::before { position: absolute; left: 7px; content: '−'; }
.chunk.added::before { content: '+'; }
@media (max-width: 700px) {
  .layout { flex-direction: column; }
  aside { flex: 0 0 auto; flex-direction: row; border-right: none; padding: 6px; }
  aside button { flex: 0 0 185px; min-width: 0; }
  aside button::before, aside button::after, nav svg { display: none; }
  header { padding: 10px; }
  nav { margin-inline: 10px; }
  nav button { padding-inline: 7px; }
}
</style>
