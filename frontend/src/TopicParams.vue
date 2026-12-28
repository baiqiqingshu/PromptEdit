<script setup>
import { inject, nextTick, ref } from 'vue'
import { Braces, Plus, Trash2 } from 'lucide-vue-next'

const { selected, patch, notify } = inject('workspace')
const name = ref('')
const rows = ref(null)

function save(key, value) {
  patch({ params: { ...selected.value.params, [key]: value } })
}

function remove(key) {
  const params = { ...selected.value.params }
  delete params[key]
  patch({ params })
}

function setName(raw, previous) {
  const key = raw.trim()
  const params = selected.value.params ?? {}
  if (!key || /[{}\r\n]/.test(key)) {
    notify('参数名不能为空或包含大括号、换行')
  } else if (key !== previous && Object.hasOwn(params, key)) {
    notify('本专题已有同名参数')
  } else if (previous === undefined) {
    save(key, '')
    name.value = ''
    nextTick(() => rows.value?.querySelector(`textarea[data-key="${CSS.escape(key)}"]`)?.focus())
  } else if (previous !== key) {
    const next = { ...params, [key]: params[previous] }
    delete next[previous]
    patch({ params: next })
  }
}
</script>

<template>
  <div class="params">
    <h2><Braces :size="18" />专题参数</h2>
    <p>模板中使用 <code v-pre>{{ 参数名 }}</code>。同名参数以最近专题为准，未知参数保留原文。</p>
    <form @submit.prevent="setName(name)">
      <input v-model="name" name="paramName" aria-label="新增参数名" placeholder="参数名" />
      <button :disabled="!name.trim()"><Plus :size="15" />添加参数</button>
    </form>
    <div ref="rows" class="rows">
      <div v-for="(value, key) in selected.params" :key="key" class="param">
        <input :value="key" :aria-label="`参数名 ${key}`" @change="setName($event.target.value, key); $event.target.value = key"
          @keydown.enter="!$event.isComposing && $event.target.blur()" />
        <textarea :value="value" :data-key="key" :aria-label="`参数值 ${key}`" rows="1" placeholder="参数值"
          @input="save(key, $event.target.value)"></textarea>
        <button :aria-label="`删除参数 ${key}`" title="删除参数" @click="remove(key)"><Trash2 :size="15" /></button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.params { min-width: 0; max-height: 330px; display: flex; flex-direction: column; padding: 0 12px 10px; }
h2, form, button { display: flex; align-items: center; gap: 6px; }
h2 { margin: 0; min-height: 40px; border-bottom: 1px solid var(--line); font-size: 15px; }
h2 svg, form button { color: var(--accent); }
p { margin: 10px 0; font-size: 12px; color: var(--muted); }
.rows { overflow: auto; }
.param { display: grid; grid-template-columns: 32% 1fr auto; gap: 6px; align-items: start; margin-top: 7px; }
input, textarea { min-width: 0; min-height: 30px; line-height: 18px; padding: 5px 7px; border: 1px solid var(--line); border-radius: 6px; }
.rows :focus-visible { outline-offset: -2px; }
textarea {
  width: 100%;
  field-sizing: content;
  max-height: 156px;
  resize: vertical;
  font-family: Consolas, "Courier New", var(--user-font, var(--default-font));
}
form input { flex: 1; }
button { color: var(--muted); padding: 0 6px; height: 30px; border-radius: 6px; }
button:hover { background: var(--soft); color: var(--accent); }
</style>
