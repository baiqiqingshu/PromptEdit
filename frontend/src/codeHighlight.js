import { Extension } from '@tiptap/core'
import { Plugin } from '@tiptap/pm/state'
import { Decoration, DecorationSet } from '@tiptap/pm/view'
import core from 'highlight.js/lib/core'
import cpp from 'highlight.js/lib/languages/cpp'
import css from 'highlight.js/lib/languages/css'
import java from 'highlight.js/lib/languages/java'
import javascript from 'highlight.js/lib/languages/javascript'
import markdown from 'highlight.js/lib/languages/markdown'
import typescript from 'highlight.js/lib/languages/typescript'
import xml from 'highlight.js/lib/languages/xml'
import yaml from 'highlight.js/lib/languages/yaml'
import './codeHighlight.css'

const hljs = core.newInstance()
const grammars = { java, yaml, xml, typescript, cpp, markdown }
const autoLanguages = Object.keys(grammars)
for (const [name, grammar] of Object.entries(grammars)) hljs.registerLanguage(name, grammar)
// Embedded scripts and styles in HTML/Vue only.
hljs.registerLanguage('javascript', javascript)
hljs.registerLanguage('css', css)

export const codeLanguages = [
  ['', '自动识别'], ['java', 'Java'], ['yml', 'YML'], ['xml', 'XML'],
  ['ts', 'TypeScript'], ['html', 'HTML'], ['vue', 'Vue'], ['yaml', 'YAML'],
  ['h', '头文件 (.h)'], ['cpp', 'C++'], ['txt', '纯文本'], ['md', 'Markdown']
].map(([value, label]) => ({ value, label }))

const aliases = new Map(Object.entries({
  yml: 'yaml', ts: 'typescript', tsx: 'typescript',
  html: 'xml', htm: 'xml', xhtml: 'xml', vue: 'xml', vuejs: 'xml',
  h: 'cpp', hpp: 'cpp', hh: 'cpp', hxx: 'cpp', 'c++': 'cpp', cc: 'cpp', cxx: 'cpp',
  md: 'markdown', mdown: 'markdown', mkd: 'markdown'
}))

function highlight(text, language) {
  const id = String(language ?? '').trim().toLowerCase().replace(/^(?:language-|lang-)?\.?/, '')
  let name = aliases.get(id) ?? id
  if (!id || id === 'auto') {
    // Run the multi-grammar pass on a bounded sample, not the whole block.
    const detected = hljs.highlightAuto(text.slice(0, 2048), autoLanguages)
    if (text.length <= 2048 || !detected.language) return detected
    name = detected.language
  }
  if (Object.hasOwn(grammars, name)) return hljs.highlight(text, { language: name, ignoreIllegals: true })
}

function blockTokens(node) {
  if (!node.content.size || node.content.size > 50000) return []
  try {
    const text = node.textContent
    // Read highlight.js 11's token tree, never parse or inject its HTML.
    // Raw string lengths use the same UTF-16 offsets as ProseMirror.
    const root = highlight(text, node.attrs.language)?._emitter?.rootNode
    if (!root) return []
    const tokens = []
    let offset = 0
    function visit(part, scope) {
      if (typeof part === 'string') {
        const from = offset
        offset += part.length
        if (scope && offset > from) tokens.push({ from, to: offset, class: `code-hl-${scope}` })
        return
      }
      const kind = part.scope?.split('.')[0]
      if (kind && /^[a-z_-]+$/.test(kind)) scope = kind
      for (const child of part.children) visit(child, scope)
    }
    visit(root)
    return offset === text.length ? tokens : []
  } catch {
    // A grammar error or incompatible emitter must not interrupt editing.
    return []
  }
}

export const CodeHighlight = Extension.create({
  name: 'codeHighlight',
  addProseMirrorPlugins() {
    // Immutable nodes retain their relative tokens even if preceding text moves them.
    const cache = new WeakMap()
    function decorations(doc) {
      const spans = []
      doc.descendants((node, pos) => {
        if (node.type.name !== 'codeBlock') return !node.isTextblock
        if (!cache.has(node)) cache.set(node, blockTokens(node))
        for (const token of cache.get(node)) {
          spans.push(Decoration.inline(pos + 1 + token.from, pos + 1 + token.to, { class: token.class }))
        }
        return false
      })
      return DecorationSet.create(doc, spans)
    }
    return [new Plugin({
      state: {
        init: (_, state) => decorations(state.doc),
        apply: (tr, previous) => tr.docChanged ? decorations(tr.doc) : previous
      },
      props: {
        decorations(state) { return this.getState(state) }
      }
    })]
  }
})
