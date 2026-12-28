// 任务可以出现在祖先链中，但不能向下传递模板或参数。
function* topics(nodes, node) {
  const byId = new Map(nodes.map(item => [item.id, item]))
  while (node) {
    byId.delete(node.id)
    if (node.kind === 'topic') yield node
    node = byId.get(node.parentId)
  }
}

export function templateSource(nodes, node) {
  if (node?.kind === 'task' && (node.templateOverride || node.templateIds?.length)) return node
  for (const topic of topics(nodes, node)) {
    if (topic.templateIds?.length) return topic
  }
  return null
}

export function effectiveIds(nodes, node) {
  return templateSource(nodes, node)?.templateIds ?? []
}

export function effectiveParams(nodes, node) {
  const params = new Map()
  for (const topic of topics(nodes, node)) {
    for (const [name, value] of Object.entries(topic.params ?? {})) {
      const key = name.trim()
      if (!params.has(key)) params.set(key, value)
    }
  }
  return params
}

export function replaceParams(text, params) {
  return text.replace(/\{\{([^{}\r\n]+)\}\}/g, (match, name) => {
    const key = name.trim()
    return key && params.has(key) ? params.get(key) : match
  })
}
