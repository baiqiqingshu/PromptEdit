<script setup>
import { computed, inject, nextTick, ref } from 'vue'
import { Braces, Plus, Trash2 } from 'lucide-vue-next'
import { inheritedParams } from './topicTemplates.js'

const { state, selected, patch } = inject('workspace')
const isTask = computed(() => selected.value.kind === 'task')
const label = computed(() => isTask.value ? '属性' : '参数')
const inherited = computed(() => inheritedParams(state.value.nodes, selected.value))
const inheritedRows = computed(() => {
  if (!isTask.value) return []
  const local = selected.value.params ?? {}
  return [...inherited.value].filter(([key]) => !Object.hasOwn(local, key))
})
const name = ref('')
const error = ref('')
const rows = ref(null)

function save(key, value) {
  patch({ params: { ...selected.value.params, [key]: value } })
  error.value = ''
}

function add(key, value) {
  save(key, value)
  nextTick(() => rows.value?.querySelector(`textarea[data-key="${CSS.escape(key)}"]`)?.focus())
}

function remove(key) {
  const params = { ...selected.value.params }
  delete params[key]
  patch({ params })
  error.value = ''
}

function setName(raw, previous) {
  const key = raw.trim()
  const params = selected.value.params ?? {}
  if (!key || /[{}\r\n]/.test(key)) {
    error.value = `${label.value}名不能为空或包含大括号、换行`
  } else if (key !== previous && Object.hasOwn(params, key)) {
    error.value = isTask.value ? '本任务已有同名属性' : '本专题已有同名参数'
  } else if (previous === undefined) {
    add(key, '')
    name.value = ''
  } else {
    error.value = ''
    if (previous === key) return
    const next = { ...params, [key]: params[previous] }
    delete next[previous]
    patch({ params: next })
  }
}
</script>

<template>
  <div class="params">
    <h2><Braces :size="18" />{{ isTask ? '任务属性' : '专题参数' }}</h2>
    <p v-if="isTask">模板及正文中可使用 <code v-pre>{{ 属性名 }}</code>。本级空值也会覆盖继承值，删除本级属性后恢复继承值。</p>
    <p v-else>模板及正文中可使用 <code v-pre>{{ 参数名 }}</code>。同名时优先使用任务属性，再沿父链就近查找。未知参数保留原文。</p>
    <form @submit.prevent="setName(name)">
      <input v-model="name" name="paramName" :aria-label="`新增${label}名`" :placeholder="`${label}名`" />
      <button :disabled="!name.trim()"><Plus :size="15" />添加{{ label }}</button>
    </form>
    <p v-if="error" role="alert">{{ error }}</p>
    <div ref="rows" class="rows">
      <div v-for="(value, key) in selected.params" :key="key" class="param">
        <div class="key">
          <input :value="key" :aria-label="`${label}名 ${key}`" @change="setName($event.target.value, key); $event.target.value = key"
            @keydown.enter="!$event.isComposing && $event.target.blur()" />
          <small v-if="inherited.has(key)">本级覆盖</small>
        </div>
        <textarea :value="value" :data-key="key" :aria-label="`${label}值 ${key}`" rows="1" :placeholder="`${label}值`"
          @input="save(key, $event.target.value)"></textarea>
        <button type="button" :aria-label="`删除${label} ${key}`" :title="`删除${label}`" @click="remove(key)"><Trash2 :size="15" /></button>
      </div>
      <div v-for="[key, value] in inheritedRows" :key="key" class="param inherited">
        <span><small>继承</small> {{ key }}</span>
        <textarea readonly :value="value" :aria-label="`继承属性值 ${key}`" rows="1" placeholder="空值"></textarea>
        <button type="button" :aria-label="`覆盖继承属性 ${key}`" title="复制原值到本级" @click="add(key, value)">覆盖</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.params { min-width: 0; min-height: 0; max-height: 330px; display: flex; flex-direction: column; padding: 0 12px 10px; }
h2, form, button { display: flex; align-items: center; gap: 6px; }
h2 { margin: 0; min-height: 40px; border-bottom: 1px solid var(--line); font-size: 15px; }
h2 svg, form button { color: var(--accent); }
p { margin: 10px 0; font-size: 12px; color: var(--muted); }
p[role="alert"] { margin: 6px 0 0; color: var(--danger, #c33); }
.rows { overflow: auto; }
.param { display: grid; grid-template-columns: 32% minmax(0, 1fr) auto; gap: 6px; align-items: start; margin-top: 7px; }
.key input { width: 100%; }
small { color: var(--accent); font-size: 11px; }
.inherited span { padding: 5px 0; overflow-wrap: anywhere; }
.inherited, textarea[readonly] { color: var(--muted); }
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
