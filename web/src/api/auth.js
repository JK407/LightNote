const TOKEN_KEY = 'lightnote_token'
const DATA_KEY_KEY = 'lightnote_data_key'

export function getToken() {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(token) {
  if (token) localStorage.setItem(TOKEN_KEY, token)
  else localStorage.removeItem(TOKEN_KEY)
}

export function getDataKey() {
  return sessionStorage.getItem(DATA_KEY_KEY)
}

export function setDataKey(key) {
  if (key) sessionStorage.setItem(DATA_KEY_KEY, key)
  else sessionStorage.removeItem(DATA_KEY_KEY)
}

export function authHeaders() {
  const t = getToken()
  return t ? { Authorization: `Bearer ${t}` } : {}
}

/** 带加密密钥的请求头（笔记 API 必填） */
export function noteHeaders() {
  const h = authHeaders()
  const dk = getDataKey()
  if (dk) h['X-Data-Key'] = dk
  return h
}

export async function register(username, password) {
  const res = await fetch('/api/auth/register', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || '注册失败')
  if (data.data_key) setDataKey(data.data_key)
  return data
}

export async function login(username, password) {
  const res = await fetch('/api/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || '登录失败')
  if (data.data_key) setDataKey(data.data_key)
  return data
}

export async function me() {
  const res = await fetch('/api/me', { headers: authHeaders() })
  if (!res.ok) throw new Error('未登录')
  return res.json()
}
