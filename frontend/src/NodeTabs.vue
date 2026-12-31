<script setup>
/*!
 * DawnUI — Underline Tabs (Vue adaptation)
 * Required Notice: Copyright 2026 清晨方白晓 (Fang Baixiao in the morning)
 * PolyForm Noncommercial License 1.0.0 — see repository root /DAWNUI-LICENSE.md
 * https://polyformproject.org/licenses/noncommercial/1.0.0
 * Commercial use requires prior permission from the author.
 */
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { FileText, Folder, X } from 'lucide-vue-next'

const props = defineProps({ tabs: Array, active: String })
const emit = defineEmits(['select', 'close'])
const strip = ref(null)
const track = ref(null)
const line = ref(null)
let observer

// Both edges are relative to the scrolling track, not the viewport.
function align() {
  const tab = track.value.querySelector('.active')
  const bar = line.value
  if (!tab) {
    bar.hidden = true
    return
  }
  tab.scrollIntoView({ block: 'nearest', inline: 'nearest' })
  const label = tab.querySelector('span')
  const width = Math.min(64, Math.max(24, label.offsetWidth))
  const left = label.offsetLeft + (label.offsetWidth - width) / 2
  const right = `calc(100% - ${left + width}px)`
  if (!bar.hidden && bar.style.left === `${left}px` && bar.style.right === right) return
  bar.className = bar.hidden ? '' : left > bar.offsetLeft ? 'forward' : 'backward'
  bar.hidden = false
  bar.style.left = `${left}px`
  bar.style.right = right
}
onMounted(() => {
  observer = new ResizeObserver(align)
  observer.observe(strip.value)
  observer.observe(track.value)
  align()
})
onUnmounted(() => observer.disconnect())
watch([() => props.active, () => JSON.stringify(props.tabs.map(t => [t.id, t.title]))], align, { flush: 'post' })

function scroll(event) {
  if (event.ctrlKey || Math.abs(event.deltaX) >= Math.abs(event.deltaY)) return
  event.preventDefault()
  strip.value.scrollLeft += event.deltaY * (event.deltaMode ? 24 : 1)
}

const menu = ref(null)
const target = ref(null)
const actions = computed(() => {
  const index = props.tabs.findIndex(t => t.id === target.value)
  const last = props.tabs.length - 1
  return [
    ['single', '关闭当前标签'],
    ['others', '关闭其他标签', !last],
    ['left', '关闭左侧标签', index <= 0],
    ['right', '关闭右侧标签', index >= last],
    ['all', '关闭全部标签']
  ]
})

function dismiss(restore = false) {
  if (restore) track.value.querySelector('.target .name')?.focus({ preventScroll: true })
  target.value = null
}

async function openMenu(event, id) {
  const rect = event.currentTarget.getBoundingClientRect()
  const keyboard = event.type === 'keydown' || (!event.clientX && !event.clientY)
  target.value = id
  await nextTick()
  const el = menu.value
  if (!el) return
  const x = keyboard ? rect.left : event.clientX
  const y = keyboard ? rect.bottom : event.clientY
  el.style.left = `${Math.max(6, Math.min(x, innerWidth - el.offsetWidth - 6))}px`
  el.style.top = `${Math.max(40, Math.min(y, innerHeight - el.offsetHeight - 6))}px`
  el.querySelector('button').focus()
}

function menuKey(event) {
  if (event.key === 'Escape' || event.key === 'Tab') {
    if (event.key === 'Escape') event.preventDefault()
    return dismiss(true)
  }
  const items = [...menu.value.querySelectorAll('button:enabled')]
  const i = items.indexOf(document.activeElement)
  const next = { ArrowDown: i + 1, ArrowUp: i - 1, Home: 0, End: -1 }[event.key]
  if (next == null) return
  event.preventDefault()
  items[(next + items.length) % items.length].focus()
}

function closeFromMenu(scope) {
  emit('close', target.value, scope)
  dismiss(true)
}

watch(target, (id, _, cleanup) => {
  if (id == null) return
  const outside = e => { if (!menu.value?.contains(e.target)) dismiss() }
  const hide = () => dismiss()
  document.addEventListener('pointerdown', outside, true)
  window.addEventListener('blur', hide)
  window.addEventListener('resize', hide)
  cleanup(() => {
    document.removeEventListener('pointerdown', outside, true)
    window.removeEventListener('blur', hide)
    window.removeEventListener('resize', hide)
  })
})

watch(() => props.tabs.map(t => t.id), ids => {
  if (target.value != null && !ids.includes(target.value)) dismiss(true)
  const focused = track.value?.contains(document.activeElement)
  if (focused) nextTick(() => {
    if (document.activeElement === document.body) track.value?.querySelector('.active .name')?.focus()
  })
})
</script>

<template>
  <nav aria-label="已打开的任务与专题">
    <div ref="strip" class="strip" @wheel="scroll" @scroll="dismiss()">
      <div ref="track" class="track">
        <div v-for="node in tabs" :key="node.id" class="tab"
          :class="{ active: node.id === active, target: node.id === target }"
          @contextmenu.stop.prevent="openMenu($event, node.id)"
          @keydown.shift.f10.stop.prevent="openMenu($event, node.id)"
          @keydown.context-menu.stop.prevent="openMenu($event, node.id)"
          @mousedown.middle.prevent @auxclick.middle.prevent="emit('close', node.id, 'single')">
          <button class="name" :title="node.title" :aria-current="node.id === active"
            aria-haspopup="menu" :aria-expanded="node.id === target" @click="emit('select', node.id)">
            <component :is="node.kind === 'topic' ? Folder : FileText" :size="15" />
            <span>{{ node.title || '未命名' }}</span>
          </button>
          <button class="close" title="关闭标签" :aria-label="`关闭 ${node.title}`"
            @click="emit('close', node.id, 'single')"><X :size="13" /></button>
        </div>
        <i ref="line" hidden aria-hidden="true"></i>
      </div>
    </div>
    <div v-if="target != null" ref="menu" class="menu" role="menu" aria-label="标签操作"
      @keydown.stop="menuKey" @mousedown.prevent @contextmenu.prevent>
      <button v-for="[scope, label, disabled] in actions" :key="scope" role="menuitem"
        tabindex="-1" :disabled="disabled" @click="closeFromMenu(scope)">{{ label }}</button>
    </div>
  </nav>
</template>

<style scoped>
nav {
  display: flex;
  flex: 0 0 var(--tabs-height);
  padding-right: calc(var(--window-controls-width, 0px) + 24px);
  background: #fafcff;
  border-bottom: 1px solid var(--line);
  user-select: none;
  --wails-draggable: drag;
}
.strip { min-width: 0; overflow: auto hidden; scrollbar-width: none; --wails-draggable: no-drag; }
.strip::-webkit-scrollbar { display: none; }
.track { position: relative; display: flex; width: max-content; height: 100%; padding: 4px 6px; gap: 3px; }
.tab, button { display: flex; align-items: center; }
.tab {
  flex: none;
  max-width: 184px;
  padding-right: 5px;
  border-radius: 7px;
  color: var(--muted);
  font-size: var(--compact-size);
}
.tab:hover, .tab.target { background: var(--panel); color: var(--ink); }
.tab.active { color: #1c429d; background: var(--soft); }
.active .name { font-weight: 600; }
.active .name svg { color: var(--accent); }
button { outline-offset: -2px; }
.name { min-width: 0; height: 100%; padding: 0 7px 0 11px; gap: 6px; }
svg { flex: none; }
span { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.close {
  flex: none; justify-content: center; width: 20px; height: 20px; border-radius: 5px;
  opacity: 0; pointer-events: none;
}
.tab:is(:hover, :focus-within) .close { opacity: .8; pointer-events: auto; }
.close:hover { color: var(--ink); background: #18274116; }
i { position: absolute; bottom: 0; height: 3px; background: var(--accent); border-radius: 3px; }
@media (prefers-reduced-motion: no-preference) {
  .tab, .close { transition: background-color .14s, color .14s, opacity .14s; }
  i { --lead: .25s cubic-bezier(.5,0,.2,1); --trail: .46s cubic-bezier(.34,1.2,.64,1) .06s; }
  .forward { transition: right var(--lead), left var(--trail); }
  .backward { transition: left var(--lead), right var(--trail); }
}
.menu {
  position: fixed; z-index: 9000; --wails-draggable: no-drag;
  width: min(156px, 100vw - 12px); max-height: calc(100vh - 46px); overflow: auto;
  padding: 5px; background: var(--paper); border: 1px solid var(--line);
  border-radius: 10px; box-shadow: 0 8px 26px #18274122;
}
.menu button { width: 100%; padding: 7px 11px; border-radius: 5px; }
.menu button:enabled:is(:hover, :focus-visible) { background: var(--soft); color: var(--accent); }
.menu button:disabled { opacity: .4; }
</style>
