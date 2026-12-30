import { computed, ref } from 'vue'

// 目录中部用于移入，上下边缘用于目录排序。普通模板只能与普通模板排序。
export function templateMoveRequest(event, source, target) {
  const move = { op: 'moveTemplate', id: source.id, parentId: target?.id ?? '' }
  if (target) {
    if (target.id === source.id || target.ancestors.some(a => a.id === source.id)) return null
    const folder = target.kind === 'folder'
    if (folder === (source.kind === 'folder')) {
      const { top, height } = event.currentTarget.getBoundingClientRect()
      const ratio = (event.clientY - top) / height
      if (!folder || ratio < 0.3 || ratio > 0.7) {
        move.parentId = target.parentId || ''
        move[ratio < 0.5 ? 'beforeId' : 'afterId'] = target.id
        return move
      }
    } else if (!folder) return null
  }
  return move.parentId === (source.parentId || '') ? null : move
}

export function appendFolderTemplates(templates, ids, folderId) {
  const selected = new Set(ids)
  const added = []
  for (const { id, ancestors } of templates) {
    if (selected.has(id) || !ancestors.some(a => a.id === folderId)) continue
    selected.add(id)
    added.push(id)
  }
  return added.length ? [...ids, ...added] : ids
}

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
