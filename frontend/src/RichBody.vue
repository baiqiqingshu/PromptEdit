<script setup>
import { nextTick, onBeforeUnmount, onMounted, reactive, watch } from 'vue'
import { InputRule, Mark } from '@tiptap/core'
import HardBreak from '@tiptap/extension-hard-break'
import { BulletList, TaskItem, TaskList } from '@tiptap/extension-list'
import { Markdown } from '@tiptap/markdown'
import { closeHistory } from '@tiptap/pm/history'
import { Fragment, Slice } from '@tiptap/pm/model'
import { AllSelection, Selection, TextSelection } from '@tiptap/pm/state'
import { canJoin, findWrapping } from '@tiptap/pm/transform'
import StarterKit from '@tiptap/starter-kit'
import { EditorContent, useEditor } from '@tiptap/vue-3'
import { Marked, Tokenizer } from 'marked'
import {
  Bold, Code, Heading1, Heading2, Heading3, Italic, List, ListChecks, ListOrdered,
  Quote, SquareCode, Strikethrough
} from 'lucide-vue-next'
import { ImagePathDecoration } from './imagePathDecoration.js'
import { lineTargets } from './imagePaths.js'
import { codeBlockKey, codeBlockTitle, fenceFor } from './codeBlock.js'
import { CodeBlockView } from './codeBlockView.js'
import { CodeHighlight, codeLanguages } from './codeHighlight.js'
import { isDateShortcut, localDate } from './dateShortcut.js'
import { bulletPrefix, normalizePrompt, parseOrderedPrompt } from './orderedPrompt.js'
import { selectionDrag } from './selectionDrag.js'
import KeepHandle from './KeepHandle.vue'
import { atBoundaryStart, boundaryCoords, mapBoundary, maxKeepLines, nearestBoundary, selectRegion } from './richLines.js'

const props = defineProps({
  modelValue: { type: String, required: true },
  task: Boolean,
  keepLines: { type: Number, default: 0 }
})
const emit = defineEmits(['update:modelValue', 'update:keepLines'])

// File paths on their own lines are literal, including UNC prefixes and underscores.
const rootedPath = /^(?:[a-z]:(?=[\\/])|\\\\|\/(?!\/)|\.{1,2}[\\/])[^\r\n]+/i
// Require two single separators and a plain second component before allowing
// dotfiles such as skills\.system. Leave doubled escapes to Markdown.
const segment = String.raw`[\p{L}\p{N}][\p{L}\p{N}_.-]*`
const relativePath = new RegExp(String.raw`^${segment}\\${segment}(?:\\\.?${segment})+\\?(?=\r?\n|$)`, 'u')
// Match only the drive path after a label, not quoted JSON or doubled separators.
const drivePath = String.raw`[a-zA-Z]:(?:\\\.?${segment})+\\?(?![\\\p{L}\p{N}_.-])`
const pathPrefix = String.raw`[\s:：=（(]`
const inlinePath = new RegExp(`(?<=${pathPrefix})(${drivePath})`, 'u')
const driveAtStart = new RegExp(`^${drivePath}`, 'u')
const endsWithPrefix = new RegExp(`${pathPrefix}$`, 'u')
function pathLine(text) {
  return text.match(rootedPath)?.[0] ?? text.match(relativePath)?.[0]
}
const marked = new Marked({
  breaks: true,
  tokenizer: {
    html() {},
    tag() {},
    url() {},
    table() {},
    link(src) {
      if (!src.startsWith('![')) return false
      const image = Tokenizer.prototype.link.call(this, src)
      if (image) return { type: 'escape', raw: image.raw, text: image.raw }
    },
    reflink(src) { if (!src.startsWith('![')) return false }
  },
  extensions: [{
    name: 'literalPath',
    level: 'inline',
    // Stop Marked's text token before it consumes the drive and unescapes \.system.
    start(src) { return src.search(/[a-zA-Z]:\\/) },
    tokenizer(src, tokens) {
      const prev = tokens.at(-1)
      const raw = !prev || prev.type === 'br' ? pathLine(src)
        : endsWithPrefix.test(prev.raw) && src.match(driveAtStart)?.[0]
      if (raw) return { type: 'escape', raw, text: raw }
    }
  }]
})

// Apply only to the serialization copy, never to the live selection or IME text.
const LiteralPath = Mark.create({
  name: 'literalPath',
  code: true,
  renderMarkdown: (node, helpers) => helpers.renderChildren(node.content)
})

function literalText(text) {
  return { type: 'text', text, marks: [{ type: 'literalPath' }] }
}

function serializePlainText(child) {
  const { text } = child
  if (!text.includes(':\\') && !/https?:\/\//i.test(text)) return child

  const parts = []
  function appendPlain(value) {
    value.split(inlinePath).forEach((part, index) => {
      if (part) parts.push(index % 2 ? literalText(part) : { type: 'text', text: part })
    })
  }

  // Keep query separators literal without disabling escaping around the URL.
  let start = 0
  for (const { kind, name, from, to } of lineTargets(text)) {
    if (kind !== 'web' || name !== undefined) continue
    appendPlain(text.slice(start, from))
    parts.push(literalText(text.slice(from, to)))
    start = to
  }
  appendPlain(text.slice(start))
  return parts
}

function serialize(instance) {
  const doc = instance.getJSON()
  function prepareMarkdown(node) {
    if (node.type === 'codeBlock' || !node.content) return
    node.content = node.content.flatMap((child, i, siblings) => {
      if (child.type === 'listItem') {
        // Tiptap indents nested blocks, but not the opening paragraph.
        // Only add this level's marker width; parents supply outer indents.
        const width = node.type === 'orderedList' ? `${(node.attrs?.start || 1) + i}. `.length : 2
        child.content?.[0]?.content?.forEach((part, j, parts) => {
          if (part.type === 'hardBreak' && parts[j + 1] && parts[j + 1].type !== 'hardBreak') {
            part.attrs = { indent: ' '.repeat(width) }
          }
        })
      }
      if (child.type !== 'text') {
        prepareMarkdown(child)
        return child
      }
      if (child.marks) return child
      if (pathLine(child.text) &&
          (!i || siblings[i - 1].type === 'hardBreak') &&
          (i === siblings.length - 1 || siblings[i + 1].type === 'hardBreak')) {
        return literalText(child.text)
      }
      return serializePlainText(child)
    })
  }
  prepareMarkdown(doc)
  // Each block boundary is one Enter. Render independently so adjacent
  // empty rows don't trigger Tiptap's &nbsp; paragraph placeholders.
  return doc.content.map(block => {
    if (block.type !== 'codeBlock') return instance.markdown.renderNodes(block, doc)
    // StarterKit always writes three backticks, even for code containing fences.
    const text = block.content?.map(node => node.text).join('') ?? ''
    const fence = fenceFor(text)
    return `${fence}${block.attrs?.language ?? ''}\n${text}\n${fence}`
  }).join('\n')
}

function selectsBody({ doc, selection }) {
  return !selection.empty && selection.from <= Selection.atStart(doc).from &&
    selection.to >= Selection.atEnd(doc).to
}

function selectedText({ doc, selection: { from, to } }) {
  const rows = []
  const childIndents = new Map()
  doc.nodesBetween(from, to, (node, pos, parent, index) => {
    if (!node.isTextblock) return
    const start = Math.max(0, from - pos - 1)
    const end = Math.min(node.content.size, to - pos - 1)
    let prefix = ''
    // Use the original list index, not the index within the copied slice.
    let continuation = ''
    if (!start && end === node.content.size && !index &&
        ['listItem', 'taskItem'].includes(parent.type.name)) {
      const before = doc.resolve(pos)
      const list = before.node(-1)
      // Indent only under copied parents, so a copied subtree starts at column zero.
      const indent = childIndents.get(before.node(-2)) ?? ''
      const marker = list.type.name === 'orderedList'
        ? `${list.attrs.start + before.index(-1)}. ` : '- '
      continuation = indent + ' '.repeat(marker.length)
      childIndents.set(parent, continuation)
      prefix = indent + marker
      if (parent.type.name === 'taskItem') prefix += parent.attrs.checked ? '[x] ' : '[ ] '
    }
    rows.push(prefix + node.textBetween(start, end, '', '\n' + continuation))
    return false
  })
  return rows.join('\n')
}

function clipboardText(state) {
  // Don't trim selected indentation, blank lines or literal entities in code.
  return selectsBody(state) ? normalizePrompt(current).replace(/\r\n?/g, '\n') : selectedText(state)
}

// Keyboard shortcuts and context-menu commands both fire native clipboard
// events. Capture before ProseMirror writes HTML or deletes a cut selection.
function copyOrCut(event) {
  const view = editor.value?.view
  if (!view || event.defaultPrevented || !event.clipboardData || !event.cancelable ||
      !view.dom.contains(event.target) || view.state.selection.empty) return
  const cut = event.type === 'cut'
  if (cut && (!view.editable || view.composing)) return
  event.clipboardData.setData('text/plain', clipboardText(view.state))
  event.preventDefault()
  if (cut) {
    view.dispatch(closeHistory(view.state.tr).deleteSelection().setMeta('uiEvent', 'cut').scrollIntoView())
  }
}

function insertCodeBlock() {
  const instance = editor.value
  if (!instance || instance.view.composing) return
  const { state, view } = instance
  const { schema, selection, tr } = state
  const { $from, $to } = selection
  if ($from.sameParent($to) && $from.parent.type.spec.code) {
    instance.chain().focus().toggleCodeBlock().run()
    return
  }

  // Convert the selection to one literal block, not one per paragraph.
  const text = selection.empty ? '' : selectedText(state)
  const block = schema.nodes.codeBlock.create(null, text ? schema.text(text) : null)
  // The new block boundaries already supply one newline on either side.
  let from = selection.from - ($from.nodeBefore?.type === schema.nodes.hardBreak ? 1 : 0)
  let to = selection.to + ($to.nodeAfter?.type === schema.nodes.hardBreak ? 1 : 0)
  if ($from.depth === 1 && from === $from.start()) from = $from.before()
  if ($to.depth === 1 && to === $to.end()) to = $to.after()
  if (selectsBody(state)) tr.replaceWith(0, state.doc.content.size, block)
  else tr.replaceRangeWith(from, to, block)
  if (!tr.docChanged) return
  // A split paragraph can put the default selection in the trailing prose.
  tr.mapping.maps[0].forEach((_, __, start, end) => {
    tr.doc.nodesBetween(start, end, (node, pos) => {
      if (node === block) tr.setSelection(TextSelection.create(tr.doc, pos + 1 + text.length))
    })
  })
  view.dispatch(closeHistory(tr).scrollIntoView())
  focus()
}

function codeSelection({ selection: { $from, $to }, storedMarks }) {
  return $from.sameParent($to) && ($from.parent.type.spec.code ||
    (storedMarks ?? $from.marks()).some(mark => mark.type.spec.code))
}

function pasteText(view, text, template = false, pos) {
  const { doc, schema, tr } = view.state
  if (pos != null) tr.setSelection(Selection.near(doc.resolve(pos)))
  const { selection, storedMarks } = tr
  const { $from } = selection
  const marks = storedMarks ?? $from.marks()
  const inCode = codeSelection(tr)
  if (inCode && $from.parent.type.spec.code) {
    tr.insertText(text.replace(/\r\n?/g, '\n'))
    view.dispatch(closeHistory(tr).scrollIntoView())
    return
  }
  if (!inCode) text = normalizePrompt(text)
  const wholeBody = !inCode && selectsBody(tr)
  const inlineMarker = !wholeBody && bulletPrefix.test(text) &&
    $from.nodeBefore && $from.nodeBefore.type !== schema.nodes.hardBreak
  const parsed = !inCode && !inlineMarker && parseOrderedPrompt(editor.value.markdown, text, template)
  const blank = !inCode && doc.childCount === 1 && doc.firstChild.type === schema.nodes.paragraph &&
    !doc.firstChild.content.size && (!!parsed || !storedMarks?.length)

  // Replace block wrappers too when the entire body was selected.
  if (wholeBody || (parsed && blank)) tr.setSelection(new AllSelection(doc))
  else if (parsed?.content[0]?.type === 'bulletList' &&
      $from.nodeBefore?.type === schema.nodes.hardBreak) {
    // The list's block boundary replaces the line break before the pasted marker.
    tr.setSelection(TextSelection.create(doc, selection.from - 1, selection.to))
  }
  let content
  if (parsed) {
    // A closed slice keeps the list wrapper even when splitting a paragraph.
    content = schema.nodeFromJSON(parsed).content
    // Merge prose with both sides of the selection, including templates
    // with blank lines, rather than splitting off two extra paragraphs.
    if (template && !blank && !wholeBody && parsed.content.every(n => n.type === 'paragraph')) {
      const inline = []
      content.forEach((paragraph, _, index) => {
        if (index) inline.push(schema.nodes.hardBreak.create())
        paragraph.forEach(child => inline.push(child))
      })
      content = Fragment.fromArray(inline)
    }
  } else {
    const nodes = []
    text.split(/\r\n?|\n/).forEach((line, i) => {
      if (i) nodes.push(schema.nodes.hardBreak.create())
      if (line) nodes.push(schema.text(line, wholeBody ? [] : marks))
    })
    content = Fragment.fromArray(nodes)
  }
  tr.replaceSelection(new Slice(content, 0, 0))
  // Splitting a paragraph can leave the caret at the start of the original suffix.
  const { $cursor } = tr.selection
  const last = content.lastChild
  if (last?.type.isInGroup('list') && (blank || wholeBody)) {
    tr.setSelection(Selection.atEnd(tr.doc))
  } else if (last?.type.isInGroup('list') &&
      $cursor?.parent.type === schema.nodes.paragraph &&
      !$cursor.parentOffset) {
    const end = tr.doc.resolve($cursor.before())
    if (end.pos - last.nodeSize >= tr.mapping.map(selection.from, -1) && end.nodeBefore?.eq(last)) {
      const inside = Selection.findFrom(end, -1, true)
      if (inside && inside.from > end.pos - last.nodeSize) tr.setSelection(inside)
    }
  }
  if (blank || wholeBody) tr.setMeta('rawBodyPaste', text).setMeta('preventUpdate', true)
  view.dispatch(closeHistory(tr).scrollIntoView())
}

let current = props.modelValue
function publish(value) {
  if (value === current) return
  current = value
  emit('update:modelValue', value)
}

function blockBackspace(view, event) {
  return props.task && kept > 0 && !view.composing && !event.isComposing &&
    atBoundaryStart(view.state, kept)
}

const VisualBulletList = BulletList.extend({
  addInputRules() {
    return [new InputRule({
      // A second space may arrive separately, after the first one has
      // already turned the marker into an empty bullet.
      find: /^[ \u00a0\u3000]+$/,
      handler({ state, range }) {
        const { tr, schema } = state
        const start = tr.doc.resolve(range.from)
        if (start.parentOffset || start.end() !== range.to || start.depth < 3 ||
            start.node(-2).type !== schema.nodes.bulletList || start.index(-1) !== 0 ||
            tr.doc.rangeHasMark(range.from, range.to, schema.marks.code)) return null
        tr.delete(range.from, range.to)
      }
    }), new InputRule({
      // Tiptap also runs this after compositionend, when the committed
      // text can already include both the separator and the item label.
      find: /(?:^|(?<=\n))([ \u00a0]{0,3}[-+*][ \t\u00a0\u3000]+)[^\r\n]*$/,
      handler({ state, range, match }) {
        const { tr, schema } = state
        const start = tr.doc.resolve(range.from)
        const markerEnd = range.from + match[1].length
        if (start.parent.type !== schema.nodes.paragraph ||
            (start.parentOffset && start.nodeBefore?.type !== schema.nodes.hardBreak) ||
            tr.doc.rangeHasMark(range.from, markerEnd, schema.marks.code)) return null

        // Isolate just this visual line, replacing adjacent breaks with
        // block boundaries. Keep the original inline nodes and their marks.
        const tail = start.parent.textBetween(start.parentOffset, start.parent.content.size, '', '\n')
        const next = tail.indexOf('\n')
        if (next >= 0) {
          const end = range.from + next
          tr.delete(end, end + 1).split(end)
        }
        let pos = range.from
        if (start.parentOffset) {
          tr.delete(pos - 1, markerEnd).split(pos - 1)
          pos++
        } else {
          tr.delete(pos, markerEnd)
        }
        const line = tr.doc.resolve(pos).blockRange()
        const wrapping = line && findWrapping(line, schema.nodes.bulletList)
        if (!wrapping) return null
        tr.setSelection(TextSelection.create(tr.doc, pos + range.to - markerEnd))
        tr.wrap(line, wrapping)
        if (tr.doc.resolve(pos - 1).nodeBefore?.type === schema.nodes.bulletList &&
            canJoin(tr.doc, pos - 1)) tr.join(pos - 1)
      }
    })]
  }
})

const editor = useEditor({
  enableCoreExtensions: { clipboardTextSerializer: false },
  extensions: [
    StarterKit.configure({
      bulletList: false, hardBreak: false, trailingNode: false, underline: false,
      link: { openOnClick: false, autolink: false, linkOnPaste: false }
    }),
    HardBreak.extend({
      renderMarkdown: node => '\n' + (node.attrs?.indent ?? '')
    }),
    VisualBulletList,
    TaskList,
    TaskItem.configure({
      nested: true,
      a11y: { checkboxLabel: node => node.firstChild?.textContent || '任务项' }
    }),
    LiteralPath,
    CodeBlockView.configure({ languages: codeLanguages, onResize: drawBoundary }),
    CodeHighlight,
    ImagePathDecoration,
    Markdown.configure({ marked })
  ],
  editorProps: {
    clipboardTextSerializer(slice, view) {
      // Dragging a node can serialize a slice unrelated to the selection.
      const { selection } = view.state
      if (!selection.empty && slice.eq(selection.content())) return clipboardText(view.state)
      return slice.content.textBetween(0, slice.content.size, '\n', '\n')
    },
    handleKeyDown(view, event) {
      if (event.key === 'Backspace' && blockBackspace(view, event)) return true
      if (props.task && kept > 0 && !view.composing && (event.ctrlKey || event.metaKey) &&
          !event.shiftKey && !event.altKey && event.key.toLowerCase() === 'a') {
        return selectRegion(view, kept)
      }
      if (!isDateShortcut(event)) return codeBlockKey(event, insertCodeBlock)
      if (!view.editable || view.composing) return false
      view.dispatch(closeHistory(view.state.tr.insertText(localDate())).scrollIntoView())
      return true
    },
    attributes: { 'aria-label': '任务正文', role: 'textbox', 'aria-multiline': 'true', spellcheck: 'false' },
    handleDOMEvents: {
      beforeinput(view, event) {
        if (!/^delete.*Backward$/.test(event.inputType) || !blockBackspace(view, event)) return false
        event.preventDefault()
        return true
      },
      click(_, event) {
        if (event.target.closest('a')) event.preventDefault()
      },
      auxclick(_, event) {
        if (event.target.closest('a')) event.preventDefault()
      },
      ...selectionDrag(),
      paste(view, event) {
        event.preventDefault()
        const text = event.clipboardData?.getData('text/plain')
        if (text) pasteText(view, text)
        return true
      }
    }
  },
  onTransaction({ transaction, appendedTransactions = [] }) {
    if (props.task && transaction.docChanged) {
      if (!transaction.getMeta('externalLoad') && kept > 0) {
        let next = mapBoundary(transaction, kept)
        for (const tr of appendedTransactions) next = mapBoundary(tr, next)
        if (next !== kept) {
          kept = next
          emit('update:keepLines', next)
        }
      }
      drawBoundary()
    }
    // Even identical visible text can have different source escapes or line endings.
    const raw = transaction.getMeta('rawBodyPaste')
    if (raw !== undefined) publish(raw)
  },
  onUpdate({ editor: instance }) {
    publish(serialize(instance))
  }
})

function load(value) {
  current = value
  const instance = editor.value
  if (!instance) return
  const doc = parseOrderedPrompt(instance.markdown, normalizePrompt(value), true)
  if (!doc.content.length) doc.content.push({ type: 'paragraph' })
  instance.chain().setMeta('addToHistory', false).setMeta('externalLoad', true)
    .setContent(doc, { emitUpdate: false }).run()
}

let kept = props.keepLines
let frame, observer
const handle = reactive({ top: 18, right: 0, max: 0 })
let contentTop = 18

function scroller() {
  return editor.value?.view.dom.parentElement
}

function lineAtY(clientY) {
  return nearestBoundary(editor.value.view, clientY)
}

function syncHandle() {
  if (props.task) handle.top = contentTop - scroller().scrollTop
}

function drawBoundary() {
  if (!props.task || frame != null) return
  frame = requestAnimationFrame(() => {
    frame = null
    const view = editor.value?.view
    if (!view?.dom.isConnected || !view.dom.getClientRects().length) return
    const scroll = scroller()
    handle.max = maxKeepLines(view.state.doc)
    handle.right = scroll.offsetWidth - scroll.clientWidth
    contentTop = boundaryCoords(view, kept) - scroll.getBoundingClientRect().top + scroll.scrollTop
    syncHandle()
  })
}

watch(() => props.keepLines, value => {
  kept = value
  drawBoundary()
})
onMounted(() => {
  load(props.modelValue)
  if (!props.task || !editor.value) return
  observer = new ResizeObserver(drawBoundary)
  observer.observe(editor.value.view.dom)
  drawBoundary()
})
onBeforeUnmount(() => {
  observer?.disconnect()
  cancelAnimationFrame(frame)
})
watch(() => props.modelValue, value => {
  // A v-model echo must not replace the document during Chinese composition.
  if (value !== current) load(value)
})

function focus() {
  editor.value?.commands.focus()
}

async function focusEnd() {
  // Wait for the cleared model to load before resolving the final cursor position.
  await nextTick()
  editor.value?.commands.focus('end')
}

function insertListPaths(tr, paths) {
  const { $from } = tr.selection
  const { schema } = tr.doc.type
  for (let depth = $from.depth; depth > 0; depth--) {
    const item = $from.node(depth)
    if (item.type !== schema.nodes.listItem && item.type !== schema.nodes.taskItem) continue

    // Fill only the empty label, keeping its checkbox and any nested blocks.
    const reuse = item.firstChild === $from.parent && !$from.parent.content.size
    if (reuse) tr.insert($from.pos, schema.text(paths[0]))
    const siblings = paths.slice(reuse ? 1 : 0).map(path =>
      item.type.create(null, schema.nodes.paragraph.create(null, schema.text(path)))
    )
    if (siblings.length) {
      // Insert after the entire subtree, then step back into the last new item.
      const after = $from.after(depth)
      tr.insert(tr.mapping.map(after), siblings)
      tr.setSelection(Selection.near(tr.doc.resolve(tr.mapping.map(after)), -1))
    } else {
      tr.setSelection(TextSelection.create(tr.doc, $from.pos + paths[0].length))
    }
    return true
  }
  return false
}

function insertPaths(paths, pos) {
  const instance = editor.value
  if (!instance || !paths?.length) return
  const { doc, schema, tr } = instance.state
  if (pos != null) tr.setSelection(Selection.near(doc.resolve(pos)))
  const { $from, $to } = tr.selection
  const inCode = $from.parent.type.spec.code
  if (!inCode && insertListPaths(tr, paths)) {
    instance.view.dispatch(closeHistory(tr).scrollIntoView())
    focus()
    return
  }
  const lines = [...paths]
  if ($from.nodeBefore && $from.nodeBefore.type.name !== 'hardBreak' &&
      !$from.nodeBefore.text?.endsWith('\n')) lines.unshift('')
  if ($to.nodeAfter && $to.nodeAfter.type.name !== 'hardBreak' &&
      !$to.nodeAfter.text?.startsWith('\n')) lines.push('')
  if (inCode) {
    tr.insertText(lines.join('\n'))
  } else {
    const nodes = []
    lines.forEach((text, i) => {
      if (i) nodes.push(schema.nodes.hardBreak.create())
      if (text) nodes.push(schema.text(text))
    })
    tr.replaceSelection(new Slice(Fragment.fromArray(nodes), 0, 0))
  }
  instance.view.dispatch(closeHistory(tr).scrollIntoView())
  focus()
}

function dropPoint(event) {
  const view = editor.value?.view
  if (!view || view.composing || !view.dom.contains(event.target)) return
  const hit = view.posAtCoords({ left: event.clientX, top: event.clientY })
  if (!hit) return
  const { from: pos } = Selection.near(view.state.doc.resolve(hit.pos))
  return { pos, rect: view.coordsAtPos(pos) }
}

function insertText(text, pos) {
  const instance = editor.value
  if (!instance || !text) return false
  pasteText(instance.view, text, true, pos)
  focus()
  return true
}

function skillCursor() {
  const view = editor.value?.view
  if (!view?.hasFocus() || view.composing) return
  const { $cursor } = view.state.selection
  if (!$cursor) return
  const { pos: end, parent, parentOffset } = $cursor
  return {
    end,
    container: view.dom.closest('.scroll') || view.dom,
    before: parent.textBetween(0, parentOffset, '', '\n'),
    after: parent.textBetween(parentOffset, Math.min(parentOffset + 1, parent.content.size), '', '\n'),
    rect: () => view.coordsAtPos(end),
    replace(start, text) {
      view.dispatch(closeHistory(view.state.tr).insertText(text, start, end).scrollIntoView())
    }
  }
}

function inCode() {
  return editor.value && codeSelection(editor.value.state)
}

defineExpose({ focus, focusEnd, insertPaths, insertText, skillCursor, dropPoint, inCode })

const tools = [
  ['一级标题', Heading1, 'heading', 'toggleHeading', { level: 1 }],
  ['二级标题', Heading2, 'heading', 'toggleHeading', { level: 2 }],
  ['三级标题', Heading3, 'heading', 'toggleHeading', { level: 3 }],
  ['粗体', Bold, 'bold', 'toggleBold'],
  ['斜体', Italic, 'italic', 'toggleItalic'],
  ['删除线', Strikethrough, 'strike', 'toggleStrike'],
  ['无序列表', List, 'bulletList', 'toggleBulletList'],
  ['有序列表', ListOrdered, 'orderedList', 'toggleOrderedList'],
  ['任务列表', ListChecks, 'taskList', 'toggleTaskList'],
  ['引用', Quote, 'blockquote', 'toggleBlockquote'],
  ['行内代码', Code, 'code', 'toggleCode']
]
</script>

<template>
  <div class="rich-body" :class="{ task }">
    <div v-if="editor" class="format" role="group" aria-label="正文格式">
      <button v-for="[label, icon, name, command, attrs] in tools" :key="label"
        :class="{ divider: ['bold', 'bulletList', 'code'].includes(name) }"
        type="button" :title="label" :aria-label="label" :aria-pressed="editor.isActive(name, attrs)"
        @mousedown.prevent @click="editor.chain().focus()[command](attrs).run()">
        <component :is="icon" :size="16" />
      </button>
      <button type="button" :title="editor.isActive('codeBlock') ? '取消多行代码块' : codeBlockTitle(task)"
        aria-label="多行代码块" :aria-pressed="editor.isActive('codeBlock')"
        @mousedown.prevent @click="insertCodeBlock"><SquareCode :size="16" /></button>
    </div>
    <div class="viewport">
      <EditorContent class="scroll" :class="{ empty: task && !modelValue }" :editor="editor"
        @scroll.passive="syncHandle" @copy.capture="copyOrCut" @cut.capture="copyOrCut" />
      <KeepHandle v-if="task && editor" v-bind="handle" :model-value="props.keepLines"
        :line-at-y="lineAtY" :scroller="scroller" @update:model-value="emit('update:keepLines', $event)" />
    </div>
  </div>
</template>

<style scoped>
.rich-body { display: flex; flex-direction: column; flex: 1; min-height: 0; min-width: 0; }
.format { display: flex; flex-wrap: wrap; gap: 2px; padding: 4px; background: var(--panel); border-radius: 7px; }
.format button { display: grid; place-items: center; color: var(--muted); width: 28px; height: 27px; border-radius: 5px; }
.format button:hover, .format button[aria-pressed=true] { color: var(--accent); background: var(--soft); }
.task { min-height: 180px; }
.task .format {
  padding: 7px 0; border-block: 1px solid var(--line);
  border-radius: 0; background: none; gap: 3px;
}
.task .format button {
  width: 32px; height: 32px; border-radius: 8px;
  color: #465977; position: relative;
}
.task .format button:hover, .task .format button[aria-pressed=true] { color: var(--accent); }
.task .divider { margin-left: 16px; }
.task .divider::before {
  content: ""; position: absolute; left: -10px; width: 1px; height: 17px;
  background: var(--line);
}
@container sheet (max-width: 440px) {
  .task .format { gap: 1px; }
  .task .format button { width: 28px; }
  .task .divider { margin-left: 10px; }
  .task .divider::before { left: -6px; }
}
@container sheet (max-width: 350px) {
  .task .format { flex-wrap: nowrap; overflow-x: auto; }
  .task .format button { flex-shrink: 0; }
  .task .format button:focus-visible { outline-offset: -2px; }
}
.viewport { display: contents; }
.task .viewport { display: flex; flex-direction: column; flex: 1; min-height: 0; position: relative; overflow: clip; }
.scroll { flex: 1; min-height: 0; overflow: auto; }
.scroll :deep(.tiptap) {
  --wails-drop-target: drop;
  min-height: 100%; padding: 12px 6px 24px 0; outline: none; user-select: text;
  font-size: 15px; line-height: 1.85; white-space: pre-wrap; overflow-wrap: anywhere;
}
.task .scroll :deep(.tiptap) { padding-top: 18px; line-height: 1.95; caret-color: var(--accent); }
.task .empty :deep(.tiptap > p:only-child::before) {
  content: "在这里编写提示词…"; color: var(--muted); opacity: .75;
  float: left; height: 0; pointer-events: none;
}
.scroll :deep(.wails-drop-target-active) { background: var(--soft); outline: 1px dashed var(--accent); outline-offset: -1px; }
.scroll :deep(p) { margin: 0; }
.scroll :deep(.image-path) {
  cursor: pointer; color: var(--accent); text-decoration: underline dotted;
  text-underline-offset: 3px; overflow-wrap: anywhere;
}
.scroll :deep(.image-path:hover) { background: var(--soft); text-decoration-style: solid; }
.scroll :deep(:is(h1,h2,h3,h4,h5,h6)) { line-height: 1.5; margin: .65em 0 .25em; }
.scroll :deep(h1) { font-size: 1.55em; }
.scroll :deep(h2) { font-size: 1.32em; }
.scroll :deep(h3) { font-size: 1.15em; }
.scroll :deep(:is(ul,ol)) { padding-left: 1.65em; margin: .25em 0; }
.scroll :deep(ul:not([data-type="taskList"])) { list-style: disc outside; }
.scroll :deep(li ul:not([data-type="taskList"])) { list-style-type: circle; }
.scroll :deep(li li ul:not([data-type="taskList"])) { list-style-type: square; }
.scroll :deep(ol) { list-style: decimal outside; padding-left: 2.25em; }
.scroll :deep(ul[data-type="taskList"]) { list-style: none; padding-left: 0; }
.scroll :deep(ul[data-type="taskList"] > li) { display: flex; gap: .5em; }
.scroll :deep(li[data-checked] > div) { flex: 1; min-width: 0; }
.scroll :deep(li[data-checked] > label) { display: flex; align-items: center; height: 1lh; cursor: pointer; }
.scroll :deep(li[data-checked] input[type="checkbox"]) {
  width: 1em; height: 1em; margin: 0; accent-color: var(--accent); cursor: pointer;
}
.scroll :deep(blockquote) { margin: .5em 0; border-left: 3px solid var(--accent); padding-left: 1em; color: var(--muted); }
.scroll :deep(code), .scroll :deep(pre) { font: .93em/1.65 Consolas, monospace; background: var(--panel); border-radius: 5px; padding: 2px 4px; }
.scroll :deep(pre) { padding: 12px; white-space: pre-wrap; margin: .5em 0; }
.scroll :deep(pre code) { font: inherit; padding: 0; }
.scroll :deep(a) { color: var(--accent); cursor: text; pointer-events: none; }
.scroll :deep(a[href^="http://" i]), .scroll :deep(a[href^="https://" i]) {
  cursor: pointer; pointer-events: auto;
}
</style>
