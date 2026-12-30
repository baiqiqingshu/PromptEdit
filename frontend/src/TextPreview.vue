<script setup>
import { computed } from 'vue'
import { renderPreview } from './textPreviewRender.js'

const props = defineProps({
  text: { type: String, required: true },
  language: { type: String, default: 'plaintext' },
})
const html = computed(() => renderPreview(props.text, props.language))
const documentMode = computed(() => props.language === 'markdown' && html.value !== null)

async function copy(event) {
  const button = event.target.closest('button')
  if (!button || button.disabled) return
  const value = documentMode.value ? button.nextElementSibling.textContent : props.text
  button.disabled = true
  try {
    if (window.runtime?.ClipboardSetText) {
      if (!await window.runtime.ClipboardSetText(value)) throw new Error()
    } else {
      await navigator.clipboard.writeText(value)
    }
    button.textContent = '已复制'
  } catch {
    button.textContent = '复制失败'
  }
  setTimeout(() => {
    button.textContent = '复制'
    button.disabled = false
  }, 1500)
}
</script>

<template>
  <section :key="language" class="text-preview" :class="{ paper: documentMode }" @click="copy">
    <article v-if="documentMode" v-html="html"></article>
    <template v-else>
      <button type="button">复制</button>
      <pre v-if="html === null">{{ text }}</pre>
      <pre v-else v-html="html"></pre>
    </template>
  </section>
</template>

<style scoped>
.text-preview {
  --code-font: var(--user-text-font, Consolas, "Microsoft YaHei UI", monospace);
  width: 100%;
  height: 100%;
  min-width: 0;
  min-height: 0;
  overflow: auto;
  user-select: text;
  text-align: left;
  color: #e1e9f6;
  background: #101a2c;
  font-size: max(14px, var(--body-size));
  line-height: 1.7;
}
.paper {
  --focus: var(--accent);
  background: #fff;
  color: var(--ink);
  font-size: max(15px, var(--body-size));
  overflow-wrap: anywhere;
}
article { max-width: 920px; margin: auto; padding: 28px clamp(16px, 5vw, 60px) 48px; }
article :deep(:first-child) { margin-top: 0; }
article :deep(:is(h1,h2,h3,h4,h5,h6)) { margin: 1.4em 0 .55em; line-height: 1.35; }
article :deep(:is(h1,h2)) { padding-bottom: .3em; border-bottom: 1px solid var(--line); }
article :deep(:is(ul,ol)) { padding-left: 1.6em; }
article :deep(blockquote) {
  margin: 1em 0;
  padding: .75em 1em;
  border-left: 4px solid #82a4fa;
  background: #f3f7ff;
  color: #445772;
}
article :deep(blockquote > :last-child) { margin-bottom: 0; }
article :deep(hr) { border: 0; border-top: 1px solid var(--line); margin: 2em 0; }
article :deep(table) { display: block; overflow-x: auto; border-collapse: collapse; margin: 1em 0; }
article :deep(:is(th,td)) { padding: .4em .85em; border: 1px solid var(--line); }
article :deep(th) { background: var(--soft); }
article :deep(tr:nth-child(even)) { background: #f7f9fc; }
article :deep(:not(pre) > code) {
  padding: .12em .35em;
  border-radius: 4px;
  background: #edf1fa;
  color: #344d97;
  font: .93em var(--code-font);
}
article :deep(.snippet) {
  margin: 1em 0;
  border-radius: 9px;
  background: #101a2c;
  color: #e1e9f6;
  overflow: hidden;
}
.text-preview :deep(button) {
  display: block;
  position: sticky;
  left: calc(100% - 76px);
  width: 66px;
  padding: 4px 0;
  transform: translateY(8px);
  border-radius: 5px;
  font-size: 12px;
  background: #273754;
  color: #d5e4ff;
  user-select: none;
}
.text-preview :deep(button:hover) { background: #385580; }
.text-preview :deep(pre) {
  margin: 0;
  padding: 14px 20px 20px;
  font: max(14px, var(--body-size))/1.65 var(--code-font);
  tab-size: 4;
  white-space: pre;
  overflow-wrap: normal;
}
article :deep(pre) { overflow-x: auto; }
article :deep(pre code) { font: inherit; }
.text-preview :deep(.hljs-comment) { color: #96a9c3; font-style: italic; }
.text-preview :deep(:is(.hljs-keyword,.hljs-selector-tag,.hljs-doctag)) { color: #d4a4ff; }
.text-preview :deep(:is(.hljs-string,.hljs-regexp,.hljs-addition)) { color: #a3dfac; }
.text-preview :deep(:is(.hljs-number,.hljs-literal,.hljs-symbol,.hljs-variable)) { color: #ffbb83; }
.text-preview :deep(:is(.hljs-title,.hljs-section,.hljs-name,.hljs-built_in)) { color: #87c5ff; }
.text-preview :deep(:is(.hljs-attr,.hljs-attribute,.hljs-type,.hljs-meta)) { color: #7de3e3; }
.text-preview :deep(:is(.hljs-deletion,.hljs-selector-class)) { color: #ff98a6; }
</style>
