import { createRouter, createWebHashHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    name: 'Home',
    component: () => import('../views/Home.vue')
  },
  {
    path: '/events',
    name: 'EventList',
    component: () => import('../views/EventList.vue')
  },
  {
    path: '/process-tree',
    name: 'ProcessTree',
    component: () => import('../views/ProcessTree.vue')
  },
  {
    path: '/rules',
    name: 'RuleManager',
    component: () => import('../views/RuleManager.vue')
  },
  {
    path: '/report',
    name: 'Report',
    component: () => import('../views/Report.vue')
  }
]

const router = createRouter({
  history: createWebHashHistory(),
  routes
})

export default router
