<script setup>
import { computed } from 'vue'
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
    >{{ path.split(/[\\/]/).pop() }}</button>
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
  flex: none;
  padding: 2px 8px;
  border-radius: 5px;
  background: var(--soft);
  color: var(--accent);
  font-size: 12px;
  white-space: nowrap;
}

.image-links button:hover { text-decoration: underline; }
.image-links button:focus-visible { outline-offset: -2px; }
</style>
