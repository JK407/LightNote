<template>
  <div class="md-preview" ref="previewRef">
    <div v-if="frontmatter && Object.keys(frontmatter).length" class="md-frontmatter">
      <div v-for="(val, key) in frontmatter" :key="key" class="md-frontmatter-row">
        <span class="md-frontmatter-key">{{ key }}</span>
        <span class="md-frontmatter-val">{{ formatVal(val) }}</span>
      </div>
    </div>
    <div class="md-body" v-html="safeHtml"></div>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { parseFrontmatter, renderMarkdown } from '../utils/markdown'
import { authHeaders } from '../api/auth'
import mermaid from 'mermaid'

const props = defineProps({
  body: { type: String, default: '' },
})

const parsed = computed(() => parseFrontmatter(props.body))
const frontmatter = computed(() => parsed.value.frontmatter)
const safeHtml = computed(() => renderMarkdown(parsed.value.content))
const previewRef = ref(null)
const blobUrls = ref([])

function formatVal(v) {
  if (v === null || v === undefined) return ''
  if (Array.isArray(v)) return v.join(', ')
  if (typeof v === 'object') return JSON.stringify(v)
  return String(v)
}

function renderMermaid(container) {
  const bodyEl = container.querySelector('.md-body')
  const root = bodyEl || container
  const blocks = root.querySelectorAll('pre code[data-mermaid], pre code.language-mermaid, pre code.language-flowchart')
  if (!blocks.length) return
  mermaid.initialize({
    startOnLoad: false,
    theme: 'dark',
    securityLevel: 'loose',
    flowchart: { useMaxWidth: true },
    // 不在 DOM 中插入 "Syntax error" 图，由本组件统一显示错误提示
    suppressErrorRendering: true,
  })
  blocks.forEach((block) => {
    let code = (block.textContent || '').trim()
    if (!code) return
    const isFlowchart = block.classList.contains('language-flowchart')
    if (isFlowchart && !/^\s*flowchart\s+/i.test(code)) {
      code = 'flowchart TD\n' + code
    }
    const id = 'mermaid-' + Math.random().toString(36).slice(2, 10)
    const wrapper = document.createElement('div')
    wrapper.className = 'mermaid-wrapper'
    wrapper.id = id
    block.parentElement.replaceWith(wrapper)
    mermaid.render(id, code).then(({ svg }) => {
      wrapper.innerHTML = svg
    }).catch((err) => {
      const msg = (err?.message || String(err)).trim()
      const hint = /syntax|text|parse/i.test(msg)
        ? ' 提示：节点文字若含括号、方括号等，请用双引号包裹，如 A["文字(括号)"]'
        : ''
      wrapper.innerHTML = `<pre class="mermaid-error">Mermaid 渲染失败：${escapeHtml(msg)}${escapeHtml(hint)}</pre>`
    })
  })
}

function escapeHtml(s) {
  const div = document.createElement('div')
  div.textContent = s
  return div.innerHTML
}

async function loadAuthImages(container) {
  blobUrls.value.forEach((u) => URL.revokeObjectURL(u))
  blobUrls.value = []
  const bodyEl = container.querySelector('.md-body')
  const root = bodyEl || container
  const imgs = root.querySelectorAll('img[src^="/api/attachments/"]')
  for (const img of imgs) {
    const url = img.getAttribute('src')
    if (!url) continue
    try {
      const res = await fetch(url, { headers: authHeaders() })
      if (!res.ok) continue
      const blob = await res.blob()
      const blobUrl = URL.createObjectURL(blob)
      blobUrls.value.push(blobUrl)
      img.src = blobUrl
    } catch {
      img.alt = img.alt || '(加载失败)'
    }
  }
}

function runAfterRender() {
  if (!previewRef.value) return
  renderMermaid(previewRef.value)
  loadAuthImages(previewRef.value)
}

watch(
  () => props.body,
  () => {
    nextTick(() => {
      nextTick(runAfterRender)
    })
  },
  { immediate: false }
)

onMounted(() => {
  nextTick(() => nextTick(runAfterRender))
})

onUnmounted(() => {
  blobUrls.value.forEach((u) => URL.revokeObjectURL(u))
  blobUrls.value = []
})
</script>

<style scoped>
.md-preview {
  min-height: 120px;
}
.md-frontmatter {
  padding: 0.75rem 1rem;
  margin-bottom: 1rem;
  background: #1a1a1e;
  border: 1px solid #2e2e33;
  border-radius: 8px;
  font-size: 0.85rem;
}
.md-frontmatter-row {
  display: flex;
  gap: 0.75rem;
  padding: 0.2rem 0;
}
.md-frontmatter-key {
  color: #71717a;
  min-width: 6rem;
}
.md-frontmatter-val {
  color: #d4d4d8;
}
.md-body {
  line-height: 1.65;
  color: #d4d4d8;
}
.md-body :deep(h1) { font-size: 1.5rem; margin: 1rem 0 0.5rem; font-weight: 600; }
.md-body :deep(h2) { font-size: 1.25rem; margin: 0.9rem 0 0.45rem; font-weight: 600; }
.md-body :deep(h3) { font-size: 1.1rem; margin: 0.75rem 0 0.4rem; font-weight: 600; }
.md-body :deep(p) { margin: 0.5rem 0; }
.md-body :deep(ul), .md-body :deep(ol) { margin: 0.5rem 0; padding-left: 1.5rem; }
.md-body :deep(blockquote) {
  margin: 0.5rem 0;
  padding: 0.4rem 0 0.4rem 1rem;
  border-left: 3px solid #3f3f46;
  color: #a1a1aa;
}
.md-body :deep(pre) {
  margin: 0.75rem 0;
  padding: 1rem;
  background: #0d0d0f;
  border-radius: 6px;
  overflow: auto;
  font-size: 0.875rem;
}
.md-body :deep(code) {
  font-family: ui-monospace, monospace;
  font-size: 0.9em;
}
.md-body :deep(pre code) {
  padding: 0;
  background: none;
}
.md-body :deep(table) {
  border-collapse: collapse;
  width: 100%;
  margin: 0.75rem 0;
  font-size: 0.9rem;
}
.md-body :deep(th), .md-body :deep(td) {
  border: 1px solid #3f3f46;
  padding: 0.4rem 0.6rem;
  text-align: left;
}
.md-body :deep(th) { background: #1f1f23; color: #e4e4e7; }
.md-body :deep(img) {
  max-width: 100%;
  max-height: 400px;
  height: auto;
  border-radius: 6px;
  display: block;
}
.md-body :deep(.mermaid-wrapper) {
  margin: 1rem 0;
  display: flex;
  justify-content: center;
  background: #0d0d0f;
  border-radius: 8px;
  padding: 1rem;
  overflow: auto;
}
.md-body :deep(.mermaid-wrapper svg) {
  max-width: 100%;
}
.md-body :deep(.mermaid-error) {
  color: #f87171;
  font-size: 0.9rem;
  margin: 0;
}
</style>
