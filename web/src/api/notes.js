import { noteHeaders, authHeaders } from './auth'

export async function list() {
  const res = await fetch('/api/notes', { headers: noteHeaders() })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || '获取列表失败')
  return data.notes || []
}

export async function get(id) {
  const res = await fetch(`/api/notes/${id}`, { headers: noteHeaders() })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || '获取笔记失败')
  return data
}

export async function create(payload) {
  const res = await fetch('/api/notes', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...noteHeaders() },
    body: JSON.stringify(payload),
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || '创建失败')
  return data
}

export async function update(id, payload) {
  const res = await fetch(`/api/notes/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', ...noteHeaders() },
    body: JSON.stringify(payload),
  })
  if (res.status === 204) return { id }
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || '更新失败')
  return data
}

export async function remove(id) {
  const res = await fetch(`/api/notes/${id}`, {
    method: 'DELETE',
    headers: noteHeaders(),
  })
  if (!res.ok && res.status !== 204) {
    const data = await res.json().catch(() => ({}))
    throw new Error(data.error || '删除失败')
  }
}

/** 历史版本列表（仅 key + created_at） */
export async function historyList(noteId) {
  const res = await fetch(`/api/notes/${noteId}/history`, { headers: noteHeaders() })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || '获取历史失败')
  return data.history || []
}

/** 按 key 获取某版本内容 */
export async function getHistory(noteId, key) {
  const res = await fetch(`/api/notes/${noteId}/history/${encodeURIComponent(key)}`, { headers: noteHeaders() })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || '获取版本失败')
  return data
}

/** 回滚到指定版本 */
export async function revert(noteId, key) {
  const res = await fetch(`/api/notes/${noteId}/revert`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...noteHeaders() },
    body: JSON.stringify({ key }),
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || '回滚失败')
  return data
}

/** 发布为公开（提交当前标题与正文的明文副本，供未登录用户浏览） */
export async function publish(noteId, payload) {
  const res = await fetch(`/api/notes/${noteId}/publish`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...noteHeaders() },
    body: JSON.stringify(payload),
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || '发布失败')
  return data
}

/** 公开：按用户名获取公开笔记列表（无需登录） */
export async function publicListByUsername(username) {
  const res = await fetch(`/api/public/users/${encodeURIComponent(username)}/notes`)
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || '获取失败')
  return data
}

/** 公开：获取单篇公开笔记内容（无需登录） */
export async function publicGetNote(id) {
  const res = await fetch(`/api/public/notes/${id}`)
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || '获取失败')
  return data
}

/** 上传图片到指定笔记，返回 { id, url } */
export async function uploadAttachment(noteId, file) {
  const form = new FormData()
  form.append('file', file)
  const res = await fetch(`/api/notes/${noteId}/attachments`, {
    method: 'POST',
    headers: authHeaders(),
    body: form,
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || '上传失败')
  return data
}
