import { createRouter, createWebHistory } from 'vue-router'
import { getToken } from '../api/auth'

const routes = [
  { path: '/', redirect: '/space' },
  { path: '/login', name: 'Login', component: () => import('../views/Login.vue'), meta: { guest: true } },
  { path: '/register', name: 'Register', component: () => import('../views/Register.vue'), meta: { guest: true } },
  { path: '/space', name: 'Space', component: () => import('../views/Space.vue'), meta: { requiresAuth: true } },
  { path: '/u/:username', name: 'PublicUser', component: () => import('../views/PublicUser.vue') },
  { path: '/public/note/:id', name: 'PublicNote', component: () => import('../views/PublicNote.vue') },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to, _from, next) => {
  const token = getToken()
  if (to.meta.requiresAuth && !token) {
    next({ name: 'Login', query: { redirect: to.fullPath } })
    return
  }
  if (to.meta.guest && token && (to.name === 'Login' || to.name === 'Register')) {
    next({ name: 'Space' })
    return
  }
  next()
})

export default router
