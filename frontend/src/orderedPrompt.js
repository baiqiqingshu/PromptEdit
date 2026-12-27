function hasOrderedList(node) {
  return node.type === 'orderedList' || node.content?.some(hasOrderedList)
}

export function parseOrderedPrompt(markdown, text) {
  const lines = text.split(/\r\n?|\n/)
  const source = []
  let fence = ''
  let hasFence = false
  let inList = false
  let found = false

  for (const line of lines) {
    if (fence) {
      source.push(line)
      const close = line.match(/^ {0,3}(`{3,}|~{3,})[ \t]*$/)
      if (close?.[1].startsWith(fence)) fence = ''
      continue
    }

    fence = line.match(/^ {0,3}(`{3,}(?=[^`]*$)|~{3,})/)?.[1] ?? ''
    if (fence) hasFence = true
    const item = /^ {0,3}\d+[.)][ \t]+/.test(line)
    // Marked won't interrupt prose for "2.", and Tiptap otherwise treats
    // unindented prose after an item as a lazy continuation of that item.
    if (item) {
      if (!inList && source.at(-1)?.trim()) source.push('')
      found = true
      inList = true
    } else if (inList && (fence || /^\S/.test(line))) {
      if (source.at(-1)?.trim()) source.push('')
      inList = false
    }
    // Leave indented children (including tabs) to Tiptap's list tokenizer.
    source.push(line)
  }

  if (!found) return hasFence ? markdown.parse(text) : null
  const doc = markdown.parse(source.join('\n'))
  return hasFence || hasOrderedList(doc) ? doc : null
}
