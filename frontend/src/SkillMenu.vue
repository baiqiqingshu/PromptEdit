<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

const props = defineProps({ context: { type: Function, required: true } })
const skills = ref([])
const token = ref(null)
const active = ref(0)
const menu = ref(null)
const position = ref({})
let timer

const matches = computed(() => {
  if (!token.value) return []
  const query = token.value.text.slice(1).toLowerCase()
  return skills.value.filter(({ name, description }) =>
    name.toLowerCase().includes(query) || description?.toLowerCase().includes(query))
})

function read() {
  const cursor = props.context()
  if (!cursor) return
  // A standalone slash only: not a URL, drive, UNC or nested path segment.
  const text = cursor.before.match(/(?:^|\s)(\/[\p{L}\p{M}\p{N}_-]*)$/u)?.[1]
  if (!text || /^[\p{L}\p{M}\p{N}_./\\:-]/u.test(cursor.after)) return
  return { ...cursor, text }
}

function close() {
  clearTimeout(timer)
  timer = undefined
  token.value = null
}

function refresh() {
  close()
  active.value = 0
  token.value = read()
}

function input(event) {
  close()
  if (event.isComposing || event.inputType === 'insertFromPaste' || event.inputType === 'insertFromDrop') return
  // Wait for ProseMirror to consume the DOM mutation, including IME commit.
  timer = setTimeout(refresh, 0)
}

function validate() {
  if (!token.value) return
  const cursor = read()
  if (!cursor || cursor.end !== token.value.end || cursor.text !== token.value.text) {
    close()
    return
  }
  return cursor
}

function place(event) {
  if (!menu.value || (event?.type === 'scroll' && menu.value.contains(event.target))) return
  const cursor = validate()
  if (!cursor) return
  const caret = cursor.rect()
  const bounds = cursor.container.getBoundingClientRect()
  if (caret.bottom < Math.max(0, bounds.top) || caret.top > Math.min(innerHeight, bounds.bottom)) return close()
  const above = innerHeight - caret.bottom < 245 && caret.top > innerHeight - caret.bottom
  position.value = {
    left: `${Math.max(8, Math.min(caret.left, innerWidth - menu.value.offsetWidth - 8))}px`,
    top: above ? 'auto' : `${caret.bottom + 4}px`,
    bottom: above ? `${innerHeight - caret.top + 4}px` : 'auto',
    maxHeight: `${Math.min(240, (above ? caret.top : innerHeight - caret.bottom) - 12)}px`
  }
}
watch(matches, () => nextTick(() => {
  if (menu.value) menu.value.scrollTop = 0
  place()
}))

function choose(skill) {
  const cursor = validate()
  close()
  if (cursor) cursor.replace(cursor.end - cursor.text.length, `/${skill.name} `)
}

function keydown(event) {
  if (event.isComposing || event.keyCode === 229 ||
      event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) return
  if (event.key === 'Tab' && timer !== undefined) refresh()
  if (!token.value) return
  const count = matches.value.length
  const confirm = event.key === 'Enter' || event.key === 'Tab'
  if (!confirm && !['ArrowDown', 'ArrowUp', 'Escape'].includes(event.key)) return
  if (!count && event.key !== 'Escape') return
  if (!validate()) return
  event.preventDefault()
  event.stopPropagation()
  if (event.key === 'Escape') return close()
  if (confirm) return choose(matches.value[active.value])
  active.value = (active.value + (event.key === 'ArrowDown' ? 1 : -1) + count) % count
  nextTick(() => menu.value?.children[active.value]?.scrollIntoView({ block: 'nearest' }))
}
defineExpose({ input, close, keydown })

onMounted(async () => {
  document.addEventListener('selectionchange', validate)
  window.addEventListener('scroll', place, true)
  window.addEventListener('resize', place)
  try {
    skills.value = (await window.go.main.App.ListSkills()) || []
  } catch {
    // Skill discovery is optional; never block normal typing.
  }
})
onBeforeUnmount(() => {
  close()
  document.removeEventListener('selectionchange', validate)
  window.removeEventListener('scroll', place, true)
  window.removeEventListener('resize', place)
})
</script>

<template>
  <Teleport to="body">
    <div v-if="matches.length" ref="menu" class="skills" role="listbox" aria-label="本地 Skill"
      :style="position" @mousedown.prevent>
      <button v-for="(skill, i) in matches" :key="skill.path" type="button" tabindex="-1"
        role="option" :aria-selected="active === i" :title="skill.path"
        @mousemove="active = i" @click="choose(skill)">
        <strong>/{{ skill.name }}</strong><small>{{ skill.source }}</small>
        <span v-if="skill.description">{{ skill.description }}</span>
      </button>
    </div>
  </Teleport>
</template>

<style scoped>
.skills {
  position: fixed; z-index: 100; width: min(360px, 100vw - 16px); overflow: auto;
  padding: 4px; background: var(--paper); border: 1px solid var(--line);
  border-radius: 9px; box-shadow: 0 6px 24px #20335426;
}
button { display: block; width: 100%; padding: 6px 9px; text-align: left; border-radius: 6px; overflow-wrap: anywhere; }
button[aria-selected=true] { background: var(--soft); color: var(--accent); }
small { margin-left: 8px; color: var(--muted); }
span { display: block; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; color: var(--muted); font-size: 12px; }
</style>
