<script setup>
import { onBeforeUnmount, ref } from 'vue'

const props = defineProps({
  top: Number,
  right: Number,
  modelValue: Number,
  max: Number,
  lineAtY: Function,
  scroller: Function
})
const emit = defineEmits(['update:modelValue'])
const active = ref(false)
let drag
let frame = 0

function setLines(value) {
  if (!Number.isFinite(value)) return
  const next = Math.max(0, Math.min(props.max, Math.round(value)))
  if (next !== props.modelValue) emit('update:modelValue', next)
}

function start(event) {
  if (drag || !event.isPrimary || event.button !== 0) return
  event.preventDefault()
  const { currentTarget: el, pointerId: id, clientY: y } = event
  el.setPointerCapture(id)
  drag = { el, id, startY: y, y, initial: props.modelValue, moved: false }
  active.value = true
  window.addEventListener('blur', cancel)
  window.addEventListener('keydown', escape, true)
}

function move(event) {
  if (event.pointerId !== drag?.id) return
  drag.y = event.clientY
  // A stationary press (including a double-click) must not scroll a pinned handle.
  if (!drag.moved && Math.abs(drag.y - drag.startY) < 3) return
  drag.moved = true
  if (!frame) frame = requestAnimationFrame(update)
}

function update() {
  frame = 0
  const { y } = drag
  const scroll = props.scroller()
  if (!scroll) return
  const rect = scroll.getBoundingClientRect()
  const edge = Math.min(32, rect.height / 4)
  const distance = y - Math.max(rect.top + edge, Math.min(y, rect.bottom - edge))
  if (distance) {
    const before = scroll.scrollTop
    scroll.scrollTop += Math.sign(distance) * Math.min(18, Math.ceil(Math.abs(distance) / 2))
    if (scroll.scrollTop !== before) frame = requestAnimationFrame(update)
  }
  setLines(props.lineAtY(y))
}

function stop() {
  if (!drag) return
  const { el, id } = drag
  drag = null
  active.value = false
  cancelAnimationFrame(frame)
  frame = 0
  window.removeEventListener('blur', cancel)
  window.removeEventListener('keydown', escape, true)
  if (el.hasPointerCapture(id)) el.releasePointerCapture(id)
}

function finish(event) {
  if (event.pointerId !== drag?.id) return
  if (drag.moved) setLines(props.lineAtY(event.clientY))
  stop()
}

function cancel(event) {
  if (!drag || (event.pointerId != null && event.pointerId !== drag.id)) return
  const { moved, initial } = drag
  stop()
  if (moved) setLines(initial)
}

function escape(event) {
  if (event.key !== 'Escape') return
  event.preventDefault()
  event.stopPropagation()
  cancel(event)
}

function keydown(event) {
  let next = props.modelValue
  switch (event.key) {
    case 'ArrowLeft': case 'ArrowUp': next--; break
    case 'ArrowRight': case 'ArrowDown': next++; break
    case 'Home': next = 0; break
    case 'End': next = props.max; break
    default: return
  }
  event.preventDefault()
  event.stopPropagation()
  setLines(next)
}

onBeforeUnmount(stop)
</script>

<template>
  <div
    class="keep-handle" :class="{ active }"
    :style="{
      top: `clamp(12px, ${top}px, calc(100% - 12px))`,
      right: `${right}px`,
      '--tip-offset': `${Math.max(7, Math.min(12, top)) - 12}px`
    }"
    role="slider" tabindex="0" aria-label="不清空线保留行数" aria-orientation="vertical"
    aria-valuemin="0" :aria-valuemax="max" :aria-valuenow="modelValue"
    :aria-valuetext="`保留 ${modelValue} 行`"
    @pointerdown.stop="start" @pointermove="move" @pointerup.stop="finish"
    @pointercancel="cancel" @lostpointercapture="cancel"
    @mousedown.stop.prevent @click.stop @dblclick.stop.prevent="setLines(0)" @keydown="keydown"
  >
    <span aria-hidden="true">保留 {{ modelValue }} 行</span>
  </div>
  <div
    class="keep-line" :class="{ visible: modelValue > 0 }" aria-hidden="true"
    :style="{ top: `${top}px`, right: `${right}px` }"
  ></div>
</template>

<style scoped>
.keep-line {
  position: absolute; left: 0; pointer-events: none;
  border-top: 1px dashed var(--accent); opacity: .65; visibility: hidden;
}
.keep-line.visible,
.keep-handle:is(:hover, :focus, .active) + .keep-line {
  visibility: visible;
}
.keep-handle {
  position: absolute; z-index: 1; transform: translateY(-50%);
  width: 18px; height: 24px; cursor: ns-resize; touch-action: none;
  user-select: none; outline-offset: -2px; border-radius: 4px;
}
.keep-handle::before {
  content: ""; position: absolute; right: 1px; top: calc(5px + var(--tip-offset));
  border-block: 7px solid transparent; border-right: 10px solid var(--accent);
  transform-origin: right; transform: scale(.65); opacity: .55;
  transition: transform .15s, opacity .15s;
}
.keep-handle span {
  position: absolute; right: 16px; top: 1px; padding: 0 7px;
  font: 12px/22px var(--default-font); white-space: nowrap;
  color: white; background: var(--accent); border-radius: 5px;
  pointer-events: none; opacity: 0; transform: translateX(4px);
  transition: transform .15s, opacity .15s;
}
.keep-handle:is(:hover, :focus-visible, .active)::before,
.keep-handle:is(:hover, :focus-visible, .active) span {
  transform: none; opacity: 1;
}
</style>
