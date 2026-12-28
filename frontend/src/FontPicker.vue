<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref } from 'vue'
import { ChevronDown, Type } from 'lucide-vue-next'

const font = defineModel({ type: String, required: true })
const families = ref(['微软雅黑', 'Microsoft YaHei UI', '宋体', '黑体', '楷体', '等线', 'PingFang SC',
  'Noto Sans CJK SC', 'Segoe UI', 'Arial', 'Consolas'])
const canListFonts = typeof window.queryLocalFonts === 'function'
const listing = ref(false)
const hint = ref('可搜索或输入已安装的字体名称，未安装时使用默认字体。')
const picker = ref(null)
const input = ref(null)
const list = ref(null)
const open = ref(false)
const query = ref('')
const active = ref(-1)
let previousFont = font.value
const matches = computed(() => families.value.filter(name => name.toLowerCase().includes(query.value)))

function showAll() {
  if (!open.value) previousFont = font.value
  query.value = ''
  active.value = -1
  open.value = true
  input.value.focus()
  input.value.select()
  nextTick(() => list.value?.scrollIntoView({ block: 'nearest' }))
}

function search(event) {
  query.value = event.target.value.trim().toLowerCase()
  active.value = -1
  open.value = true
}

function choose(name) {
  font.value = name
  open.value = false
}

function navigate(event) {
  if (event.isComposing) return
  if (event.key === 'Tab') {
    open.value = false
    return
  }
  if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    event.preventDefault()
    if (!open.value) showAll()
    const count = matches.value.length
    if (!count) return
    const down = event.key === 'ArrowDown'
    active.value = down ? (active.value + 1) % count : active.value <= 0 ? count - 1 : active.value - 1
    nextTick(() => list.value?.children[active.value]?.scrollIntoView({ block: 'nearest' }))
  } else if (open.value && (event.key === 'Enter' || event.key === 'Escape')) {
    event.preventDefault()
    event.stopPropagation()
    if (event.key === 'Escape') choose(previousFont)
    else if (active.value >= 0) choose(matches.value[active.value])
    else open.value = false
  }
}

function outside(event) {
  if (!picker.value.contains(event.target)) open.value = false
}
onMounted(() => document.addEventListener('click', outside, true))
onUnmounted(() => document.removeEventListener('click', outside, true))

async function listFonts() {
  listing.value = true
  try {
    const local = await window.queryLocalFonts()
    const names = [...new Set(local.map(item => item.family))].sort((a, b) => a.localeCompare(b, 'zh-CN'))
    if (names.length) families.value = names
    hint.value = `已读取 ${names.length} 种系统字体，可搜索或手动输入。`
    if (input.value) showAll()
  } catch {
    hint.value = '无法读取字体列表，请手动输入系统字体名称。'
  } finally {
    listing.value = false
  }
}
</script>

<template>
  <div ref="picker">
    <div class="row">
      <h2><Type :size="17" /><label for="font">系统字体</label></h2>
      <div class="field">
        <input id="font" ref="input" v-model.trim="font" placeholder="默认字体" maxlength="128"
          role="combobox" autocomplete="off" aria-autocomplete="list" aria-controls="font-list"
          :aria-expanded="open" :aria-activedescendant="open && active >= 0 ? `family-${active}` : undefined"
          @focus="previousFont = font" @beforeinput="!open && (previousFont = font)"
          @click="!open && showAll()" @input="search" @keydown="navigate" />
        <button aria-label="展开或收起字体列表" tabindex="-1" @mousedown.prevent
          @click="open ? open = false : showAll()"><ChevronDown :size="16" /></button>
      </div>
      <button v-if="canListFonts" :disabled="listing" @click="listFonts">{{ listing ? '读取中…' : '读取系统字体' }}</button>
      <button :disabled="!font" @click="choose('')">恢复默认</button>
    </div>
    <div v-if="open" id="font-list" ref="list" role="listbox" aria-label="系统字体">
      <div v-for="(name, index) in matches" :id="`family-${index}`" :key="name" role="option"
        :aria-selected="font === name" :class="{ active: index === active }"
        @mousedown.prevent @click="choose(name)">{{ name }}</div>
      <div v-if="!matches.length">无匹配字体，可直接使用输入的名称。</div>
    </div>
    <p aria-live="polite">{{ hint }}</p>
  </div>
</template>

<style scoped>
.row, h2, button { display: flex; align-items: center; gap: 7px; }
.row { flex-wrap: wrap; }
h2 { margin: 0; font-size: 14px; font-weight: 600; }
h2 svg { color: var(--accent); }
.field { position: relative; flex: 1; min-width: 140px; }
input, button, #font-list { border: 1px solid var(--line); border-radius: 7px; }
input, button { height: 29px; padding: 0 9px; }
input { width: 100%; padding-right: 32px; }
.field button { position: absolute; right: 0; top: 0; border: 0; }
#font-list { margin-top: 6px; max-height: min(240px, 40vh); overflow: auto; overscroll-behavior: contain; }
#font-list > div { padding: 5px 9px; overflow-wrap: anywhere; }
[role=option] { cursor: pointer; }
[aria-selected=true] { font-weight: 600; color: var(--accent); }
button:enabled:hover, [role=option]:hover, .active { background: var(--soft); color: var(--accent); }
p { color: var(--muted); margin: 6px 0 0; }
</style>
