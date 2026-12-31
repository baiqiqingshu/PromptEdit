// Match Go cleanText, including strings.TrimSpace's Unicode whitespace set.
export function cleanClipboard(text) {
  return text.replace(/\r\n?/g, '\n')
    .replace(/\u00a0|&(?:nbsp|NonBreakingSpace|#160|#[xX][aA]0);/g, ' ')
    .replace(/^\p{White_Space}+|\p{White_Space}+$/gu, '')
}

function hasList(node) {
  return ['orderedList', 'bulletList', 'taskList'].includes(node.type) || node.content?.some(hasList)
}

// Only remove old paragraph placeholders, never entities inside prose or code.
export function normalizePrompt(text) {
  let fence = ''
  return text.split(/(\r\n?|\n)/).map(line => {
    if (fence) {
      if (line.match(/^ {0,3}(`{3,}|~{3,})[ \t]*$/)?.[1].startsWith(fence)) fence = ''
    } else {
      fence = line.match(/^ {0,3}(`{3,}(?=[^`]*$)|~{3,})/)?.[1] ?? ''
      if (/^[ \t]*(?:&nbsp;|\u00a0)[ \t]*$/i.test(line)) return ''
    }
    return line
  }).join('')
}

export const bulletPrefix = /^[ \u00a0]{0,3}[-+*](?:[ \t\u00a0\u3000]+|(?=\r?\n|$))/

export function parseOrderedPrompt(markdown, text, force = false) {
  if (!force && !/^[ \u00a0]{0,3}(?:\d+[.)][ \t]+|[-+*](?:[ \t\u00a0\u3000]|$)|`{3,}|~{3,})/m.test(text)) return null
  const content = []
  const source = []
  const lines = text.split(/\r\n?|\n/)
  let br = '\uE000'
  while (text.includes(br)) br += '\uE001'
  let emptyItem = '\uE002'
  while (text.includes(emptyItem)) emptyItem += '\uE003'
  let folded = false

  function restoreInline(node) {
    if (!node.content) return
    node.content = node.content.flatMap(child => {
      if (child.text?.includes(emptyItem)) {
        child.text = child.text.replaceAll(emptyItem, '')
        if (!child.text) return []
      }
      if (!child.text?.includes(br)) {
        restoreInline(child)
        return [child]
      }
      const parts = []
      child.text.split(br).forEach((part, i) => {
        if (i) parts.push({ type: 'hardBreak' })
        if (part) parts.push({ ...child, text: part })
      })
      return parts
    })
  }
  function flush() {
    if (!source.length) return
    content.push(...markdown.parse(source.join('\n')).content)
    source.length = 0
  }
  let fence = ''
  let hasFence = false
  let listKind = ''

  for (let i = 0; i < lines.length; i++) {
    let line = lines[i]
    if (fence) {
      source.push(line)
      const close = line.match(/^ {0,3}(`{3,}|~{3,})[ \t]*$/)
      if (close?.[1].startsWith(fence)) fence = ''
      continue
    }

    // An empty source line occupies exactly one visual row. Don't feed
    // separator runs to Markdown's implicit empty-paragraph parser.
    if (!line.trim()) {
      flush()
      content.push({ type: 'paragraph' })
      listKind = ''
      continue
    }
    fence = line.match(/^ {0,3}(`{3,}(?=[^`]*$)|~{3,})/)?.[1] ?? ''
    if (fence) hasFence = true
    // WebView can use NBSP for repeated spaces; Chinese IMEs can commit
    // a full-width separator. Normalize only the marker, never code or prose.
    line = line.replace(bulletPrefix, prefix => prefix.replace(/[\u00a0\u3000]/g, ' '))
    // A bare dash (including a trimmed "- ") becomes a Setext underline
    // under prose or a parent item. Give it a temporary label so Marked
    // keeps the list structure, including any following children/siblings.
    const empty = line.match(/^([ \t]*[-+*])[ \t]*(?:&nbsp;|\u00a0)?[ \t]*$/)
    if (empty && (listKind || /^ {0,3}\S/.test(line))) {
      line = `${empty[1]} ${emptyItem}`
      folded = true
    }
    // Clipboard trimming can remove the space required by TaskList's tokenizer.
    if (/^ *[-+*][ \t]+\[[ xX]\]$/.test(line)) line += ' '
    // Tiptap strips one space too few from numbered continuations. Fold
    // only prose into its item, leaving nested markers to the list parser.
    const marker = line.match(/^ *(?:\d+[.)]|[-+*]) /)?.[0]
    if (marker && (listKind || /^ {0,3}\S/.test(line))) {
      const indent = ' '.repeat(marker.length)
      let next = i + 1
      while (next < lines.length) {
        const row = lines[next]
        if (!row.trim()) {
          next++
          continue
        }
        if (!row.startsWith(indent) || /^\s*(?:\d+[.)]\s|[-+*](?:\s|$)|`{3,}|~{3,}|> |#{1,6} )/.test(row)) break
        line += br.repeat(next - i) + row.slice(indent.length)
        folded = true
        i = next++
      }
    }
    const item = line.match(/^ {0,3}(\d+[.)]|[-+*])[ \t]+/)
    // Marked won't interrupt prose for "2.", and Tiptap otherwise treats
    // unindented prose after an item as a lazy continuation of that item.
    if (item) {
      const kind = item[1].length > 1 ? 'ordered'
        : /^\[[ xX]\][ \t]/.test(line.slice(item[0].length)) ? 'task' : 'bullet'
      if (!listKind || (/^\S/.test(line) && listKind !== kind)) {
        flush()
        listKind = kind
      }
    } else if (listKind && (fence || /^\S/.test(line))) {
      flush()
      listKind = ''
    }
    // Leave indented children (including tabs) to Tiptap's list tokenizer.
    source.push(line)
  }

  flush()
  const doc = { type: 'doc', content }
  if (folded) restoreInline(doc)
  return force || hasFence || hasList(doc) ? doc : null
}
