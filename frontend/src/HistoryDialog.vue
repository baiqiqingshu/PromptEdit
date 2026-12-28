<script setup>
import { computed, inject, ref } from 'vue'
import { Clock3, History, X } from 'lucide-vue-next'
import HistoryVersion from './HistoryVersion.vue'

const emit = defineEmits(['close', 'copy', 'apply'])
const { state, selected } = inject('workspace')
const rootId = selected.value.id
const descendants = ref(false)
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
    .sort((a, b) => Date.parse(b.updatedAt || b.createdAt) - Date.parse(a.updatedAt || a.createdAt))
})
</script>

<template>
  <section class="history" aria-label="版本历史" @keydown.esc.stop="emit('close')">
    <header>
      <History :size="16" /><strong>版本历史 · {{ records.length }}</strong>
      <label><input v-model="descendants" type="checkbox" />包含子任务</label>
      <button aria-label="关闭历史" title="返回正文" @click="emit('close')"><X :size="16" /></button>
    </header>
    <div v-if="!records.length" class="empty">
      <Clock3 :size="28" /><strong>还没有版本</strong>
      复制内容或点击「存版本」即可保留快照
    </div>
    <div v-else class="timeline" aria-label="历史时间线" tabindex="0">
      <HistoryVersion v-for="item in records" :key="item.id" :item="item"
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
label { margin-left: auto; cursor: pointer; }
button:hover { background: var(--soft); color: var(--accent); border-radius: 6px; }
.empty { align-items: center; justify-content: center; gap: 10px; color: var(--muted); }
.timeline { overflow: auto; padding: 4px 6px 12px 22px; }
</style>
