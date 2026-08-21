import { useAdminAuthStore } from '~/stores/adminAuth'

export default defineNuxtRouteMiddleware((to) => {
  const auth = useAdminAuthStore()

  const isAdminRoute = (to.path.startsWith('/admin') && to.path !== '/admin/login') ||
                       (to.path.startsWith('/rahasia-admin') && to.path !== '/rahasia-admin/login')

  const isLoginRoute = to.path === '/admin/login' || to.path === '/rahasia-admin/login'

  // If trying to access admin panel without authentication/token, redirect to login
  if (isAdminRoute) {
    if (!auth.checkSessionValidity()) {
      return navigateTo({
        path: '/admin/login',
        query: to.fullPath !== '/admin' ? { redirect: to.fullPath } : undefined,
      })
    }
  }

  // If already authenticated with valid token and visiting login page, redirect to dashboard
  if (isLoginRoute && auth.checkSessionValidity()) {
    return navigateTo('/admin')
  }
})
