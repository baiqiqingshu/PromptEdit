import { Extension } from '@tiptap/core'
import { Plugin } from '@tiptap/pm/state'
import { Decoration, DecorationSet } from '@tiptap/pm/view'
import { lineTargets, targetAttributes } from './imagePaths.js'

function pathDecorations(doc) {
  const decorations = []
  doc.descendants((node, pos) => {
    if (!node.isTextblock) return

    // A hard break occupies one document position, just like a code block newline.
    const text = node.textBetween(0, node.content.size, '', leaf =>
      leaf.type.name === 'hardBreak' ? '\n' : '\uFFFC'
    )
    const link = node.type.schema.marks.link
    let start = 0
    for (const line of text.split('\n')) {
      for (const item of lineTargets(line)) {
        const from = start + item.from
        const to = start + item.to
        // A rendered Markdown link owns its label, even when the label looks like another URL.
        if (link && node.rangeHasMark(from, to, link)) continue
        decorations.push(Decoration.inline(pos + 1 + from, pos + 1 + to, {
          class: 'image-path',
          ...targetAttributes(item)
        }))
      }
      start += line.length + 1
    }
    return false
  })
  return DecorationSet.create(doc, decorations)
}

export const ImagePathDecoration = Extension.create({
  name: 'imagePathDecoration',
  addProseMirrorPlugins() {
    return [new Plugin({
      state: {
        init: (_, state) => pathDecorations(state.doc),
        apply: (tr, previous) => tr.docChanged ? pathDecorations(tr.doc) : previous
      },
      props: {
        decorations(state) { return this.getState(state) }
      }
    })]
  }
})
