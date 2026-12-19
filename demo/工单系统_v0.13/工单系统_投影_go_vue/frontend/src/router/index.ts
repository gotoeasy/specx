import { createRouter, createWebHistory } from 'vue-router'
import { isLoggedIn } from '../api'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'Login', component: () => import('../views/Login.vue') },
    {
      path: '/',
      name: 'Layout',
      component: () => import('../views/Layout.vue'),
      redirect: '/tickets',
      children: [
        { path: 'tickets', name: 'Tickets', component: () => import('../views/Tickets.vue') },
        { path: 'notifications', name: 'Notifications', component: () => import('../views/Notifications.vue') },
        { path: 'stats', name: 'Stats', component: () => import('../views/Stats.vue') },
        { path: 'password', name: 'Password', component: () => import('../views/Password.vue') },
        { path: 'admin', name: 'Admin', component: () => import('../views/Admin.vue') }
      ]
    }
  ]
})

router.beforeEach((to, _from, next) => {
  if (to.name !== 'Login' && !isLoggedIn()) {
    next({ name: 'Login' })
  } else if (to.name === 'Login' && isLoggedIn()) {
    next({ name: 'Tickets' })
  } else {
    next()
  }
})

export default router
