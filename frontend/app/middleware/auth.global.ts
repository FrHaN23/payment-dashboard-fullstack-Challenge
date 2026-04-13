export default defineNuxtRouteMiddleware((to) => {
  const auth = useAuthStore()

  // 1. If user is logged in and tries to access /login, send to dashboard
  if (auth.isAuthenticated && to.path === '/login') {
    return navigateTo('/')
  }

  // 2. If user is NOT logged in and tries to access anything else, send to login
  if (!auth.isAuthenticated && to.path !== '/login') {
    return navigateTo(`/login?redirect=${to.fullPath}`)
  }
})
