const listMarker = /^([ \t]*)(?:(\d{1,9})([.)])|([-+*]))([ \t]+)(\[[ xX]\](?:[ \t]+|$))?/

function markerFor(line) {
  // Require a separator: bare punctuation, version numbers and horizontal
  // rules are not empty list items.
  if (/^[ \t]*(?:-(?:[ \t]*-){2,}|\*(?:[ \t]*\*){2,})[ \t]*$/.test(line)) return
  return line.match(listMarker)
}

function nextFence(line, fence, item) {
  if (fence) {
    const close = line.match(/^[ \t]*(`{3,}|~{3,})[ \t]*$/)?.[1]
    return close?.startsWith(fence) ? '' : fence
  }
  const content = item ? line.slice(item[0].length) : line
  return content.match(/^[ \t]*(`{3,}(?=[^`]*$)|~{3,})/)?.[1] ?? ''
}

function listContext(lines, index) {
  let fence = ''
  const stack = []
  for (let i = 0; i <= index; i++) {
    const line = lines[i]
    if (fence) {
      if (i === index) return
      fence = nextFence(line, fence)
      continue
    }
    const indent = line.search(/\S/)
    if (indent < 0) continue
    while (stack.length && indent < stack.at(-1).contentIndent) stack.pop()
    const marker = markerFor(line)
    fence = nextFence(line, '', marker)
    // Deep indentation without a list parent is standalone code.
    if (marker && (stack.length || !/^(?: {4}| {0,3}\t)/.test(marker[1]))) {
      stack.push({ index: i, marker, contentIndent: marker[0].length - (marker[6]?.length ?? 0) })
    }
    if (i === index && (!fence || marker)) return stack.at(-1)
  }
}

function increment(number, count) {
  const next = String(Number(number) + count)
  return number.startsWith('0') ? next.padStart(number.length, '0') : next
}

function afterChildren(lines, index, indent) {
  let last = index
  let fence = nextFence(lines[index], '', markerFor(lines[index]))
  for (let i = index + 1; i < lines.length; i++) {
    if (!fence && !lines[i].trim()) continue
    if (!fence && lines[i].search(/\S/) <= indent.length) break
    fence = nextFence(lines[i], fence, markerFor(lines[i]))
    last = i
  }
  return fence ? -1 : last
}

function insertListPaths(field, paths, pos) {
  const text = field.value
  const lines = text.split('\n')
  const context = listContext(lines, text.slice(0, pos).split('\n').length - 1)
  if (!context) return false
  const { index, marker } = context
  const line = lines[index]

  const [prefix, indent, number, delimiter, bullet, gap, task] = marker
  const empty = !line.slice(prefix.length).trim()
  const after = afterChildren(lines, index, indent)
  if (after < 0) return false
  const added = paths.slice(empty ? 1 : 0)
  const siblings = added.map((path, i) => {
    const label = bullet ?? `${increment(number, i + 1)}${delimiter}`
    return `\n${indent}${label}${gap || ' '}${task ? '[ ] ' : ''}${path}`
  }).join('')

  // Walk only this ordered run. Skip nested markers and stop at
  // prose, a fence, a different list type or a new list after a blank.
  let changedThrough = added.length ? after : index
  if (number && added.length) {
    let previous = Number(number)
    let last = after
    for (let i = after + 1; i < lines.length; i++) {
      if (!lines[i].trim()) continue
      const next = markerFor(lines[i])
      if (!next || next[1] !== indent || next[3] !== delimiter) break
      if (i > last + 1 && Number(next[2]) !== previous + 1) break
      previous = Number(next[2])
      const label = increment(next[2], added.length)
      const padding = ' '.repeat(label.length - next[2].length)
      lines[i] = indent + label + lines[i].slice(indent.length + next[2].length)
      changedThrough = i
      last = afterChildren(lines, i, indent)
      if (padding) {
        changedThrough = last < 0 ? lines.length - 1 : last
        for (let j = i + 1; j <= changedThrough; j++) {
          if (lines[j].trim()) lines[j] = padding + lines[j]
        }
      }
      if (last < 0) break
      i = last
    }
  }
  if (empty) {
    lines[index] += (/[ \t]$/.test(line) ? '' : ' ') + paths[0]
  }
  lines[after] += siblings
  const start = lines.slice(0, index).reduce((n, row) => n + row.length + 1, 0)
  const end = text.length - lines.slice(changedThrough + 1).reduce((n, row) => n + row.length + 1, 0)
  field.setRangeText(lines.slice(index, changedThrough + 1).join('\n'), start, end, 'end')
  if (changedThrough > after) {
    const caret = start + lines.slice(index, after + 1).join('\n').length
    field.setSelectionRange(caret, caret)
  }
  return true
}

export function insertSourcePaths(field, paths, pos) {
  const start = pos ?? field.selectionStart
  const end = pos ?? field.selectionEnd
  field.focus()
  if (start === end && insertListPaths(field, paths, start)) return
  const before = start && field.value[start - 1] !== '\n' ? '\n' : ''
  const after = end < field.value.length && field.value[end] !== '\n' ? '\n' : ''
  field.setRangeText(before + paths.join('\n') + after, start, end, 'end')
}
