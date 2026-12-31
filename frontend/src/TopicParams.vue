<script setup>
import { computed, inject, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { Braces, ExternalLink, FolderOpen, Plus, Trash2 } from 'lucide-vue-next'
import { inheritedParams } from './topicTemplates.js'

const { state, selected, patch } = inject('workspace')
const isTask = computed(() => selected.value.kind === 'task')
const label = computed(() => isTask.value ? '属性' : '参数')
const inherited = computed(() => inheritedParams(state.value.nodes, selected.value))
const localRows = computed(() => Object.entries(selected.value.params ?? {}).filter(([key]) => key !== 'path'))
const hasPath = computed(() => Object.hasOwn(selected.value.params ?? {}, 'path'))
const effectivePath = computed(() => {
  const path = hasPath.value ? selected.value.params.path : inherited.value.get('path')
  return (path ?? '').trim()
})
const pathHint = computed(() => {
  if (hasPath.value) return '本级空值'
  if (inherited.value.has('path')) return `继承：${inherited.value.get('path') || '空值'}`
  return '输入或选择目录'
})
const inheritedRows = computed(() => {
  if (!isTask.value) return []
  const local = selected.value.params ?? {}
  return [...inherited.value].filter(([key]) => key !== 'path' && !Object.hasOwn(local, key))
})
const name = ref('')
const error = ref('')
const rows = ref(null)
const picking = ref(false)
let pickerVersion = 0

function invalidatePicker() {
  pickerVersion++
  picking.value = false
}

watch(() => selected.value?.id, invalidatePicker, { flush: 'sync' })
onBeforeUnmount(invalidatePicker)

async function pickPath() {
  const version = ++pickerVersion
  picking.value = true
  try {
    const path = await window.go.main.App.PickProjectDirectory()
    if (version === pickerVersion && path) save('path', path)
  } catch (err) {
    if (version === pickerVersion) error.value = `选择项目目录失败：${err}`
  } finally {
    if (version === pickerVersion) picking.value = false
  }
}

async function openPath() {
  const dir = effectivePath.value
  if (!dir || picking.value) return
  const version = pickerVersion
  error.value = ''
  try {
    await window.go.main.App.OpenDirectory(dir)
  } catch (err) {
    if (version === pickerVersion && dir === effectivePath.value) error.value = `打开项目目录失败：${err}`
  }
}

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
  } else if (key === 'path' || previous === 'path') {
    error.value = 'path 是固定的项目路径，请在首行设置'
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
    <div class="project-path">
      <div class="path-heading">
        <strong>项目路径 path</strong>
        <code v-pre>{{path}}</code>
        <button type="button" :disabled="!hasPath || picking" @click="remove('path')">
          {{ inherited.has('path') ? '恢复继承' : '重置' }}
        </button>
      </div>
      <div class="path-input">
        <input :value="selected.params?.path ?? ''" aria-label="项目路径 path" :readonly="picking"
          :placeholder="pathHint" :title="selected.params?.path || pathHint" @input="save('path', $event.target.value)" />
        <button type="button" aria-label="选择项目目录" title="选择项目目录" :disabled="picking" @click="pickPath">
          <FolderOpen :size="16" />
        </button>
        <button type="button" aria-label="打开项目目录" :title="effectivePath ? `打开项目目录：${effectivePath}` : '未设置项目路径'"
          :disabled="!effectivePath || picking" @click="openPath">
          <ExternalLink :size="16" />
        </button>
      </div>
    </div>
    <form @submit.prevent="setName(name)">
      <input v-model="name" name="paramName" :aria-label="`新增${label}名`" :placeholder="`${label}名`" />
      <button :disabled="!name.trim()"><Plus :size="15" />添加{{ label }}</button>
    </form>
    <p v-if="error" role="alert">{{ error }}</p>
    <div ref="rows" class="rows">
      <div v-for="[key, value] in localRows" :key="key" class="param">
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
.project-path { margin-bottom: 8px; font-size: 12px; }
.path-heading, .path-input { display: flex; align-items: center; gap: 6px; }
.path-heading button { margin-left: auto; height: 24px; }
.path-input input { flex: 1; }
.project-path button:disabled { opacity: .5; cursor: default; }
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
