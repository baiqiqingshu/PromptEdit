import { Marked } from 'marked'
import createDOMPurify from 'dompurify'
import core from 'highlight.js/lib/core'
import bash from 'highlight.js/lib/languages/bash'
import c from 'highlight.js/lib/languages/c'
import cpp from 'highlight.js/lib/languages/cpp'
import csharp from 'highlight.js/lib/languages/csharp'
import css from 'highlight.js/lib/languages/css'
import diff from 'highlight.js/lib/languages/diff'
import dos from 'highlight.js/lib/languages/dos'
import go from 'highlight.js/lib/languages/go'
import ini from 'highlight.js/lib/languages/ini'
import java from 'highlight.js/lib/languages/java'
import javascript from 'highlight.js/lib/languages/javascript'
import json from 'highlight.js/lib/languages/json'
import kotlin from 'highlight.js/lib/languages/kotlin'
import lua from 'highlight.js/lib/languages/lua'
import markdown from 'highlight.js/lib/languages/markdown'
import php from 'highlight.js/lib/languages/php'
import powershell from 'highlight.js/lib/languages/powershell'
import python from 'highlight.js/lib/languages/python'
import ruby from 'highlight.js/lib/languages/ruby'
import rust from 'highlight.js/lib/languages/rust'
import scss from 'highlight.js/lib/languages/scss'
import sql from 'highlight.js/lib/languages/sql'
import swift from 'highlight.js/lib/languages/swift'
import typescript from 'highlight.js/lib/languages/typescript'
import xml from 'highlight.js/lib/languages/xml'
import yaml from 'highlight.js/lib/languages/yaml'
import types from './previewTypes.json'

const grammars = {
  bash, c, cpp, csharp, css, diff, dos, go, ini, java, javascript, json, kotlin,
  lua, markdown, php, powershell, python, ruby, rust, scss, sql, swift, typescript, xml, yaml,
}
const hljs = core.newInstance()
const languages = new Set(Object.values(types))
for (const id of languages) {
  if (Object.hasOwn(grammars, id)) hljs.registerLanguage(id, grammars[id])
}

function escapeText(text) {
  return text.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;')
}

function highlight(text, language) {
  if (!languages.has(language) || language === 'plaintext') return escapeText(text)
  const result = hljs.highlight(text, { language, ignoreIllegals: true })
  return result.errorRaised ? escapeText(text) : result.value
}

// DOM 解析本身就可能发起资源请求。只输出固定标记，始终转义原始文本
// （包括 marked 在原生 HTML 标签内标为 escaped 的文本）。
const md = new Marked({
  gfm: true,
  renderer: {
    html({ text }) { return escapeText(text) },
    text({ tokens, text }) { return tokens ? this.parser.parseInline(tokens) : escapeText(text) },
    link({ tokens }) { return this.parser.parseInline(tokens) },
    image({ text }) { return escapeText(text) },
    checkbox({ checked }) { return checked ? '☑ ' : '☐ ' },
    code({ text, lang }) {
      const name = lang?.trim().split(/\s+/, 1)[0].toLowerCase() || ''
      const id = Object.hasOwn(types, name) ? types[name] : name
      return '<div class="snippet"><button type="button">复制</button>' +
        `<pre><code>${highlight(text, id)}</code></pre></div>`
    },
  },
})

const purifier = createDOMPurify(window)
const allowlist = {
  ALLOWED_TAGS: [
    'p', 'br', 'hr', 'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'blockquote',
    'ul', 'ol', 'li', 'strong', 'em', 'del', 'table', 'thead', 'tbody', 'tr',
    'th', 'td', 'pre', 'code', 'span', 'div', 'button',
  ],
  ALLOWED_ATTR: ['class', 'start', 'align', 'type'],
  ALLOW_DATA_ATTR: false,
  ALLOW_ARIA_ATTR: false,
}

// null 交给 Vue 文本插值，不把原文传给 v-html。
export function renderPreview(text, language) {
  if (text.length > 100000 || language === 'plaintext' || !languages.has(language)) return null
  try {
    if (!purifier.isSupported) return null
    const html = language === 'markdown' ? md.parse(text) : highlight(text, language)
    return purifier.sanitize(html, allowlist)
  } catch {
    return null
  }
}
