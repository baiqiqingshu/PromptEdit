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
  tr.setSelection(Selection.near(tr.doc.resolve(pos)))
  view.focus()
  view.dispatch(closeHistory(tr).setMeta('uiEvent', 'drop').scrollIntoView())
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
    if (!source || (source.items && !event.ctrlKey) ||
        !view.dragging || view.dragging.node || !view.editable || view.composing ||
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
    dragstart(view, event) {
      source = null
      show(view)
      const { doc, selection } = view.state
      if (view.editable && !view.composing && event.dataTransfer &&
          selection instanceof TextSelection && !selection.empty) {
        const items = selectedItems(selection)
        if (items && !event.ctrlKey) {
          event.preventDefault()
          view.dragging = null
          return true
        }
        source = { doc, selection, items }
      }
      // Let ProseMirror finish mouse tracking and populate view.dragging.
      return false
    },
    dragover(view, event) {
      const target = destination(view, event)
      show(view, target?.row ? target : null)
      if (source?.items && !event.ctrlKey) {
        event.preventDefault()
        if (event.dataTransfer) event.dataTransfer.dropEffect = 'none'
        return true
      }
      if (!target?.row) return false
      event.preventDefault()
      event.dataTransfer.dropEffect = 'move'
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
