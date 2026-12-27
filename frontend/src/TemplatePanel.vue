<script setup>
import { computed, inject, ref } from 'vue'
import { ArrowDown, ArrowUp, Check, ChevronDown, Layers, Settings2 } from 'lucide-vue-next'

defineEmits(['manage'])
const { state, selected, patch } = inject('workspace')
const expanded = ref(null)
const templates = computed(() => state.value.templates)
const ids = computed(() => selected.value?.templateIds ?? [])
const groups = computed(() => {
  const byId = new Map(templates.value.map(item => [item.id, item]))
  return [
    { title: '已选模板', active: true, items: ids.value.map(id => byId.get(id)).filter(Boolean) },
    { title: '可用模板', active: false, items: templates.value.filter(item => !ids.value.includes(item.id)) },
  ]
})

function toggle(id) {
  const current = ids.value
  patch({ templateIds: current.includes(id) ? current.filter(key => key !== id) : [...current, id] })
}

function move(id, offset) {
  const next = [...ids.value]
  const index = next.indexOf(id)
  const target = index + offset
  if (index < 0 || target < 0 || target >= next.length) return
  next.splice(target, 0, ...next.splice(index, 1))
  patch({ templateIds: next })
}
</script>

<template>
  <aside class="template-panel" aria-label="模板选择">
    <header>
      <Layers :size="17" />
      <h2>提示词模板</h2>
      <button class="manage" @click="$emit('manage')"><Settings2 :size="15" />管理</button>
    </header>
    <div class="scroll">
      <section v-for="group in groups" :key="group.title">
        <h3>{{ group.title }} <span>{{ group.items.length }}</span></h3>
        <p v-if="group.active" class="hint">按顺序放在正文前，模板之间空一行</p>
        <p v-if="!group.items.length" class="empty">
          {{ group.active ? '暂未选择模板' : templates.length ? '所有模板均已选用' : '暂无可用模板' }}
          <button v-if="!group.active && !templates.length" @click="$emit('manage')">创建模板</button>
        </p>
        <article v-for="(item, i) in group.items" :key="item.id" :class="{ active: group.active }">
          <div class="row">
            <label>
              <input type="checkbox" :checked="group.active" @change="toggle(item.id)" />
              <span class="box"><Check v-if="group.active" :size="12" :stroke-width="3" /></span>
              <span class="name" :title="item.title">{{ item.title }}</span>
            </label>
            <template v-if="group.active">
              <button title="上移" :aria-label="`上移 ${item.title}`" :disabled="!i" @click="move(item.id, -1)">
                <ArrowUp :size="14" />
              </button>
              <button title="下移" :aria-label="`下移 ${item.title}`" :disabled="i === group.items.length - 1" @click="move(item.id, 1)">
                <ArrowDown :size="14" />
              </button>
            </template>
            <button :aria-expanded="expanded === item.id" :aria-label="`查看 ${item.title}`"
              :title="expanded === item.id ? '收起内容' : '查看内容'"
              @click="expanded = expanded === item.id ? null : item.id">
              <ChevronDown :size="15" />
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
  box-sizing: border-box; flex: 0 1 270px; width: 270px; min-width: 204px; min-height: 0;
  display: flex; flex-direction: column; background: var(--panel); border-left: 1px solid var(--line);
  color: var(--ink); font-size: 13px;
}
header, h3, button, .row, label, .box { display: flex; align-items: center; }
header { padding: 16px; gap: 8px; color: var(--accent); border-bottom: 1px solid var(--line); }
h2, h3, p { margin: 0; }
h2 { color: var(--ink); font-size: 15px; font-weight: 600; }
button {
  justify-content: center; border: 0; border-radius: 5px; background: transparent;
  color: var(--muted); font: inherit; padding: 0; cursor: pointer; height: 25px; min-width: 22px;
}
.manage, .empty button { color: var(--accent); font-size: 12px; gap: 5px; padding: 0 6px; margin-left: auto; }
button:hover:not(:disabled) { color: var(--accent); background: var(--soft); }
button:disabled { opacity: .32; cursor: default; }
button[aria-expanded=true] svg { transform: rotate(180deg); }
.scroll { overflow: auto; padding: 0 14px 20px; }
section { padding: 18px 0; }
section + section { border-top: 1px solid var(--line); }
h3 { gap: 7px; font-size: 13px; margin-bottom: 10px; }
h3 span { color: var(--accent); background: var(--soft); border-radius: 10px; padding: 1px 7px; font-size: 11px; }
.hint, .empty { color: var(--muted); font-size: 12px; }
.hint { margin: -3px 0 12px; }
.empty { padding: 16px 0; text-align: center; border: 1px dashed var(--line); border-radius: 8px; }
.empty button { margin: 4px auto 0; }
article { border: 1px solid var(--line); background: white; border-radius: 8px; margin-top: 7px; }
article.active { border-color: color-mix(in srgb, var(--accent) 24%, white); }
.row { padding: 6px 5px 6px 10px; }
label { position: relative; flex: 1; min-width: 0; gap: 8px; cursor: pointer; min-height: 27px; }
input { position: absolute; opacity: 0; width: 15px; height: 15px; margin: 0; cursor: pointer; }
.box { box-sizing: border-box; justify-content: center; width: 15px; height: 15px; flex: none; border: 1px solid #b8c5bf; border-radius: 4px; }
input:focus-visible + .box { outline: 2px solid var(--accent); outline-offset: 2px; }
.active .box { background: var(--accent); border-color: var(--accent); color: white; }
.name { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.body { padding: 10px; border-top: 1px solid var(--line); white-space: pre-wrap; overflow-wrap: anywhere; font-size: 12px; line-height: 1.75; user-select: text; }
@media (max-width: 1150px) {
  .template-panel { flex-basis: 225px; width: 225px; }
  .scroll { padding-inline: 10px; }
}
</style>
