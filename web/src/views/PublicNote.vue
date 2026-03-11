<template>
  <div class="public-note">
    <header class="header">
      <router-link to="/" class="logo">LightNote</router-link>
      <router-link v-if="!token" to="/login" class="link">登录</router-link>
      <router-link v-else to="/space" class="link">我的空间</router-link>
    </header>
    <main class="main">
      <div v-if="loading" class="loading">加载中…</div>
      <p v-else-if="error" class="error">{{ error }}</p>
      <article v-else class="article">
        <h1 class="title">{{ note.title || '无标题' }}</h1>
        <p v-if="note.updated_at" class="meta">{{ formatTime(note.updated_at) }}</p>
        <div class="body">
          <MdPreview :body="note.body || ''" />
        </div>
      </article>
    </main>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { getToken } from '../api/auth'
import * as notesApi from '../api/notes'
import MdPreview from '../components/MdPreview.vue'

const route = useRoute()
const token = computed(() => getToken())
const note = ref({})
const loading = ref(true)
const error = ref('')

onMounted(async () => {
  const id = route.params.id
  if (!id) {
    error.value = '无效笔记'
    loading.value = false
    return
  }
  try {
    note.value = await notesApi.publicGetNote(id)
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
})

function formatTime(s) {
  if (!s) return ''
  return new Date(s).toLocaleString('zh-CN')
}
</script>

<style scoped>
.public-note {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: #1a1a1e;
}
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0.75rem 1.5rem;
  background: #25252a;
  border-bottom: 1px solid #3f3f46;
}
.logo, .link {
  color: #e4e4e7;
  text-decoration: none;
  font-weight: 600;
}
.link { font-weight: normal; color: #3b82f6; }
.main {
  flex: 1;
  padding: 2rem;
  max-width: 720px;
  margin: 0 auto;
  width: 100%;
}
.loading { color: #71717a; }
.error { color: #f87171; }
.article { color: #d4d4d8; }
.title { font-size: 1.5rem; margin: 0 0 0.5rem; color: #e4e4e7; }
.meta { font-size: 0.9rem; color: #71717a; margin: 0 0 1rem; }
.body { line-height: 1.65; }
</style>
