<script setup>
import { onMounted, ref, watch } from 'vue'
import { FileText, Folder, X } from 'lucide-vue-next'

const props = defineProps({ tabs: Array, active: String })
const emit = defineEmits(['select', 'close'])
const strip = ref(null)

function reveal() {
  strip.value?.querySelector('.active')?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
}
onMounted(reveal)
watch(() => props.active, reveal, { flush: 'post' })

function scroll(event) {
  if (event.ctrlKey || Math.abs(event.deltaX) >= Math.abs(event.deltaY)) return
  event.preventDefault()
  strip.value.scrollLeft += event.deltaY * (event.deltaMode ? 24 : 1)
}
</script>

<template>
  <nav aria-label="已打开的任务与专题">
    <div ref="strip" class="strip" @wheel="scroll">
      <div v-for="node in tabs" :key="node.id" class="tab" :class="{ active: node.id === active }"
        @auxclick.middle.prevent="emit('close', node.id)">
        <button class="name" :title="node.title" :aria-current="node.id === active"
          @click="emit('select', node.id)">
          <component :is="node.kind === 'topic' ? Folder : FileText" :size="14" />
          <span>{{ node.title || '未命名' }}</span>
        </button>
        <button class="close" title="关闭标签" :aria-label="`关闭 ${node.title}`"
          @click="emit('close', node.id)"><X :size="13" /></button>
      </div>
    </div>
  </nav>
</template>

<style scoped>
nav {
  display: flex;
  flex: 0 0 var(--tabs-height);
  padding-right: calc(var(--window-controls-width, 0px) + 16px);
  border-bottom: 1px solid var(--line);
  user-select: none;
  --wails-draggable: drag;
}
.strip { display: flex; overflow-x: auto; overflow-y: hidden; --wails-draggable: no-drag; }
.strip::-webkit-scrollbar { height: 4px; }
.strip::-webkit-scrollbar-thumb { border: none; }
.tab, button { display: flex; align-items: center; }
.tab {
  flex: none;
  max-width: 184px;
  padding-right: 5px;
  border-right: 1px solid var(--line);
  color: var(--muted);
  font-size: var(--compact-size);
}
.tab:hover { background: var(--soft); }
.tab.active { color: var(--accent); background: var(--paper); box-shadow: inset 0 2px var(--accent); }
button { outline-offset: -2px; }
.name { min-width: 0; height: 100%; padding: 0 7px 0 11px; gap: 6px; }
svg { flex: none; }
span { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.close { flex: none; justify-content: center; width: 20px; height: 20px; border-radius: 5px; }
.close:hover { color: var(--ink); background: var(--line); }
</style>
