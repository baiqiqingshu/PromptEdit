import { Extension } from '@tiptap/core'
import { closeHistory } from '@tiptap/pm/history'
import { Plugin, TextSelection } from '@tiptap/pm/state'
import './codeBlockView.css'

// Keep StarterKit's schema, Markdown handlers and keymap. Only the editor DOM
// gets controls; folding must never change the document or its undo history.
const reveal = new WeakMap()

function revealCursor(view) {
  const { $cursor } = view.state.selection
  if ($cursor?.parent.type.name === 'codeBlock') {
    reveal.get(view.nodeDOM($cursor.before()))?.()
  }
}

function codeView(node, view, getPos, { languages, onResize }) {
  const dom = document.createElement('div')
  dom.className = 'rich-code-block'
  const bar = document.createElement('div')
  bar.className = 'rich-code-tools'
  bar.contentEditable = 'false'
  const toggle = document.createElement('button')
  const language = document.createElement('select')
  const count = document.createElement('span')
  const copy = document.createElement('button')
  toggle.type = copy.type = 'button'
  copy.textContent = '复制'
  copy.title = '复制完整代码'
  copy.setAttribute('aria-live', 'polite')
  language.setAttribute('aria-label', '代码语言')
  for (const { value, label } of languages) language.add(new Option(label, value))
  bar.append(toggle, language, count, copy)
  const pre = document.createElement('pre')
  const contentDOM = document.createElement('code')
  pre.append(contentDOM)
  dom.append(bar, pre)

  function sync() {
    const value = node.attrs.language ?? ''
    // Preserve an existing fence even if its language isn't in the menu.
    if (language.length > languages.length) language.remove(languages.length)
    language.value = value
    if (language.selectedIndex < 0) language.add(new Option(value, value, false, true))
    contentDOM.className = value ? `language-${value}` : ''
    count.textContent = `${node.textContent.split('\n').length} 行`
  }
  sync()

  function fold(collapsed) {
    dom.classList.toggle('collapsed', collapsed)
    toggle.textContent = collapsed ? '展开' : '折叠'
    toggle.setAttribute('aria-expanded', String(!collapsed))
  }
  fold(false)
  function expand() {
    if (!dom.classList.contains('collapsed')) return
    fold(false)
    onResize()
  }
  reveal.set(dom, expand)
  toggle.onclick = () => {
    if (!dom.classList.contains('collapsed')) {
      toggle.focus({ preventScroll: true })
      fold(true)
      onResize()
      return
    }
    expand()
    const start = getPos() + 1
    const { selection, tr } = view.state
    if (selection.from < start || selection.to > start + node.content.size) {
      view.dispatch(tr.setSelection(TextSelection.create(tr.doc, start)))
    }
    view.focus()
  }

  language.onchange = () => {
    const tr = view.state.tr.setNodeAttribute(getPos(), 'language', language.value || null)
    view.dispatch(closeHistory(tr))
  }

  let timer
  copy.onclick = async () => {
    const text = node.textContent
    try {
      if (window.runtime?.ClipboardSetText) {
        if (!await window.runtime.ClipboardSetText(text)) throw new Error()
      } else await navigator.clipboard.writeText(text)
      copy.textContent = '已复制'
    } catch {
      copy.textContent = '复制失败'
    }
    clearTimeout(timer)
    timer = setTimeout(() => { copy.textContent = '复制' }, 1500)
  }

  return {
    dom, contentDOM,
    stopEvent: event => bar.contains(event.target),
    ignoreMutation: mutation => mutation.type !== 'selection' && !contentDOM.contains(mutation.target),
    update(next) {
      if (next.type !== node.type) return false
      if (next !== node) {
        if (!next.content.eq(node.content)) expand()
        node = next
        sync()
      }
      return true
    },
    destroy() { clearTimeout(timer) }
  }
}

export const CodeBlockView = Extension.create({
  name: 'codeBlockView',
  addProseMirrorPlugins() {
    return [new Plugin({
      props: {
        nodeViews: {
          codeBlock: (node, view, getPos) => codeView(node, view, getPos, this.options)
        },
        handleDOMEvents: {
          focus(view) { revealCursor(view); return false }
        }
      },
      view: () => ({
        update(view, previous) {
          if (view.hasFocus() && !previous.selection.eq(view.state.selection)) revealCursor(view)
        }
      })
    })]
  }
})
