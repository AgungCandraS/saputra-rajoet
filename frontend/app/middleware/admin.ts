import { useAdminAuthStore } from '~/stores/adminAuth'

export default defineNuxtRouteMiddleware((to) => {
  const auth = useAdminAuthStore()

  // Redirect to login if trying to access any admin page (except login itself) while unauthenticated
  if (
    (to.path.startsWith('/admin') && to.path !== '/admin/login') ||
    (to.path.startsWith('/rahasia-admin') && to.path !== '/rahasia-admin/login')
  ) {
    if (!auth.isAuthenticated) {
      return navigateTo('/admin/login')
    }
  }
})
