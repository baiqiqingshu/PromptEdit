<script setup>
import { computed } from 'vue'
import { FileText, Image as ImageIcon } from 'lucide-vue-next'
import { previewPaths, previewType } from './imagePaths.js'

const props = defineProps({ text: { type: String, default: '' } })
const paths = computed(() => previewPaths(props.text).map(path => ({
  path,
  isImage: previewType(path) === 'image'
})))
</script>

<template>
  <div v-if="paths.length" class="image-links">
    <button
      v-for="{ path, isImage } in paths"
      :key="path"
      type="button"
      :title="`${isImage ? '点击预览图片' : '点击预览文本'}：${path}`"
      :data-preview-path="path"
    >
      <component :is="isImage ? ImageIcon : FileText" :size="14" aria-hidden="true" />
      <span>{{ path.split(/[\\/]/).pop() }}</span>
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
