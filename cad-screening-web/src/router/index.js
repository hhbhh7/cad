import { createRouter, createWebHistory } from 'vue-router'
import { useUserStore } from '@/store/user'

const routes = [
  { path: '/login', name: 'login', component: () => import('@/views/LoginView.vue'), meta: { public: true } },
  {
    path: '/',
    component: () => import('@/views/LayoutView.vue'),
    children: [
      { path: '', redirect: '/dashboard' },
      { path: 'dashboard', name: 'dashboard', component: () => import('@/views/DashboardView.vue') },
      { path: 'patients', name: 'patients', component: () => import('@/views/patient/PatientList.vue') },
      { path: 'patients/new', name: 'patient-new', component: () => import('@/views/patient/PatientForm.vue') },
      { path: 'patients/:id/edit', name: 'patient-edit', component: () => import('@/views/patient/PatientForm.vue') },
      { path: 'screenings', name: 'screenings', component: () => import('@/views/screening/ScreeningList.vue') },
      { path: 'screenings/new', name: 'screening-new', component: () => import('@/views/screening/ScreeningCreate.vue') },
      { path: 'screenings/:id', name: 'screening-detail', component: () => import('@/views/screening/ScreeningDetail.vue') },
      { path: 'admin/users', name: 'admin-users', component: () => import('@/views/admin/UserManagement.vue'), meta: { adminOnly: true } },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to, from, next) => {
  const store = useUserStore()
  if (!to.meta.public && !store.token) {
    next({ name: 'login', query: { redirect: to.fullPath } })
    return
  }
  if (to.name === 'login' && store.token) {
    next({ name: 'dashboard' })
    return
  }
  if (to.meta.adminOnly && store.user?.role !== 1) {
    next({ name: 'dashboard' })
    return
  }
  next()
})

export default router
