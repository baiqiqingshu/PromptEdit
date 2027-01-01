<script setup>
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { ArrowLeft, Search, X } from 'lucide-vue-next'
import UpdatedDateFilter from './UpdatedDateFilter.vue'
import { readSession, writeSession } from './session.js'

const props = defineProps({ matchesDate: Function })
const emit = defineEmits(['close', 'select'])
const query = defineModel('query')
const tag = defineModel('tag')
const date = defineModel('date')
const { state } = inject('workspace')
const dialog = ref(null)
const input = ref(null)
const list = ref(null)
const includeHistory = ref(readSession('searchHistory', true) !== false)
watch(includeHistory, value => writeSession('searchHistory', value), { flush: 'sync' })
const keyword = computed(() => query.value.trim().toLowerCase())
const limit = ref(60)
const preview = ref(null)
const snapshot = ref(false)
const format = time => new Date(time).toLocaleString('zh-CN', { hour12: false })

const results = computed(() => {
  const rows = []
  function add(item, history) {
    const time = item.updatedAt || item.createdAt
    if (!props.matchesDate(time) || (tag.value && !item.tags?.includes(tag.value))) return
    const matches = text => text?.toLowerCase().includes(keyword.value)
    const inBody = keyword.value && matches(item.body)
    const inSnapshot = history && keyword.value && !inBody && matches(item.text)
    if (keyword.value && !inBody && !inSnapshot && !matches(item.title) && !item.tags?.some(matches)) return
    rows.push({ item, history, time, inSnapshot, inBody })
  }
  for (const node of state.value.nodes) add(node, false)
  if (includeHistory.value) for (const version of state.value.history) add(version, true)
  return rows.sort((a, b) => Date.parse(b.time) - Date.parse(a.time))
})

function snippet(row) {
  const text = (row.inSnapshot ? row.item.text : row.item.body) || ''
  const start = row.inSnapshot || row.inBody ? Math.max(0, text.toLowerCase().indexOf(keyword.value) - 24) : 0
  return (start ? '…' : '') + text.slice(start, start + 140)
}
function open(row) {
  if (!row.history) return emit('select', row.item.id)
  preview.value = row
  snapshot.value = !!row.inSnapshot
}
async function back() {
  preview.value = null
  await nextTick()
  input.value?.focus()
}
watch([keyword, includeHistory, tag, date], () => {
  limit.value = 60
  list.value.scrollTop = 0
})
onMounted(() => {
  dialog.value.showModal()
  input.value.select()
})
</script>

<template>
  <dialog ref="dialog" class="workspace-search" aria-label="搜索工作空间" @close="emit('close')"
    @cancel="preview && ($event.preventDefault(), back())">
    <header>
      <button v-if="preview" @click="back"><ArrowLeft :size="16" />返回结果</button>
      <strong>{{ preview ? '历史版本 · 只读' : '搜索工作空间' }}</strong>
      <button aria-label="关闭搜索" @click="dialog.close()"><X :size="18" /></button>
    </header>
    <div v-show="!preview" class="filters">
      <div class="row">
        <Search :size="16" />
        <input ref="input" v-model="query" type="search" aria-label="搜索" autofocus
          placeholder="搜索标题、正文、标签" @keydown.enter="!$event.isComposing && results.length && open(results[0])" />
        <label><input v-model="includeHistory" type="checkbox" />包含历史版本</label>
      </div>
      <UpdatedDateFilter v-model="date" />
      <button v-if="tag" @click="tag = ''"># {{ tag }} <X :size="14" /></button>
    </div>
    <div v-show="!preview" ref="list" class="list">
      <p aria-live="polite">{{ results.length ? `${results.length} 条结果` : '未找到匹配项' }}</p>
      <button v-for="row in results.slice(0, limit)" :key="`${row.history}:${row.item.id}`"
        class="result" @click="open(row)">
        <span class="row">
          <b>{{ row.history ? '历史版本' : row.item.kind === 'topic' ? '专题' : '当前任务' }}</b>
          <strong>{{ row.item.title || '未命名' }}</strong>
          <time>{{ format(row.time) }}</time>
        </span>
        <span v-if="row.item.tags?.length">#{{ row.item.tags.join(' #') }}</span>
        <span>{{ row.inSnapshot ? '拼接快照：' : '' }}{{ snippet(row) }}</span>
      </button>
      <button v-if="results.length > limit" @click="limit += 60">加载更多</button>
    </div>
    <article v-if="preview">
      <h3>{{ preview.item.title || '未命名' }}</h3>
      <time>{{ format(preview.time) }}</time>
      <p v-if="preview.item.tags?.length">#{{ preview.item.tags.join(' #') }}</p>
      <div class="row">
        <button :aria-pressed="!snapshot" @click="snapshot = false">正文原稿</button>
        <button :aria-pressed="snapshot" @click="snapshot = true">拼接快照</button>
      </div>
      <pre>{{ (snapshot ? preview.item.text : preview.item.body) || '（空）' }}</pre>
    </article>
  </dialog>
</template>

<style scoped>
.workspace-search {
  width: min(700px, 94vw); height: min(680px, 86vh); border: none; padding: 0;
  border-radius: 14px; background: var(--paper); color: var(--ink);
}
dialog[open] { display: flex; flex-direction: column; }
dialog::backdrop { background: #101b335c; }
header, .filters, article { padding: 12px 18px; }
header, .row, label, button { display: flex; align-items: center; gap: 8px; }
strong, input[type="search"] { flex: 1; min-width: 0; }
button { padding: 5px 8px; border-radius: 6px; }
button:hover, button[aria-pressed="true"] { color: var(--accent); background: var(--soft); }
.filters { background: var(--nav); color: white; --subtle: #afbfda; --hover: #ffffff19; }
.updated-date { margin-inline: 0; }
input[type="search"] { padding: 7px; border: none; border-radius: 6px; color: var(--ink); background: white; }
.list, article { overflow: auto; padding-inline: 16px; overflow-wrap: anywhere; }
.list, time { color: var(--muted); }
.result { width: 100%; display: grid; grid-template-columns: minmax(0, 1fr); text-align: left; padding: 10px; border-top: 1px solid var(--line); }
.result span, .result strong { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.result strong { color: var(--ink); }
b { color: var(--accent); }
pre { white-space: pre-wrap; font: var(--body-size)/var(--body-leading) var(--user-text-font, Consolas, monospace); }
</style>
