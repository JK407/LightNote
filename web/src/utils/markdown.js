import { marked } from 'marked'
import DOMPurify from 'dompurify'
import yaml from 'js-yaml'

const FRONTMATTER_RE = /^\s*---\r?\n([\s\S]*?)\r?\n---\r?\n([\s\S]*)$/

// 为 mermaid/flowchart 代码块加上 data-mermaid，便于预览稳定识别（不依赖 class 是否被 DOMPurify 保留）
marked.use({
  renderer: {
    code(code, infostring) {
      const lang = (infostring || '').trim().split(/\s/)[0] || ''
      const isMermaid = lang === 'mermaid' || lang === 'flowchart'
      const escaped = code.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;')
      const langClass = lang ? `language-${lang}` : ''
      const dataAttr = isMermaid ? ' data-mermaid=""' : ''
      return `<pre><code${langClass ? ` class="${langClass}"` : ''}${dataAttr}>${escaped}</code></pre>\n`
    },
  },
})

/**
 * 解析正文：若含 YAML frontmatter 则拆分为 { frontmatter, content }，否则 { frontmatter: null, content: body }
 */
export function parseFrontmatter(body) {
  if (!body || typeof body !== 'string') {
    return { frontmatter: null, content: body || '' }
  }
  const m = body.match(FRONTMATTER_RE)
  if (!m) return { frontmatter: null, content: body }
  try {
    const frontmatter = yaml.load(m[1], { schema: yaml.JSON_SCHEMA })
    return { frontmatter: frontmatter && typeof frontmatter === 'object' ? frontmatter : null, content: m[2] }
  } catch {
    return { frontmatter: null, content: body }
  }
}

/**
 * 将 Markdown 转为安全 HTML（用于预览）
 */
export function renderMarkdown(md) {
  if (!md) return ''
  const html = marked.parse(md, {
    gfm: true,
    breaks: true,
    async: false,
  })
  return DOMPurify.sanitize(html || '', { ADD_ATTR: ['target', 'data-mermaid'] })
}
