import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  { path: '/', redirect: '/meetings' },
  {
    path: '/meetings',
    name: 'MeetingList',
    component: () => import('@/views/MeetingList.vue')
  },
  {
    path: '/meetings/new',
    name: 'MeetingNew',
    component: () => import('@/views/MeetingNew.vue')
  },
  {
    path: '/meetings/:id',
    name: 'MeetingDetail',
    component: () => import('@/views/MeetingDetail.vue')
  },
  {
    path: '/action-items',
    name: 'ActionItems',
    component: () => import('@/views/ActionItems.vue')
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
