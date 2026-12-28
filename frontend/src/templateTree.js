import { computed, ref } from 'vue'

export function useTemplateTree(templates) {
  const collapsed = ref(new Set())
  const rows = computed(() => {
    const children = new Map()
    for (const item of templates.value) {
      const key = item.parentId || ''
      if (!children.has(key)) children.set(key, [])
      children.get(key).push(item)
    }
    const result = []
    function visit(parentId, ancestors) {
      const items = children.get(parentId) || []
      for (const item of items) {
        if (item.kind !== 'folder') continue
        result.push({ ...item, ancestors })
        visit(item.id, [...ancestors, item])
      }
      for (const item of items) {
        if (item.kind !== 'folder') result.push({ ...item, ancestors })
      }
    }
    visit('', [])
    return result
  })
  const visible = computed(() => rows.value.filter(item => !item.ancestors.some(a => collapsed.value.has(a.id))))
  function toggleFolder(id) {
    if (!collapsed.value.delete(id)) collapsed.value.add(id)
  }
  function reveal(id) {
    const row = rows.value.find(item => item.id === id)
    row?.ancestors.forEach(a => collapsed.value.delete(a.id))
  }
  function path(item) {
    return [...item.ancestors, item].map(a => a.title).join(' / ')
  }
  return { rows, visible, collapsed, toggleFolder, reveal, path }
}
