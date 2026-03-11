<template>
  <div class="auth-page">
    <div class="card">
      <h1>注册</h1>
      <p class="subtitle">创建你的 LightNote 空间</p>
      <form @submit.prevent="onSubmit" class="form">
        <input v-model="username" type="text" placeholder="用户名" required autocomplete="username" />
        <input v-model="password" type="password" placeholder="密码（至少 6 位）" required minlength="6" autocomplete="new-password" />
        <p v-if="error" class="error">{{ error }}</p>
        <button type="submit" :disabled="loading">注册</button>
      </form>
      <p class="foot">
        已有账号？ <router-link to="/login">登录</router-link>
      </p>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { register, setToken } from '../api/auth'

const router = useRouter()
const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function onSubmit() {
  if (password.value.length < 6) {
    error.value = '密码至少 6 位'
    return
  }
  error.value = ''
  loading.value = true
  try {
    const data = await register(username.value, password.value)
    setToken(data.token)
    router.push('/space')
  } catch (e) {
    error.value = e.message || '注册失败'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.auth-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 1rem;
}
.card {
  width: 100%;
  max-width: 360px;
  background: #25252a;
  border-radius: 12px;
  padding: 2rem;
  box-shadow: 0 8px 32px rgba(0,0,0,0.4);
}
.card h1 {
  margin: 0 0 0.25rem;
  font-size: 1.75rem;
  font-weight: 600;
}
.subtitle {
  margin: 0 0 1.5rem;
  color: #a1a1aa;
  font-size: 0.9rem;
}
.form input {
  width: 100%;
  padding: 0.75rem 1rem;
  margin-bottom: 0.75rem;
  border: 1px solid #3f3f46;
  border-radius: 8px;
  background: #18181b;
  color: #e4e4e7;
  font-size: 1rem;
}
.form input::placeholder {
  color: #71717a;
}
.form button {
  width: 100%;
  padding: 0.75rem;
  margin-top: 0.5rem;
  border: none;
  border-radius: 8px;
  background: #3b82f6;
  color: #fff;
  font-size: 1rem;
  cursor: pointer;
}
.form button:hover:not(:disabled) {
  background: #2563eb;
}
.form button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
.error {
  color: #f87171;
  font-size: 0.875rem;
  margin: 0 0 0.5rem;
}
.foot {
  margin: 1.25rem 0 0;
  color: #a1a1aa;
  font-size: 0.9rem;
}
.foot a {
  color: #3b82f6;
  text-decoration: none;
}
.foot a:hover {
  text-decoration: underline;
}
</style>
