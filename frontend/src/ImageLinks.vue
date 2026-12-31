<script setup>
import { computed } from 'vue'
import { FileText, Folder, Globe, Image as ImageIcon } from 'lucide-vue-next'
import { linkTargets, previewType, targetAttributes } from './imagePaths.js'

const props = defineProps({ text: { type: String, default: '' } })
const paths = computed(() => linkTargets(props.text).map(item => {
  const { kind, path, name } = item
  const attrs = targetAttributes(item)
  const icon = kind === 'web' ? Globe : kind === 'directory' ? Folder :
    previewType(path) === 'image' ? ImageIcon : FileText
  const label = kind === 'web' ? name || path : path.replace(/[\\/]+$/, '').split(/[\\/]/).pop()
  return { path, icon, label, attrs: { ...attrs, title: `${attrs.title}：${path}` } }
}))
</script>

<template>
  <div v-if="paths.length" class="image-links">
    <button
      v-for="{ path, icon, label, attrs } in paths"
      :key="path"
      type="button"
      v-bind="attrs"
    >
      <component :is="icon" :size="14" aria-hidden="true" />
      <span>{{ label }}</span>
    </button>
  </div>
</template>

<style scoped>
.image-links {
  display: flex;
  flex: none;
  min-width: 0;
  max-width: 100%;
  gap: 6px;
  overflow-x: auto;
}

.image-links button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  flex: none;
  max-width: min(220px, 100%);
  padding: 3px 9px;
  border-radius: 8px;
  background: var(--soft);
  color: var(--accent);
  font-size: 12px;
  white-space: nowrap;
}

.image-links svg { flex: none; }
.image-links span { overflow: hidden; text-overflow: ellipsis; }
.image-links button:hover { background: #dbe6ff; }
.image-links button:hover span { text-decoration: underline; text-underline-offset: 2px; }
.image-links button:focus-visible { outline-offset: -2px; }
</style>
