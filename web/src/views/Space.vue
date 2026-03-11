<template>
  <div class="space">
    <header class="header">
      <span class="logo">LightNote</span>
      <span class="user">{{ user?.username }}</span>
      <a v-if="user?.username" :href="'/u/' + user.username" target="_blank" class="link-public">公开页</a>
      <button class="logout" @click="logout">退出</button>
    </header>
    <main class="main">
      <aside class="sidebar">
        <div class="sidebar-head">
          <button class="btn-primary" @click="newNote">新建笔记</button>
        </div>
        <p v-if="!dataKey" class="tip">请重新登录以使用笔记（加密）</p>
        <ul v-else class="note-list">
          <li
            v-for="n in notes"
            :key="n.id"
            :class="{ active: currentId === n.id }"
            @click="openNote(n.id)"
          >
            <span class="note-title">{{ n.title || '无标题' }}</span>
            <span class="note-time">{{ formatTime(n.updated_at) }}</span>
          </li>
          <li v-if="notes.length === 0 && !loading" class="empty">暂无笔记</li>
        </ul>
      </aside>
      <section class="editor-pane">
        <template v-if="!dataKey">
          <p class="welcome">笔记已端到端加密，请重新登录以获取解密密钥。</p>
        </template>
        <template v-else>
          <div v-if="openNoteIds.length === 0 && !editingNew" class="welcome">
            <p>点击左侧「新建笔记」或选择一篇笔记开始编辑；可同时打开多篇，通过标签切换。</p>
          </div>
          <template v-else>
            <div v-if="openNoteIds.length > 0 || editingNew" class="doc-tabs">
              <template v-for="id in openNoteIds" :key="id">
                <div
                  :class="['doc-tab', { active: currentId === id }]"
                  @click="switchTab(id)"
                >
                  <span class="doc-tab-title">{{ noteTabTitle(id) }}</span>
                  <button type="button" class="doc-tab-close" aria-label="关闭" @click.stop="closeTab(id)">×</button>
                </div>
              </template>
              <div v-if="editingNew" :class="['doc-tab', 'doc-tab-new', { active: currentId === null }]" @click="focusNewNote">
                <span class="doc-tab-title">新笔记</span>
              </div>
            </div>
          <form class="form" @submit.prevent="save">
            <input v-model="form.title" class="form-title" placeholder="标题" />
            <div class="editor-view-tabs">
              <button type="button" :class="{ active: viewMode === 'edit' }" @click="viewMode = 'edit'">编辑</button>
              <button type="button" :class="{ active: viewMode === 'preview' }" @click="viewMode = 'preview'">预览</button>
              <button type="button" :class="{ active: viewMode === 'split' }" @click="viewMode = 'split'">分栏</button>
              <input ref="fileInputRef" type="file" accept="image/*" class="hidden-file" @change="onFileSelect" />
              <button v-if="currentId" type="button" class="btn-insert-img" @click="fileInputRef?.click()">插入图片</button>
            </div>
            <div class="editor-body-wrap" :class="viewMode">
              <textarea
                ref="bodyInputRef"
                v-show="viewMode === 'edit' || viewMode === 'split'"
                v-model="form.body"
                class="form-body"
                placeholder="支持 Markdown、Mermaid、YAML frontmatter；粘贴或「插入图片」可上传图片"
                @paste="onPaste"
              ></textarea>
              <div v-show="viewMode === 'preview' || viewMode === 'split'" class="form-preview">
                <MdPreview :body="form.body" />
              </div>
            </div>
            <label class="form-public">
              <input type="checkbox" v-model="form.is_public" />
              公开
            </label>
            <div class="form-actions">
              <button type="submit" :disabled="saving">保存</button>
              <button type="button" class="btn-ghost" @click="cancel">取消</button>
              <button v-if="currentId" type="button" class="btn-ghost" @click="toggleHistory">{{ showHistory ? '收起历史' : '历史版本' }}</button>
              <button v-if="currentId" type="button" class="btn-danger" @click="del">删除</button>
            </div>
            <p v-if="error" class="error">{{ error }}</p>
            <!-- 历史版本面板 -->
            <div v-if="currentId && showHistory" class="history-panel">
              <div class="history-panel-head">
                <span class="history-panel-icon">🕐</span>
                <span class="history-panel-title">历史版本</span>
                <span class="history-panel-hint">按时间倒序，点击查看内容</span>
              </div>
              <div v-if="historyLoading" class="history-loading">
                <span class="history-loading-dot"></span>
                <span class="history-loading-dot"></span>
                <span class="history-loading-dot"></span>
                <span>加载中…</span>
              </div>
              <div v-else class="history-content">
                <ul class="history-list">
                  <li
                    v-for="(h, i) in history"
                    :key="h.key"
                    :class="{ active: historyDetail?.key === h.key }"
                    @click="viewHistory(h.key)"
                  >
                    <span class="history-list-index">{{ history.length - i }}</span>
                    <span class="history-list-time">{{ formatTime(h.created_at) }}</span>
                    <span class="history-list-key">{{ h.key }}</span>
                  </li>
                </ul>
                <p v-if="history.length === 0" class="history-empty">暂无历史记录，保存后将在此显示版本</p>
                <div v-else-if="!historyDetail" class="history-placeholder">
                  <span class="history-placeholder-icon">📄</span>
                  <p>点击左侧版本查看内容</p>
                </div>
                <div v-else class="history-detail">
                  <div class="history-detail-head">
                    <h4 class="history-detail-title">{{ historyDetail.title || '无标题' }}</h4>
                    <span class="history-detail-meta">{{ formatTime(historyDetail.created_at) }} · {{ historyDetail.key }}</span>
                  </div>
                  <div class="history-detail-body-wrap">
                    <pre class="history-detail-body">{{ historyDetail.body || '（无正文）' }}</pre>
                  </div>
                  <div class="history-detail-actions">
                    <button type="button" class="btn-revert" :disabled="reverting" @click="doRevert(historyDetail.key)">
                      {{ reverting ? '回滚中…' : '回滚到此版本' }}
                    </button>
                    <button type="button" class="btn-ghost" @click="historyDetail = null">关闭预览</button>
                  </div>
                </div>
              </div>
            </div>
          </form>
          </template>
        </template>
      </section>
    </main>
  </div>
</template>

<script setup>
import { ref, onMounted, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { me, setToken, setDataKey, getDataKey } from '../api/auth'
import * as notesApi from '../api/notes'
import MdPreview from '../components/MdPreview.vue'

const router = useRouter()
const user = ref(null)
const dataKey = ref(getDataKey())
const notes = ref([])
const loading = ref(false)
const openNoteIds = ref([])
const noteCache = ref({})
const currentId = ref(null)
const editingNew = ref(false)
const form = ref({ title: '', body: '', is_public: false })
const saving = ref(false)
const error = ref('')
const viewMode = ref('split')
const showHistory = ref(false)
const history = ref([])
const historyLoading = ref(false)
const historyDetail = ref(null)
const reverting = ref(false)
const fileInputRef = ref(null)
const bodyInputRef = ref(null)
const uploading = ref(false)

onMounted(async () => {
  try {
    user.value = await me()
  } catch {
    setToken(null)
    setDataKey(null)
    router.push('/login')
    return
  }
  dataKey.value = getDataKey()
  if (dataKey.value) loadList()
})

function loadList() {
  loading.value = true
  notesApi.list().then((list) => {
    notes.value = list
  }).catch(() => {
    notes.value = []
  }).finally(() => {
    loading.value = false
  })
}

function formatTime(s) {
  if (!s) return ''
  const d = new Date(s)
  return d.toLocaleDateString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

function newNote() {
  saveCurrentToCache()
  currentId.value = null
  editingNew.value = true
  form.value = { title: '', body: '', is_public: false }
  error.value = ''
  showHistory.value = false
}

function noteTabTitle(id) {
  const n = notes.value.find((x) => x.id === id)
  if (n) return n.title || '无标题'
  const c = noteCache.value[id]
  return c?.title || '无标题'
}

function saveCurrentToCache() {
  if (currentId.value) {
    noteCache.value[currentId.value] = { ...form.value }
  }
}

function switchTab(id) {
  saveCurrentToCache()
  currentId.value = id
  editingNew.value = false
  form.value = { ...(noteCache.value[id] || { title: '', body: '', is_public: false }) }
  showHistory.value = false
  historyDetail.value = null
  history.value = []
  error.value = ''
}

function focusNewNote() {
  saveCurrentToCache()
  currentId.value = null
  editingNew.value = true
  form.value = { title: '', body: '', is_public: false }
  showHistory.value = false
  error.value = ''
}

function closeTab(id) {
  openNoteIds.value = openNoteIds.value.filter((x) => x !== id)
  delete noteCache.value[id]
  if (currentId.value === id) {
    if (openNoteIds.value.length) {
      const nextId = openNoteIds.value[0]
      currentId.value = nextId
      editingNew.value = false
      form.value = { ...(noteCache.value[nextId] || {}) }
      if (!noteCache.value[nextId]) notesApi.get(nextId).then((n) => { form.value = { title: n.title, body: n.body || '', is_public: n.is_public }; noteCache.value[nextId] = { ...form.value } })
    } else {
      currentId.value = null
      editingNew.value = false
      form.value = { title: '', body: '', is_public: false }
    }
  }
  showHistory.value = false
  historyDetail.value = null
}

function openNote(id) {
  if (!openNoteIds.value.includes(id)) openNoteIds.value.push(id)
  editingNew.value = false
  showHistory.value = false
  historyDetail.value = null
  history.value = []
  error.value = ''
  if (noteCache.value[id]) {
    currentId.value = id
    form.value = { ...noteCache.value[id] }
    return
  }
  currentId.value = id
  form.value = { title: '…', body: '', is_public: false }
  notesApi.get(id).then((n) => {
    const data = { title: n.title, body: n.body || '', is_public: n.is_public }
    noteCache.value[id] = data
    if (currentId.value === id) form.value = { ...data }
  }).catch((e) => {
    error.value = e.message
    if (currentId.value === id) form.value = { title: '', body: '', is_public: false }
  })
}

function toggleHistory() {
  showHistory.value = !showHistory.value
  if (showHistory.value && history.value.length === 0) loadHistory()
}

function loadHistory() {
  if (!currentId.value) return
  historyLoading.value = true
  notesApi.historyList(currentId.value).then((list) => {
    history.value = list
  }).catch(() => {
    history.value = []
  }).finally(() => {
    historyLoading.value = false
  })
}

function viewHistory(key) {
  if (!currentId.value) return
  notesApi.getHistory(currentId.value, key).then((data) => {
    historyDetail.value = data
  }).catch((e) => {
    error.value = e.message
  })
}

async function doRevert(key) {
  if (!currentId.value || !key || !confirm('确定回滚到此版本？当前内容将被替换。')) return
  reverting.value = true
  error.value = ''
  try {
    await notesApi.revert(currentId.value, key)
    historyDetail.value = null
    const n = await notesApi.get(currentId.value)
    form.value = { title: n.title, body: n.body || '', is_public: n.is_public }
    loadHistory()
  } catch (e) {
    error.value = e.message || '回滚失败'
  } finally {
    reverting.value = false
  }
}

function cancel() {
  if (editingNew.value) {
    editingNew.value = false
    form.value = { title: '', body: '', is_public: false }
  } else if (currentId.value) {
    saveCurrentToCache()
    currentId.value = openNoteIds.value[0] ?? null
    if (currentId.value) form.value = { ...(noteCache.value[currentId.value] || {}) }
    else form.value = { title: '', body: '', is_public: false }
  }
  error.value = ''
  showHistory.value = false
}

async function save() {
  error.value = ''
  saving.value = true
  try {
    if (currentId.value) {
      await notesApi.update(currentId.value, {
        title: form.value.title,
        body: form.value.body,
        is_public: form.value.is_public,
      })
      if (form.value.is_public) {
        await notesApi.publish(currentId.value, { title: form.value.title, body: form.value.body })
      }
      noteCache.value[currentId.value] = { ...form.value }
      loadList()
      cancel()
    } else {
      const created = await notesApi.create({
        title: form.value.title,
        body: form.value.body,
        is_public: form.value.is_public,
      })
      if (!openNoteIds.value.includes(created.id)) openNoteIds.value.push(created.id)
      noteCache.value[created.id] = { ...form.value }
      currentId.value = created.id
      editingNew.value = false
      if (form.value.is_public) {
        await notesApi.publish(created.id, { title: form.value.title, body: form.value.body })
      }
      await loadList()
    }
  } catch (e) {
    error.value = e.message || '保存失败'
  } finally {
    saving.value = false
  }
}

async function del() {
  if (!currentId.value || !confirm('确定删除这篇笔记？')) return
  const id = currentId.value
  try {
    await notesApi.remove(id)
    openNoteIds.value = openNoteIds.value.filter((x) => x !== id)
    delete noteCache.value[id]
    if (openNoteIds.value.length) {
      currentId.value = openNoteIds.value[0]
      form.value = { ...(noteCache.value[currentId.value] || {}) }
      if (!noteCache.value[currentId.value]) notesApi.get(currentId.value).then((n) => { form.value = { title: n.title, body: n.body || '', is_public: n.is_public }; noteCache.value[currentId.value] = { ...form.value } })
    } else {
      currentId.value = null
      form.value = { title: '', body: '', is_public: false }
    }
    editingNew.value = false
    showHistory.value = false
    loadList()
  } catch (e) {
    error.value = e.message || '删除失败'
  }
}

function insertAtCursor(md) {
  const el = bodyInputRef.value
  if (!el) {
    form.value.body = (form.value.body || '') + md
    return
  }
  const start = el.selectionStart
  const end = el.selectionEnd
  const text = form.value.body || ''
  const before = text.slice(0, start)
  const after = text.slice(end)
  form.value.body = before + md + after
  nextTick(() => {
    el.focus()
    const newPos = start + md.length
    el.setSelectionRange(newPos, newPos)
  })
}

async function uploadAndInsert(files) {
  if (!currentId.value || !files.length) return
  uploading.value = true
  error.value = ''
  try {
    for (const file of files) {
      if (!file.type.startsWith('image/')) continue
      const { url } = await notesApi.uploadAttachment(currentId.value, file)
      insertAtCursor(`\n![](${url})\n`)
    }
  } catch (e) {
    error.value = e.message || '上传失败'
  } finally {
    uploading.value = false
    if (fileInputRef.value) fileInputRef.value.value = ''
  }
}

function onFileSelect(e) {
  const files = e.target.files
  if (files?.length) uploadAndInsert(Array.from(files))
}

function onPaste(e) {
  const items = e.clipboardData?.items
  if (!items) return
  const files = []
  for (const item of items) {
    if (item.kind === 'file' && item.type.startsWith('image/')) files.push(item.getAsFile())
  }
  if (files.length && currentId.value) {
    e.preventDefault()
    uploadAndInsert(files)
  }
}

function logout() {
  setToken(null)
  setDataKey(null)
  router.push('/login')
}
</script>

<style scoped>
.space {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}
.header {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 0.75rem 1.5rem;
  background: #25252a;
  border-bottom: 1px solid #3f3f46;
}
.logo {
  font-weight: 600;
  font-size: 1.25rem;
}
.user {
  flex: 1;
  color: #a1a1aa;
  font-size: 0.9rem;
}
.link-public {
  color: #3b82f6;
  font-size: 0.9rem;
  text-decoration: none;
  margin-right: 0.5rem;
}
.link-public:hover { text-decoration: underline; }
.logout {
  padding: 0.5rem 1rem;
  border: 1px solid #3f3f46;
  border-radius: 6px;
  background: transparent;
  color: #e4e4e7;
  cursor: pointer;
  font-size: 0.9rem;
}
.logout:hover {
  background: #3f3f46;
}
.main {
  flex: 1;
  display: flex;
  min-height: 0;
}
.sidebar {
  width: 260px;
  border-right: 1px solid #3f3f46;
  display: flex;
  flex-direction: column;
  background: #1f1f23;
}
.sidebar-head {
  padding: 0.75rem;
}
.btn-primary {
  width: 100%;
  padding: 0.5rem 1rem;
  border: none;
  border-radius: 6px;
  background: #3b82f6;
  color: #fff;
  cursor: pointer;
  font-size: 0.9rem;
}
.btn-primary:hover {
  background: #2563eb;
}
.tip {
  padding: 0.75rem;
  color: #f59e0b;
  font-size: 0.85rem;
}
.note-list {
  list-style: none;
  margin: 0;
  padding: 0;
  overflow: auto;
}
.note-list li {
  padding: 0.6rem 0.75rem;
  border-bottom: 1px solid #2a2a2e;
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
}
.note-list li:hover {
  background: #25252a;
}
.note-list li.active {
  background: #3f3f46;
}
.note-title {
  font-size: 0.95rem;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.note-time {
  font-size: 0.75rem;
  color: #71717a;
}
.note-list li.empty {
  cursor: default;
  color: #71717a;
  font-size: 0.9rem;
}
.editor-pane {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
}
.editor-pane .form {
  overflow: auto;
  padding: 1.5rem;
  flex: 1;
}
.doc-tabs {
  display: flex;
  align-items: center;
  gap: 0;
  padding: 0 1rem 0 0;
  background: #1f1f23;
  border-bottom: 1px solid #2e2e33;
  overflow-x: auto;
  flex-shrink: 0;
}
.doc-tab {
  display: flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.5rem 0.75rem;
  font-size: 0.875rem;
  color: #a1a1aa;
  cursor: pointer;
  border-right: 1px solid #2a2a2e;
  white-space: nowrap;
  max-width: 160px;
  min-width: 0;
}
.doc-tab:hover {
  background: #25252a;
  color: #e4e4e7;
}
.doc-tab.active {
  background: #25252a;
  color: #e4e4e7;
}
.doc-tab-title {
  overflow: hidden;
  text-overflow: ellipsis;
}
.doc-tab-close {
  flex-shrink: 0;
  width: 1.25rem;
  height: 1.25rem;
  padding: 0;
  border: none;
  background: transparent;
  color: #71717a;
  font-size: 1.1rem;
  line-height: 1;
  cursor: pointer;
  border-radius: 2px;
}
.doc-tab-close:hover {
  color: #e4e4e7;
  background: #3f3f46;
}
.doc-tab-new {
  color: #3b82f6;
}
.doc-tab-new.active {
  color: #60a5fa;
}
.welcome {
  padding: 1.5rem;
  color: #a1a1aa;
  max-width: 480px;
}
.form {
  max-width: 900px;
}
.editor-view-tabs {
  display: flex;
  gap: 0.25rem;
  margin-bottom: 0.5rem;
}
.editor-view-tabs button {
  padding: 0.35rem 0.75rem;
  border: 1px solid #3f3f46;
  border-radius: 6px;
  background: transparent;
  color: #a1a1aa;
  font-size: 0.85rem;
  cursor: pointer;
}
.editor-view-tabs button:hover {
  color: #e4e4e7;
  background: #25252a;
}
.editor-view-tabs button.active {
  background: #3f3f46;
  color: #e4e4e7;
  border-color: #52525b;
}
.hidden-file {
  display: none;
}
.btn-insert-img {
  margin-left: auto;
  padding: 0.35rem 0.75rem;
  border: 1px solid #3f3f46;
  border-radius: 6px;
  background: transparent;
  color: #a1a1aa;
  font-size: 0.85rem;
  cursor: pointer;
}
.btn-insert-img:hover {
  color: #e4e4e7;
  background: #25252a;
}
.editor-body-wrap {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  min-height: 320px;
}
.editor-body-wrap.split {
  flex-direction: row;
}
.editor-body-wrap.split .form-body,
.editor-body-wrap.split .form-preview {
  flex: 1;
  min-width: 0;
  min-height: 360px;
}
.editor-body-wrap .form-preview {
  padding: 1rem;
  border: 1px solid #3f3f46;
  border-radius: 8px;
  background: #18181b;
  overflow: auto;
}
.form-title {
  width: 100%;
  padding: 0.5rem 0;
  margin-bottom: 0.5rem;
  border: none;
  border-bottom: 1px solid #3f3f46;
  background: transparent;
  color: #e4e4e7;
  font-size: 1.25rem;
}
.form-body {
  width: 100%;
  min-height: 320px;
  padding: 0.75rem 1rem;
  border: 1px solid #3f3f46;
  border-radius: 8px;
  background: #18181b;
  color: #e4e4e7;
  font-size: 0.95rem;
  resize: vertical;
  font-family: ui-monospace, 'SF Mono', monospace;
  line-height: 1.5;
}
.form-body::placeholder {
  color: #52525b;
}
.form-public {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  color: #a1a1aa;
  font-size: 0.9rem;
  margin-bottom: 1rem;
}
.form-actions {
  display: flex;
  gap: 0.5rem;
}
.form-actions button {
  padding: 0.5rem 1rem;
  border-radius: 6px;
  font-size: 0.9rem;
  cursor: pointer;
}
.form-actions button[type="submit"] {
  border: none;
  background: #3b82f6;
  color: #fff;
}
.form-actions button[type="submit"]:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
.btn-ghost {
  border: 1px solid #3f3f46;
  background: transparent;
  color: #e4e4e7;
}
.btn-danger {
  border: 1px solid #dc2626;
  background: transparent;
  color: #f87171;
}
.error {
  color: #f87171;
  font-size: 0.9rem;
  margin-top: 0.5rem;
}
/* ---------- 历史版本面板 ---------- */
.history-panel {
  margin-top: 1.75rem;
  padding: 1.25rem 1.5rem;
  background: linear-gradient(180deg, #1c1c20 0%, #18181b 100%);
  border: 1px solid #2e2e33;
  border-radius: 12px;
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.25);
}
.history-panel-head {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-bottom: 1rem;
  padding-bottom: 0.75rem;
  border-bottom: 1px solid #2e2e33;
}
.history-panel-icon {
  font-size: 1.1rem;
  opacity: 0.9;
}
.history-panel-title {
  font-size: 0.95rem;
  font-weight: 600;
  color: #e4e4e7;
}
.history-panel-hint {
  margin-left: auto;
  font-size: 0.8rem;
  color: #71717a;
}
.history-content {
  display: grid;
  grid-template-columns: minmax(0, 280px) 1fr;
  gap: 1.25rem;
  min-height: 120px;
}
@media (max-width: 720px) {
  .history-content {
    grid-template-columns: 1fr;
  }
}
.history-loading {
  grid-column: 1 / -1;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 1rem 0;
  color: #71717a;
  font-size: 0.9rem;
}
.history-loading-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #3b82f6;
  animation: history-dot 0.8s ease-in-out infinite;
}
.history-loading-dot:nth-child(2) { animation-delay: 0.15s; }
.history-loading-dot:nth-child(3) { animation-delay: 0.3s; }
@keyframes history-dot {
  0%, 100% { opacity: 0.4; transform: scale(0.9); }
  50% { opacity: 1; transform: scale(1); }
}
.history-list {
  list-style: none;
  margin: 0;
  padding: 0;
  max-height: 280px;
  overflow: auto;
  border-radius: 8px;
  background: #151518;
  border: 1px solid #2a2a2e;
}
.history-list::-webkit-scrollbar {
  width: 6px;
}
.history-list::-webkit-scrollbar-thumb {
  background: #3f3f46;
  border-radius: 3px;
}
.history-list li {
  padding: 0.65rem 0.85rem;
  cursor: pointer;
  display: grid;
  grid-template-columns: 1.25rem 1fr auto;
  gap: 0.6rem;
  align-items: center;
  font-size: 0.85rem;
  border-bottom: 1px solid #222225;
  transition: background 0.15s ease;
}
.history-list li:last-child {
  border-bottom: none;
}
.history-list li:hover {
  background: #1e1e22;
}
.history-list li.active {
  background: #252530;
  box-shadow: inset 3px 0 0 #3b82f6;
}
.history-list-index {
  font-weight: 600;
  color: #71717a;
  font-variant-numeric: tabular-nums;
}
.history-list-time {
  color: #d4d4d8;
  font-weight: 500;
}
.history-list-key {
  font-family: ui-monospace, 'SF Mono', monospace;
  font-size: 0.75rem;
  color: #52525b;
}
.history-empty {
  grid-column: 1 / -1;
  padding: 1.5rem;
  text-align: center;
  color: #71717a;
  font-size: 0.9rem;
  background: #151518;
  border-radius: 8px;
  border: 1px dashed #2e2e33;
}
.history-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  padding: 2rem;
  background: #151518;
  border: 1px solid #2a2a2e;
  border-radius: 10px;
  color: #52525b;
  font-size: 0.9rem;
}
.history-placeholder-icon {
  font-size: 1.75rem;
  opacity: 0.6;
}
.history-detail {
  padding: 1.25rem;
  background: #151518;
  border: 1px solid #2e2e33;
  border-radius: 10px;
  display: flex;
  flex-direction: column;
  gap: 1rem;
  min-height: 200px;
}
.history-detail-head {
  flex-shrink: 0;
}
.history-detail-title {
  margin: 0 0 0.35rem;
  font-size: 1rem;
  font-weight: 600;
  color: #e4e4e7;
  line-height: 1.35;
}
.history-detail-meta {
  font-size: 0.78rem;
  color: #71717a;
}
.history-detail-body-wrap {
  flex: 1;
  min-height: 0;
  overflow: auto;
  border-radius: 6px;
  background: #0d0d0f;
  border: 1px solid #252528;
}
.history-detail-body {
  margin: 0;
  padding: 1rem;
  white-space: pre-wrap;
  word-break: break-word;
  font-size: 0.875rem;
  line-height: 1.55;
  color: #a1a1aa;
}
.history-detail-actions {
  display: flex;
  gap: 0.5rem;
  flex-shrink: 0;
}
.btn-revert {
  padding: 0.5rem 1rem;
  border: none;
  border-radius: 6px;
  background: #3b82f6;
  color: #fff;
  font-size: 0.9rem;
  cursor: pointer;
}
.btn-revert:hover:not(:disabled) {
  background: #2563eb;
}
.btn-revert:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}
</style>
