<script setup>
import { computed, inject, ref, watch } from 'vue'
import { Copy, RotateCcw, Tag, Trash2 } from 'lucide-vue-next'
import { diffLines } from 'diff'

const props = defineProps({ item: Object, child: Boolean, deleting: Boolean, preferSnapshot: Boolean })
const emit = defineEmits(['copy', 'apply', 'filter', 'delete'])
const { state, run, notify } = inject('workspace')
const mode = ref('body')
const tabs = { body: '正文原稿', text: '拼接快照', diff: '对比当前拼接', bodyDiff: '仅正文对比' }
watch(() => props.preferSnapshot, snapshot => {
  if (mode.value === 'body' || mode.value === 'text') mode.value = snapshot ? 'text' : 'body'
}, { immediate: true })
const editing = ref(false)
const saving = ref(false)
const draft = ref('')
let original

function editTags() {
  original = (props.item.tags || []).join('，')
  draft.value = original
  editing.value = true
}

async function saveTags() {
  if (saving.value) return
  if (original !== (props.item.tags || []).join('，')) return notify('标签已变化，请取消后重新编辑')
  const tags = [...new Set(draft.value.split(/[,，、\n]/).map(tag => tag.trim()).filter(Boolean))]
  saving.value = true
  try {
    await run({ op: 'historyTags', id: props.item.id, tags }, state.value.revision)
    editing.value = false
  } catch {
    // Keep the draft for retry; the workspace reports the error.
  } finally {
    saving.value = false
  }
}

const preview = ref(null)
const failed = ref(false)
let request = 0
async function compare() {
  const current = ++request
  preview.value = null
  failed.value = false
  try {
    const result = await run({ op: 'preview', id: props.item.nodeId })
    if (current === request) preview.value = result.text || ''
  } catch {
    if (current === request) failed.value = true
  }
}
watch(mode, value => {
  if (value === 'diff') compare()
})
const bodyOnly = computed(() => mode.value === 'bodyDiff')
const source = computed(() => (bodyOnly.value ? props.item.body : props.item.text) || '')
const target = computed(() => {
  if (!bodyOnly.value) return preview.value
  const node = state.value.nodes.find(node => node.id === props.item.nodeId)
  return node ? node.body || '' : null
})
const changes = computed(() => {
  const oldText = source.value
  const newText = target.value
  return diffLines(oldText, newText, { maxEditLength: 1500, timeout: 300 }) ||
    [{ removed: true, value: oldText }, { added: true, value: newText }]
})
const format = date => new Date(date).toLocaleString('zh-CN', { hour12: false })
const timestamp = computed(() => props.item.updatedAt || props.item.createdAt)
</script>

<template>
  <article>
    <div class="row labels">
      <button v-for="tag in item.tags" :key="tag" class="tag" :title="`筛选标签：${tag}`"
        @click="emit('filter', tag)">{{ tag }}</button>
      <button v-if="!editing" class="edit" @click="editTags">
        <Tag :size="13" />{{ item.tags?.length ? '编辑标签' : '添加标签' }}
      </button>
      <form v-else class="row" @submit.prevent="saveTags" @keydown.esc.stop="editing = false">
        <input v-model="draft" aria-label="版本标签" placeholder="多个标签用逗号分隔" :disabled="saving" />
        <button :disabled="saving">保存</button>
        <button type="button" :disabled="saving" @click="editing = false">取消</button>
      </form>
    </div>
    <div class="row">
      <time :datetime="timestamp">{{ format(timestamp) }}</time>
      <small v-if="timestamp !== item.createdAt">创建于 {{ format(item.createdAt) }}</small>
      <span v-if="child">子任务</span><strong>{{ item.title || '未命名任务' }}</strong>
    </div>
    <div class="row">
      <button v-for="(name, key) in tabs" :key="key" :aria-pressed="mode === key" @click="mode = key">{{ name }}</button>
    </div>
    <div class="body">
      <template v-if="mode === 'body' || mode === 'text'">
        <pre v-if="item[mode]">{{ item[mode] }}</pre>
        <span v-else>{{ tabs[mode] }}为空</span>
      </template>
      <span v-else-if="bodyOnly && target === null">找不到对应任务，无法对比正文</span>
      <button v-else-if="!bodyOnly && failed" @click="compare">无法读取当前拼接内容，重试</button>
      <span v-else-if="target === null">正在获取当前内容…</span>
      <span v-else-if="source === target">{{ bodyOnly ? '该任务的当前正文与原稿一致' : '该任务的当前拼接内容与快照一致' }}</span>
      <template v-else>
        <span class="removed">− 已删除 · 历史{{ bodyOnly ? '正文' : '拼接' }}</span>
        <span class="added">+ 新增 · 当前{{ bodyOnly ? '正文' : '拼接' }}</span>
        <pre v-for="(part, i) in changes" :key="i"
          :class="{ added: part.added, removed: part.removed }">{{ part.value }}</pre>
      </template>
    </div>
    <div class="row actions">
      <button class="delete" :disabled="deleting || editing || saving" @click="emit('delete')">
        <Trash2 :size="14" />删除版本
      </button>
      <button :disabled="!item.body?.trim()" @click="emit('copy')"><Copy :size="14" />复制原稿</button>
      <button :disabled="!item.body?.trim()" title="应用到当前任务正文" @click="emit('apply')"><RotateCcw :size="14" />应用原稿</button>
    </div>
  </article>
</template>

<style scoped>
article {
  position: relative; padding: 10px 12px; border-radius: 10px; border: 1px solid var(--line);
  font-size: 12px; color: var(--muted); overflow-wrap: anywhere;
}
article:not(:last-child) { margin-bottom: 14px; }
article:not(:last-child)::before {
  content: ''; position: absolute; left: -15px; top: 18px; height: calc(100% + 16px);
  width: 1px; background: var(--line);
}
article::after {
  content: ''; position: absolute; left: -19px; top: 14px; width: 9px; height: 9px;
  border-radius: 50%; background: var(--accent); box-shadow: 0 0 0 3px var(--soft);
}
.row, button { display: flex; align-items: center; gap: 5px; }
.row { flex-wrap: wrap; }
.labels { color: var(--accent); font-weight: 600; margin-bottom: 4px; }
.tag { max-width: 100%; overflow-wrap: anywhere; }
.tag:hover { text-decoration: underline; }
.edit { border: 1px dashed currentColor; }
.delete { margin-right: auto; color: var(--muted); }
.delete:hover:not(:disabled) { background: #fff0ef; color: #9e3735; }
strong, pre, input { color: var(--ink); }
.tag, button:hover:not(:disabled), button[aria-pressed=true] { background: var(--soft); color: var(--accent); }
.tag, button, input { border-radius: 6px; padding: 3px 6px; }
form { flex: 1 1 100%; min-width: 0; margin-block: 6px; }
input { flex: 1; min-width: 90px; border: 1px solid var(--line); }
.body { padding: 10px 4px; user-select: text; }
pre { font: inherit; white-space: pre-wrap; margin: 0; }
.removed { background: #fff0ef; color: #9e3735; }
.added { background: #e2f7eb; color: #17633d; }
.actions { justify-content: flex-end; color: var(--accent); }
</style>
