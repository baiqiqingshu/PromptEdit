function* lineage(nodes, node, includeSelf = true) {
  const byId = new Map(nodes.map(item => [item.id, item]))
  while (node) {
    byId.delete(node.id)
    if (includeSelf) yield node
    includeSelf = true
    node = byId.get(node.parentId)
  }
}

export function templateSource(nodes, node) {
  for (const item of lineage(nodes, node)) {
    // 任务手动清空也是一组明确的选择，子级不能越过它继续继承。
    if (item.kind === 'task' && item.templateOverride === true) return item
    if ((item.kind === 'task' || item.kind === 'topic') && item.templateIds?.length) return item
  }
  return null
}

export function effectiveIds(nodes, node) {
  return templateSource(nodes, node)?.templateIds ?? []
}

function collectParams(chain) {
  const params = new Map()
  for (const item of chain) {
    for (const [name, value] of Object.entries(item.params ?? {})) {
      const key = name.trim()
      if (!params.has(key)) params.set(key, value)
    }
  }
  return params
}

export function effectiveParams(nodes, node) {
  const params = collectParams(lineage(nodes, node))
  if (!params.has('path')) params.set('path', '')
  return params
}

export function inheritedParams(nodes, node) {
  return collectParams(lineage(nodes, node, false))
}

function normalizePathLines(value) {
  if (typeof value !== 'string' || !value.includes('\\\\')) return value
  return value.replace(/[^\r\n\u2028\u2029]+/g, line => {
    let path = line.replace(/^[ \t]+|(?<![ \t])[ \t]+$/g, '')
    if (path.startsWith('"') && path.endsWith('"')) path = path.slice(1, -1)
    return /^[A-Za-z]:\\[^<>:"|?*\p{Cc}]*$/u.test(path) ? line.replace(/\\{2,}/g, '\\') : line
  })
}

export function replaceParams(text, params) {
  return text.replace(/\{\{([^{}\r\n]+)\}\}/g, (match, name) => {
    const key = name.trim()
    return key && params.has(key) ? normalizePathLines(params.get(key)) : match
  })
}
