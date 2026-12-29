<script setup>
import { computed, onMounted, onUnmounted, ref, shallowRef } from 'vue'

const runtime = shallowRef(window.runtime)
const maximised = ref(false)
const toggleLabel = computed(() => maximised.value ? '还原' : '最大化')
let request = 0

async function syncWindow() {
  runtime.value = window.runtime
  const current = ++request
  try {
    const state = await runtime.value?.WindowIsMaximised?.()
    if (current === request && typeof state === 'boolean') maximised.value = state
  } catch {
    // 原生窗口尚未就绪时保留上次状态。
  }
}

async function run(action) {
  try {
    if (window.runtime) await action(window.runtime)
  } catch (error) {
    console.warn('窗口操作失败', error)
  }
}

async function toggle(native) {
  await native.WindowToggleMaximise?.()
  syncWindow()
}

function quit(runtime) {
  // 由原生关闭流程触发 flush-before-close，不能直接调用 App.Quit。
  return runtime.Quit?.()
}

const events = ['load', 'focus', 'resize']
onMounted(() => {
  events.forEach(event => window.addEventListener(event, syncWindow))
  syncWindow()
})
onUnmounted(() => {
  events.forEach(event => window.removeEventListener(event, syncWindow))
})
</script>

<template>
  <div class="window-controls" role="group" aria-label="窗口控制" @mouseenter="syncWindow">
    <button type="button" aria-label="最小化" title="最小化"
      :disabled="!runtime?.WindowMinimise" @click="run(native => native.WindowMinimise?.())">
      <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 8.5h10" /></svg>
    </button>
    <button type="button" :aria-label="toggleLabel" :title="toggleLabel"
      :disabled="!runtime?.WindowToggleMaximise" @click="run(toggle)">
      <svg viewBox="0 0 16 16" aria-hidden="true">
        <path v-if="maximised" d="M5.5 5.5v-2h7v7h-2 M3.5 5.5h7v7h-7z" />
        <path v-else d="M3.5 3.5h9v9h-9z" />
      </svg>
    </button>
    <button type="button" class="close" aria-label="关闭" title="关闭"
      :disabled="!runtime?.Quit" @click="run(quit)">
      <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 3l10 10M13 3L3 13" /></svg>
    </button>
  </div>
</template>

<style scoped>
.window-controls {
  position: fixed;
  top: 0;
  right: 0;
  z-index: 10001;
  display: flex;
  width: 138px;
  height: var(--bar-height);
  user-select: none;
  --wails-draggable: no-drag;
}
button {
  display: grid;
  place-items: center;
  flex: 1;
  cursor: default;
  outline-offset: -2px;
}
button:enabled:hover { background: #18274115; }
button:enabled:active { background: #18274126; }
.close:enabled:hover { color: white; background: #c42b1c; }
.close:enabled:active { background: #a52316; }
svg { width: 16px; height: 16px; fill: none; stroke: currentColor; }
</style>
