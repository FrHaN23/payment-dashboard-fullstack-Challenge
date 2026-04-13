import { useApi } from "./useAPI";

export const useAuth = () => {
  const auth = useAuthStore()

  const login = async (payload: { email: string; password: string }) => {
    const api = useApi()
    
    const data = await api<{
      token: string
      email: string,
      role: 'cs' | 'operation' }
    >('/dashboard/v1/auth/login', {
      method: 'POST',
      body: payload
    })

    auth.setAuth(data)

    return data
  }

  const logout = async () => {
    auth.clear()
    return navigateTo('/login')
  }

  return {
    ...storeToRefs(auth),
    login,
    logout
  }
}