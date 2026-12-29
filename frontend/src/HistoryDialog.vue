<script setup>
import { computed, inject, ref, watch } from 'vue'
import { Clock3, History, Search, X } from 'lucide-vue-next'
import HistoryVersion from './HistoryVersion.vue'

const emit = defineEmits(['close', 'copy', 'apply'])
const { state, selected, flush, run, notify } = inject('workspace')
const rootId = selected.value.id
const descendants = ref(false)
const query = ref('')
const field = ref('all')
const fields = { all: '全部', title: '标题', body: '正文', text: '拼接快照', tags: '标签' }
const keyword = computed(() => query.value.trim().toLowerCase())
const timeline = ref(null)
const deleting = ref(false)
const scopedRecords = computed(() => {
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
    .sort((a, b) => Date.parse(b.updatedAt || b.createdAt) - Date.parse(a.updatedAt || a.createdAt))
})
const matches = value => value?.toLowerCase().includes(keyword.value)
const records = computed(() => {
  if (!keyword.value) return scopedRecords.value
  return scopedRecords.value.filter(item => {
    if (field.value === 'tags') return item.tags?.some(matches)
    if (field.value !== 'all') return matches(item[field.value])
    return matches(item.title) || item.tags?.some(matches) || matches(item.body) || matches(item.text)
  })
})

function preferSnapshot(item) {
  return field.value === 'text' || (field.value === 'all' && !!keyword.value &&
    !matches(item.body) && !!matches(item.text))
}

function filterTag(tag) {
  field.value = tag ? 'tags' : 'all'
  query.value = tag
}
watch([keyword, field, descendants], () => {
  if (timeline.value) timeline.value.scrollTop = 0
})

async function deleteHistory(item) {
  if (deleting.value) return
  deleting.value = true
  try {
    await flush()
    if (!timeline.value || selected.value?.id !== rootId) return
    const current = records.value.find(record => record.id === item.id)
    if (!current || JSON.stringify(current) !== JSON.stringify(item)) {
      return notify('版本已变化，请核对后重新删除')
    }
    const time = new Date(item.updatedAt || item.createdAt).toLocaleString('zh-CN', { hour12: false })
    const title = item.title || '未命名任务'
    if (!window.confirm(`确定永久删除「${title}」在 ${time} 的历史版本？\n仅删除此版本，不影响当前草稿和其他版本。此操作无法撤销。`)) return
    await run({ op: 'deleteHistory', id: item.id }, state.value.revision)
    notify('已删除该历史版本')
  } catch {
    // Workspace reports flush and revision errors.
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <section class="history" aria-label="版本历史" @keydown.esc.stop="emit('close')">
    <header>
      <History :size="16" /><strong>版本历史 · {{ records.length }}</strong>
      <div class="search">
        <Search :size="14" />
        <select v-model="field" aria-label="历史搜索范围">
          <option v-for="(name, key) in fields" :key="key" :value="key">{{ name }}</option>
        </select>
        <input v-model="query" aria-label="搜索历史版本" placeholder="搜索历史版本" />
        <button v-if="query" aria-label="清空搜索" title="清空搜索" @click="filterTag('')"><X :size="14" /></button>
      </div>
      <label><input v-model="descendants" type="checkbox" />包含子任务</label>
      <button aria-label="关闭历史" title="返回正文" @click="emit('close')"><X :size="16" /></button>
    </header>
    <div v-if="scopedRecords.length && !records.length" class="empty">
      <Search :size="24" /><strong>没有匹配的版本</strong>
      <button @click="filterTag('')">清空搜索</button>
    </div>
    <div v-else-if="!records.length" class="empty">
      <Clock3 :size="28" /><strong>还没有版本</strong>
      复制内容或点击「存版本」即可保留快照
    </div>
    <div v-else ref="timeline" class="timeline" aria-label="历史时间线" tabindex="0">
      <HistoryVersion v-for="item in records" :key="item.id" :item="item" :prefer-snapshot="preferSnapshot(item)"
        :deleting="deleting" @filter="filterTag" @delete="deleteHistory(item)"
        :child="item.nodeId !== rootId" @copy="emit('copy', item.body)" @apply="emit('apply', item)" />
    </div>
  </section>
</template>

<style scoped>
.history, .empty { display: flex; flex-direction: column; flex: 1; }
.history { min-height: 200px; border-top: 1px solid var(--line); }
header, label, button { display: flex; align-items: center; gap: 6px; }
header { flex: none; color: var(--muted); flex-wrap: wrap; min-height: fit-content; }
strong { color: var(--ink); }
.search {
  display: flex; align-items: center; gap: 4px; flex: 1 1 210px; max-width: 300px;
  border: 1px solid var(--line); border-radius: 6px; padding-left: 6px; min-height: 28px;
}
.search:focus-within { border-color: var(--accent); }
.search select { color: var(--ink); background: transparent; border: none; cursor: pointer; }
.search input { flex: 1; min-width: 0; border: none; outline: none; color: var(--ink); background: transparent; }
label { margin-left: auto; cursor: pointer; }
button:hover { background: var(--soft); color: var(--accent); border-radius: 6px; }
.empty { align-items: center; justify-content: center; gap: 10px; color: var(--muted); }
.timeline { overflow: auto; padding: 4px 6px 12px 22px; }
</style>
