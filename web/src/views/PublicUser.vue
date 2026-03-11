<template>
  <div class="public-user">
    <header class="header">
      <router-link to="/" class="logo">LightNote</router-link>
      <router-link v-if="!token" to="/login" class="link">登录</router-link>
      <router-link v-else to="/space" class="link">我的空间</router-link>
    </header>
    <main class="main">
      <h1 class="username">{{ username }} 的公开笔记</h1>
      <div v-if="loading" class="loading">加载中…</div>
      <p v-else-if="error" class="error">{{ error }}</p>
      <ul v-else-if="notes.length" class="note-list">
        <li v-for="n in notes" :key="n.id" @click="go(n.id)">
          <span class="note-title">{{ n.title || '无标题' }}</span>
          <span class="note-time">{{ formatTime(n.updated_at) }}</span>
        </li>
      </ul>
      <p v-else class="empty">暂无公开笔记</p>
    </main>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getToken } from '../api/auth'
import * as notesApi from '../api/notes'

const route = useRoute()
const router = useRouter()
const token = computed(() => getToken())
const username = ref(route.params.username || '')
const notes = ref([])
const loading = ref(true)
const error = ref('')

onMounted(async () => {
  if (!username.value) {
    error.value = '无效用户名'
    loading.value = false
    return
  }
  try {
    const data = await notesApi.publicListByUsername(username.value)
    notes.value = data.notes || []
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
})

function formatTime(s) {
  if (!s) return ''
  return new Date(s).toLocaleDateString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

function go(id) {
  router.push({ name: 'PublicNote', params: { id } })
}
</script>

<style scoped>
.public-user {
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
  max-width: 640px;
  margin: 0 auto;
  width: 100%;
}
.username {
  font-size: 1.25rem;
  margin: 0 0 1.5rem;
  color: #e4e4e7;
}
.loading, .empty { color: #71717a; }
.error { color: #f87171; }
.note-list {
  list-style: none;
  margin: 0;
  padding: 0;
}
.note-list li {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.75rem 0;
  border-bottom: 1px solid #2e2e33;
  cursor: pointer;
}
.note-list li:hover {
  background: #25252a;
}
.note-title { color: #e4e4e7; }
.note-time { font-size: 0.85rem; color: #71717a; }
</style>
