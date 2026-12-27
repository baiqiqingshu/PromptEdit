import { Extension } from '@tiptap/core'
import { Plugin } from '@tiptap/pm/state'
import { Decoration, DecorationSet } from '@tiptap/pm/view'
import { imagePath } from './imagePaths.js'

function pathDecorations(doc) {
  const decorations = []
  doc.descendants((node, pos) => {
    if (!node.isTextblock) return

    // A hard break occupies one document position, just like a code block newline.
    const text = node.textBetween(0, node.content.size, '', leaf =>
      leaf.type.name === 'hardBreak' ? '\n' : '\uFFFC'
    )
    let start = pos + 1
    for (const line of text.split('\n')) {
      const path = line.includes('\uFFFC') ? '' : imagePath(line)
      if (path) {
        const from = start + line.length - line.trimStart().length
        const to = start + line.trimEnd().length
        decorations.push(Decoration.inline(from, to, {
          'data-image-path': path,
          class: 'image-path',
          title: '点击预览图片'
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
