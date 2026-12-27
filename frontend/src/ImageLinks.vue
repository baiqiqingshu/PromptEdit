<script setup>
import { computed } from 'vue'
import { Image as ImageIcon } from 'lucide-vue-next'
import { imagePaths } from './imagePaths.js'

const props = defineProps({ text: { type: String, default: '' } })
const paths = computed(() => imagePaths(props.text))
</script>

<template>
  <div v-if="paths.length" class="image-links">
    <button
      v-for="path in paths"
      :key="path"
      type="button"
      :title="path"
      :data-image-path="path"
    >
      <ImageIcon :size="14" aria-hidden="true" />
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
