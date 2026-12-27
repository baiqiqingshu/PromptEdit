<script setup>
import { computed, inject, nextTick, ref } from 'vue'
import { ArrowDown, ArrowUp, Check, ChevronDown, Layers, Settings2 } from 'lucide-vue-next'

defineEmits(['manage'])
const { state, selected, patch } = inject('workspace')
const expanded = ref(null)
const list = ref(null)
const templates = computed(() => state.value.templates)
const ids = computed(() => selected.value?.templateIds ?? [])
const groups = computed(() => {
  const byId = new Map(templates.value.map(item => [item.id, item]))
  return [
    { title: '已选模板', active: true, items: ids.value.map(id => byId.get(id)).filter(Boolean) },
    { title: '可用模板', active: false, items: templates.value.filter(item => !ids.value.includes(item.id)) },
  ]
})

async function toggle(id, event) {
  const focused = document.activeElement === event.target
  const current = ids.value
  patch({ templateIds: current.includes(id) ? current.filter(key => key !== id) : [...current, id] })
  // 跨分组后复选框会重新挂载，键盘操作时跟随原模板。
  await nextTick()
  if (focused && document.activeElement === document.body) {
    list.value?.querySelector(`input[value="${CSS.escape(String(id))}"]`)?.focus()
  }
}

async function move(id, offset, event) {
  const button = event.currentTarget
  const focused = document.activeElement === button
  const next = [...ids.value]
  const index = next.indexOf(id)
  const target = index + offset
  if (index < 0 || target < 0 || target >= next.length) return
  next.splice(target, 0, ...next.splice(index, 1))
  patch({ templateIds: next })
  await nextTick()
  if (focused && button.isConnected && document.activeElement === document.body) {
    const targetButton = button.disabled ? button.parentElement.querySelector('button:enabled') : button
    targetButton?.focus()
  }
}
</script>

<template>
  <aside class="template-panel" aria-label="模板选择">
    <header>
      <Layers :size="18" />
      <h2>提示词模板</h2>
      <span class="count" aria-label="模板总数">{{ templates.length }}</span>
      <button class="manage" @click="$emit('manage')"><Settings2 :size="16" />管理</button>
    </header>
    <div ref="list" class="scroll">
      <section v-for="group in groups" :key="group.title">
        <h3>{{ group.title }} <span>{{ group.items.length }}</span></h3>
        <p v-if="group.active" class="hint">依次插入正文前，模板之间空一行</p>
        <p v-if="!group.items.length" class="empty">
          {{ group.active ? '暂未选择模板' : templates.length ? '所有模板均已选用' : '暂无可用模板' }}
          <button v-if="!group.active && !templates.length" @click="$emit('manage')">创建模板</button>
        </p>
        <article v-for="(item, i) in group.items" :key="item.id" :class="{ active: group.active }">
          <div class="row">
            <label>
              <span v-if="group.active" class="order" aria-hidden="true">{{ String(i + 1).padStart(2, '0') }}</span>
              <span class="name" :title="item.title">{{ item.title }}</span>
              <span class="selection">
                <input type="checkbox" :value="item.id" :aria-label="item.title" :checked="group.active" @change="toggle(item.id, $event)" />
                <span class="box"><Check v-if="group.active" :size="12" :stroke-width="3" /></span>
                <span v-if="group.active">已选用</span>
              </span>
            </label>
            <div v-if="group.active" class="sort">
              <button title="上移" :aria-label="`上移 ${item.title}`" :disabled="!i" @click="move(item.id, -1, $event)">
                <ArrowUp :size="16" />
              </button>
              <button title="下移" :aria-label="`下移 ${item.title}`" :disabled="i === group.items.length - 1" @click="move(item.id, 1, $event)">
                <ArrowDown :size="16" />
              </button>
            </div>
            <button :aria-expanded="expanded === item.id" :aria-label="`查看 ${item.title}`"
              :title="expanded === item.id ? '收起内容' : '查看内容'"
              @click="expanded = expanded === item.id ? null : item.id">
              <ChevronDown :size="16" />
            </button>
          </div>
          <div v-if="expanded === item.id" class="body">{{ item.body || '暂无内容' }}</div>
        </article>
      </section>
    </div>
  </aside>
</template>

<style scoped>
.template-panel {
  flex: 1 0 auto; width: 282px; max-width: 100%; min-height: 0;
  display: flex; flex-direction: column; background: var(--panel); border-left: 1px solid var(--line);
  color: var(--ink); font-size: 13px;
}
header, h3, button, .row, label, .selection, .box, .sort { display: flex; align-items: center; }
header { flex: 0 0 68px; padding: 0 16px; gap: 8px; color: var(--accent); border-bottom: 1px solid var(--line); }
h2, h3, p { margin: 0; }
h2 { color: var(--ink); font-size: 15px; font-weight: 600; }
.count { font-size: 12px; font-weight: 600; background: var(--soft); border-radius: 8px; padding: 1px 7px; }
button { justify-content: center; border-radius: 8px; color: var(--muted); height: 32px; min-width: 32px; }
.manage, .empty button { color: var(--accent); gap: 6px; padding: 0 10px; margin-left: auto; }
.manage { background: var(--paper); border: 1px solid var(--line); box-shadow: var(--shadow); }
button:hover:not(:disabled) { color: var(--accent); background: var(--soft); }
button:disabled { opacity: .32; cursor: default; }
button[aria-expanded=true] svg { transform: rotate(180deg); }
.scroll { flex: 1; overflow: auto; padding: 0 16px 20px; }
section { padding: 20px 0; }
section + section { border-top: 1px solid var(--line); }
h3 { gap: 7px; font-size: 13px; margin-bottom: 8px; }
h3 span { color: var(--muted); font-size: 12px; font-weight: 500; }
.hint, .empty { color: var(--muted); font-size: 12px; }
.hint { margin: -3px 0 12px; }
.empty { padding: 16px 0; text-align: center; border: 1px dashed var(--line); border-radius: 8px; }
.empty button { margin: 4px auto 0; }
article { border: 1px solid transparent; border-radius: 11px; }
article:hover, article:focus-within, article:has(.body) { background: var(--paper); border-color: var(--line); }
article.active { margin-top: 9px; border-color: #d2def9; background: var(--paper); box-shadow: var(--shadow); }
.row { position: relative; padding: 5px 6px 5px 11px; }
label { flex: 1; min-width: 0; gap: 10px; cursor: pointer; min-height: 32px; }
.selection { order: -1; gap: 7px; position: relative; font-size: 12px; color: var(--accent); }
input { position: absolute; opacity: 0; width: 16px; height: 16px; margin: 0; cursor: pointer; }
.box { justify-content: center; width: 16px; height: 16px; border: 1px solid #adbbd2; background: var(--paper); border-radius: 5px; }
label:hover .box { border-color: var(--accent); }
input:focus-visible + .box { outline: 2px solid var(--accent); outline-offset: 2px; }
.active .row { align-items: flex-start; padding-block: 7px 4px; }
.active label { display: grid; grid-template-columns: auto minmax(0, 1fr); grid-template-rows: 32px 32px; gap: 2px 8px; }
.order { padding: 1px 6px; color: var(--accent); background: var(--soft); border-radius: 6px; font: 600 12px/20px 'Segoe UI', sans-serif; }
.active .name { font-weight: 600; font-size: 14px; }
.active .selection { order: 0; grid-column: 1 / -1; }
.active .box { background: var(--accent); border-color: var(--accent); color: white; }
.sort { position: absolute; bottom: 4px; right: 6px; }
.name { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.body { margin-inline: 11px; padding-block: 10px; border-top: 1px solid var(--line); white-space: pre-wrap; overflow-wrap: anywhere; font-size: 12px; line-height: 1.8; user-select: text; }
</style>
