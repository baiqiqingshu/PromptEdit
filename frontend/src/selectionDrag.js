import { closeHistory } from '@tiptap/pm/history'
import { Slice } from '@tiptap/pm/model'
import { Selection, TextSelection } from '@tiptap/pm/state'
import { ReplaceStep } from '@tiptap/pm/transform'

// A complete label owns its subtree, even if the selection ends in a child.
function selectedItems({ $from, $to }) {
  const depth = $from.depth - 1
  if (depth < 2 || $from.parentOffset || $from.index(depth) ||
      !['listItem', 'taskItem'].includes($from.node(depth).type.name)) return
  // Drag-selecting through the newline can put the end at the next row's start.
  if (!$to.parentOffset) $to = Selection.findFrom($to.doc.resolve($to.before()), -1, true)?.$from
  if (!$to || $to.pos <= $from.pos || $to.pos !== $to.end() ||
      $to.depth <= depth || $to.start(depth - 1) !== $from.start(depth - 1)) return

  return itemRange($from, $to, depth)
}

function itemRange($from, $to, depth) {
  const from = $from.before(depth), to = $to.after(depth)
  const whole = from === $from.start(depth - 1) && to === $from.end(depth - 1)
  return {
    depth, from, to, type: $from.node(depth - 1).type,
    slice: $from.doc.slice(from, to),
    // A list cannot remain empty when its last item moves to another list.
    removeFrom: whole ? from - 1 : from,
    removeTo: whole ? to + 1 : to
  }
}

function targetRow(view, event, pos, items) {
  const $pos = view.state.doc.resolve(pos)
  const { depth, type, from, to } = items
  // Keep the list kind and indentation. Hitting a child targets its ancestor.
  if ($pos.depth < depth || $pos.node(depth - 1).type !== type) return
  const start = $pos.before(depth)
  const row = view.nodeDOM(start)
  if (!row || row.nodeName !== 'LI') return
  const rect = (row.querySelector('p') || row).getBoundingClientRect()
  const before = event.clientY < (rect.top + rect.bottom) / 2
  const at = before ? start : $pos.after(depth)
  if (at < from || at > to) return { row, at, hint: before ? 'list-drop-before' : 'list-drop-after' }
}

function moveItems(view, items, at) {
  const { tr } = view.state
  const { removeFrom, removeTo, slice } = items
  // Exact, closed replacements only. Never dispatch a deletion alone.
  if (tr.maybeStep(new ReplaceStep(removeFrom, removeTo, Slice.empty)).failed) return
  const pos = tr.mapping.map(at)
  if (tr.maybeStep(new ReplaceStep(pos, pos, slice)).failed) return
  finishMove(view, tr, pos)
}

function finishMove(view, tr, pos) {
  tr.setSelection(Selection.near(tr.doc.resolve(pos)))
  view.focus()
  view.dispatch(closeHistory(tr).setMeta('uiEvent', 'drop').scrollIntoView())
}

function rowAt(event) {
  const element = event.target.closest('li,ul,ol')
  if (!element || element.nodeName === 'LI') return element
  // Outside markers can hit the padding of the list instead of the LI.
  return Array.from(element.children).find(child => {
    const { top, bottom } = child.getBoundingClientRect()
    return child.nodeName === 'LI' && event.clientY >= top && event.clientY < bottom
  })
}

// Empty Markdown lines produce separate list nodes. Only join runs of the
// same kind under the same parent, never cousins in different subtrees.
function siblingRows(view, $item) {
  const rows = []
  const container = $item.node(-2)
  const type = $item.node(-1).type
  const index = $item.index(-2)
  let start = index, end = index
  function compatible(node) {
    return node.type === type || (node.type.name === 'paragraph' && !node.content.size)
  }
  while (start && compatible(container.child(start - 1))) start--
  while (end + 1 < container.childCount && compatible(container.child(end + 1))) end++
  container.forEach((list, offset, i) => {
    if (i < start || i > end || list.type !== type) return
    list.forEach((node, inner) => {
      const pos = $item.start(-2) + offset + 1 + inner
      rows.push({ node, pos, listIndex: i, row: view.nodeDOM(pos) })
    })
  })
  return rows
}

function sortTarget(view, event, rows, from) {
  if (!view.dom.contains(event.target)) return
  const y = event.clientY
  let lo = 0, hi = rows.length
  while (lo < hi) {
    const mid = (lo + hi) >> 1
    if (rows[mid].row.getBoundingClientRect().bottom < y) lo = mid + 1
    else hi = mid
  }
  const index = Math.min(lo, rows.length - 1)
  const { row } = rows[index]
  const rect = row.getBoundingClientRect()
  if ((!index && y < rect.top - 5) || y > rect.bottom + 5) return
  const label = (row.querySelector('p') || row).getBoundingClientRect()
  // At the label center, favor crossing the hovered sibling in either direction.
  const before = y < label.top + label.height * (index < from ? 0.6 : 0.4)
  const slot = index + (before ? 0 : 1)
  const to = slot > from ? slot - 1 : slot
  if (from !== to) return { row, to, hint: before ? 'list-drop-before' : 'list-drop-after' }
}

function sortItem(view, $item, rows, from, to) {
  const dest = rows[to]
  if (rows[from].listIndex === dest.listIndex) {
    const at = dest.pos + (to > from ? dest.node.nodeSize : 0)
    return moveItems(view, itemRange($item, $item, $item.depth), at)
  }
  // Rotate whole items through existing slots, preserving blank lines, list
  // numbering and even singleton wrappers. Work backwards to keep positions valid.
  const { tr } = view.state
  const direction = Math.sign(to - from)
  for (let i = Math.max(from, to); i >= Math.min(from, to); i--) {
    const { pos, node } = rows[i]
    const replacement = rows[i === to ? from : i + direction].node
    tr.replaceWith(pos, pos + node.nodeSize, replacement)
  }
  finishMove(view, tr, tr.mapping.map(dest.pos, -1))
}

// Ctrl+drag is a mouse gesture, not native HTML drag (which needs a prior
// selection and interprets Ctrl as copy on Windows).
function startSort(view, down, show) {
  if (down.button !== 0 || !down.ctrlKey || down.altKey || down.shiftKey ||
      !view.editable || view.composing || down.target.closest('input,button,label')) return false
  const row = rowAt(down)
  if (!row || !view.dom.contains(row)) return false
  const { doc } = view.state
  const $item = doc.resolve(view.posAtDOM(row, 0))
  if ($item.depth < 2 || !['listItem', 'taskItem'].includes($item.parent.type.name)) return false
  const rows = siblingRows(view, $item)
  const from = rows.findIndex(item => item.row === row)
  if (from < 0 || rows.length < 2) return false

  down.preventDefault()
  const win = view.dom.ownerDocument.defaultView
  const controller = new AbortController()
  const options = { capture: true, signal: controller.signal }
  let active = false
  function cancel() {
    controller.abort()
    if (!view.isDestroyed) show(view)
  }
  function track(event) {
    const up = event.type === 'mouseup'
    if (view.isDestroyed || !view.dom.isConnected || !view.editable || view.composing ||
        view.state.doc !== doc || (up ? event.button !== 0 : !(event.buttons & 1))) return cancel()
    active ||= Math.hypot(event.clientX - down.clientX, event.clientY - down.clientY) >= 4
    const target = active && sortTarget(view, event, rows, from)
    if (!up) return show(view, target || null)
    cancel()
    if (target) sortItem(view, $item, rows, from, target.to)
  }
  win.addEventListener('mousemove', track, options)
  win.addEventListener('mouseup', track, options)
  win.addEventListener('mousedown', cancel, options)
  win.addEventListener('blur', cancel, { signal: controller.signal })
  win.addEventListener('pointercancel', cancel, options)
  win.addEventListener('keydown', event => {
    if (event.key === 'Escape') cancel()
  }, options)
  return true
}

export function selectionDrag() {
  let source, hint

  function show(view, next) {
    if (hint?.row === next?.row && hint?.hint === next?.hint) return
    const update = () => {
      hint?.row.classList.remove(hint.hint)
      next?.row.classList.add(next.hint)
    }
    // Don't let transient class changes trigger a reparse of the list.
    if (view.domObserver?.stopped) view.domObserver.stopped(update)
    else update()
    hint = next
  }

  function destination(view, event) {
    if (!source || !view.dragging || view.dragging.node || !view.editable || view.composing ||
        source.doc !== view.state.doc || !source.selection.eq(view.state.selection) ||
        !event.dataTransfer || Array.from(event.dataTransfer.types).some(
          type => type !== 'text/plain' && type !== 'text/html')) return
    const hit = view.posAtCoords({ left: event.clientX, top: event.clientY })
    if (!hit) return
    if (source.items) return targetRow(view, event, hit.pos, source.items)
    const { from, to } = source.selection
    if (hit.pos < from || hit.pos > to) return { native: true }
  }

  return {
    mousedown(view, event) {
      return startSort(view, event, show)
    },
    dragstart(view, event) {
      source = null
      show(view)
      const { doc, selection } = view.state
      if (view.editable && !view.composing && event.dataTransfer &&
          selection instanceof TextSelection && !selection.empty) {
        source = { doc, selection, items: selectedItems(selection) }
      }
      // Let ProseMirror finish mouse tracking and populate view.dragging.
      return false
    },
    dragover(view, event) {
      const target = destination(view, event)
      show(view, target?.row ? target : null)
      if (!source?.items) return false
      event.preventDefault()
      if (event.dataTransfer) event.dataTransfer.dropEffect = target?.row ? 'move' : 'none'
      return true
    },
    dragleave(view) {
      show(view)
      return false
    },
    dragend(view) {
      show(view)
      source = view.dragging = null
      return false
    },
    drop(view, event) {
      const target = destination(view, event)
      const items = source?.items
      source = null
      show(view)
      // Only an active internal partial selection may reach PM's drop handler.
      if (target?.native) return false
      view.dragging = null
      // Leave propagation intact for Wails; never import files or dragged HTML.
      event.preventDefault()
      if (target) moveItems(view, items, target.at)
      return true
    }
  }
}
