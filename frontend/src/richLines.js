import { Selection, TextSelection } from '@tiptap/pm/state'

// ProseMirror nodes are immutable. Reuse break offsets in unchanged paragraphs
// and code blocks instead of parsing the Markdown again on each transaction.
const breaks = new WeakMap()
function breakOffsets(block) {
  if (breaks.has(block)) return breaks.get(block)
  const offsets = []
  block.forEach((child, offset) => {
    if (child.type.name === 'hardBreak') offsets.push(offset)
    if (!child.isText) return
    for (let i = child.text.indexOf('\n'); i !== -1; i = child.text.indexOf('\n', i + 1)) {
      offsets.push(offset + i)
    }
  })
  breaks.set(block, offsets)
  return offsets
}

const indexes = new WeakMap()
function rows(doc) {
  if (indexes.has(doc)) return indexes.get(doc)
  const lines = []
  doc.descendants((node, pos) => {
    if (node.isBlock && node.isLeaf) {
      lines.push({ from: pos, to: pos + node.nodeSize })
      return false
    }
    if (!node.isTextblock) return
    // List wrappers don't occupy rows. Fences do, but aren't editable.
    const code = node.type.name === 'codeBlock'
    if (code) lines.push({ from: pos, to: pos })
    let from = pos + 1
    for (const offset of breakOffsets(node)) {
      const to = pos + 1 + offset
      lines.push({ from, to })
      from = to + 1
    }
    const end = pos + node.nodeSize
    lines.push({ from, to: end - 1 })
    if (code) lines.push({ from: end, to: end, closing: true })
    return false
  })
  indexes.set(doc, lines)
  return lines
}

export function lineAt(doc, pos) {
  const lines = rows(doc)
  let lo = 0, hi = lines.length
  while (lo + 1 < hi) {
    const mid = (lo + hi) >> 1
    if (lines[mid].from <= pos) lo = mid
    else hi = mid
  }
  return lo
}

export function maxKeepLines(doc) {
  return Math.max(0, rows(doc).length - 1)
}

// Wrapped text and nested lists make the distance between logical rows variable.
export function nearestBoundary(view, clientY) {
  let lo = 0, hi = maxKeepLines(view.state.doc)
  if (!hi) return 0
  while (lo + 1 < hi) {
    const mid = (lo + hi) >> 1
    if (boundaryCoords(view, mid) <= clientY) lo = mid
    else hi = mid
  }
  return clientY - boundaryCoords(view, lo) <= boundaryCoords(view, hi) - clientY ? lo : hi
}

export function boundaryCoords(view, count) {
  if (!count) return view.dom.firstElementChild.getBoundingClientRect().top
  const row = rows(view.state.doc)[count]
  if (!row) return view.coordsAtPos(Selection.atEnd(view.state.doc).to).bottom
  const $pos = view.state.doc.resolve(row.from)
  if (row.closing) return view.nodeDOM(row.from - $pos.nodeBefore.nodeSize).getBoundingClientRect().bottom
  if ($pos.nodeAfter?.type.name === 'codeBlock') return view.nodeDOM(row.from).getBoundingClientRect().top
  return view.coordsAtPos(row.from, 1).top
}

export function mapBoundary(tr, count) {
  if (!count || !tr.docChanged) return count
  const before = rows(tr.before)
  const row = before[count]
  if (!row) return rows(tr.doc).length
  // Inserting at the first unprotected character belongs below the line.
  const { pos, deletedBefore } = tr.mapping.mapResult(row.from, -1)
  const next = lineAt(tr.doc, pos)
  // Removing an empty first block can leave its anchor between blocks.
  // Keep the gap before the next row, not inside the last protected row.
  if (deletedBefore && row.from === row.to && tr.before.resolve(row.from).parent.isTextblock &&
      !tr.doc.resolve(pos).parent.inlineContent) {
    const end = tr.mapping.mapResult(before[count - 1].to, -1)
    if (!end.deleted && end.pos <= pos) {
      const line = rows(tr.doc)[next]
      return line.from < pos || line.closing ? next + 1 : next
    }
  }
  // Adjacent code blocks share a position between the two hidden fences.
  const previous = rows(tr.doc)[next - 1]
  return row.closing && previous?.closing && previous.from === pos ? next - 1 : next
}

export function atBoundaryStart({ doc, selection }, count) {
  const row = rows(doc)[count]
  return !!row && !!selection.$cursor &&
    selection.from === Selection.findFrom(doc.resolve(row.from), 1, true)?.from
}

export function selectRegion(view, count) {
  const { doc, selection, tr } = view.state
  const lines = rows(doc)
  const boundary = lines[count]
  if (!boundary) return false
  const above = selection.head < boundary.from
  const start = above ? Selection.atStart(doc)
    : Selection.findFrom(doc.resolve(boundary.from), 1, true)
  const end = above ? Selection.findFrom(doc.resolve(lines[count - 1].to), -1, true)
    : Selection.atEnd(doc)
  if (start && end && start.from <= end.to) {
    view.dispatch(tr.setSelection(TextSelection.between(doc.resolve(start.from), doc.resolve(end.to))))
  }
  return true
}
