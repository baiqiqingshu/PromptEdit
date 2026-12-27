<script setup>
import { computed, inject, onMounted, ref, watch } from 'vue'
import { diffLines } from 'diff'
import { Clock3, History, X } from 'lucide-vue-next'

const emit = defineEmits(['close'])
const { state, selected, run } = inject('workspace')
const rootId = selected.value.id
const dialog = ref(null)
const descendants = ref(false)
const activeId = ref('')
const mode = ref('text')
const target = ref(null)
const failed = ref(false)
const tabs = { text: '拼接快照', body: '正文原稿', diff: '对比当前' }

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
        <strong><History :size="18" />版本历史</strong>
        <span>{{ records.length }} 条</span>
        <label><input v-model="descendants" type="checkbox" />包含子任务</label>
        <button aria-label="关闭历史" @click="dialog.close()"><X :size="18" /></button>
      </header>
      <div v-if="!active" class="empty">
        <Clock3 :size="30" />
        <strong>还没有版本</strong>
        复制内容或点击「存版本」即可保留快照
      </div>
      <div v-else class="layout">
        <aside>
          <button v-for="item in records" :key="item.id" :aria-pressed="item.id === active.id"
            @click="activeId = item.id">
            <time>{{ dateFormat.format(new Date(item.createdAt)) }}</time>
            <span>{{ item.nodeId === rootId ? '' : '子任务 · ' }}{{ item.title || '未命名任务' }}</span>
          </button>
        </aside>
        <section>
          <h3>{{ active.title || '未命名任务' }}</h3>
          <nav>
            <button v-for="(name, key) in tabs" :key="key" :aria-pressed="mode === key"
              @click="mode = key">{{ name }}</button>
          </nav>
          <div :key="active.id + mode" class="content">
            <pre v-if="mode !== 'diff'">{{ active[mode] || '（空）' }}</pre>
            <div v-else-if="failed" class="empty">
              无法读取当前拼接内容
              <button @click="compare(compareId)">重试</button>
            </div>
            <div v-else-if="target === null" class="empty">正在获取当前内容…</div>
            <div v-else-if="active.text === target" class="empty">该任务的当前拼接内容与快照一致</div>
            <template v-else>
              <div class="legend">
                <span class="removed">− 历史拼接</span>
                <span class="added">+ 该任务当前拼接</span>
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
  border: 0; padding: 0; margin: auto; background: white; color: var(--ink);
  border-radius: 14px; box-shadow: 0 18px 70px #0b31292b; width: min(980px, 94vw);
}
dialog::backdrop { background: #102b235c; }
.history, section, aside, .empty { display: flex; flex-direction: column; }
.history { height: 82vh; font-size: 13px; }
header, strong, label, nav, .legend { display: flex; align-items: center; gap: 9px; }
header { padding: 14px 20px; border-bottom: 1px solid var(--line); color: var(--muted); }
strong { font-size: 16px; color: var(--ink); }
label { gap: 5px; margin-left: auto; cursor: pointer; }
input { accent-color: var(--accent); }
button {
  cursor: pointer; border: 0; border-radius: 6px; background: transparent; color: inherit;
  padding: 7px 10px; font: inherit; display: grid; place-items: center;
}
button:hover, button[aria-pressed=true] { background: var(--soft); color: var(--accent); }
button[aria-pressed=true] { font-weight: 600; }
.empty { flex: 1; align-items: center; justify-content: center; gap: 12px; color: var(--muted); padding: 30px 10px; }
.layout { display: flex; flex: 1; min-height: 0; }
aside {
  flex: 0 0 224px; padding: 12px; overflow: auto; gap: 5px; background: var(--panel);
  border-right: 1px solid var(--line);
}
aside button { display: block; text-align: left; padding: 12px; }
aside span { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
time { display: block; font-size: 12px; margin-bottom: 6px; font-variant-numeric: tabular-nums; color: var(--muted); }
section { flex: 1; min-width: 0; min-height: 0; }
h3 { margin: 18px 22px 12px; overflow-wrap: anywhere; max-height: 58px; overflow: auto; }
nav { padding: 0 20px 12px; gap: 3px; border-bottom: 1px solid var(--line); color: var(--muted); }
.content { flex: 1; overflow: auto; padding: 18px 22px; }
pre {
  font: inherit; font-size: 14px; line-height: 1.85; white-space: pre-wrap; overflow-wrap: anywhere;
  margin: 0; user-select: text;
}
.legend { margin-bottom: 12px; font-size: 12px; }
.legend span { padding: 4px 8px; border-radius: 4px; }
.chunk { position: relative; padding: 0 6px 0 24px; }
.removed { background: #fff0ef; color: #9e3735; }
.added { background: #e2f7eb; color: #17633d; }
.chunk.removed::before, .chunk.added::before { position: absolute; left: 7px; content: '−'; }
.chunk.added::before { content: '+'; }
@media (max-width: 700px) {
  .layout { flex-direction: column; }
  aside { flex: 0 0 auto; flex-direction: row; border-right: none; padding: 6px; }
  aside button { flex: 0 0 185px; min-width: 0; }
  header { padding: 10px; }
  nav { padding-inline: 10px; }
}
</style>
