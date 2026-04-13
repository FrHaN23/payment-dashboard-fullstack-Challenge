import { defineStore } from 'pinia'
import type { User } from '~/types'

export const useAuthStore = defineStore('auth', () => {
  const token = useCookie<string | null>('auth_token', {
    maxAge: 60 * 60 * 24,
    sameSite: 'lax',
    path: '/'
  })

  const user = useCookie<User | null>('auth_user', {
    maxAge: 60 * 60 * 24,
    sameSite: 'lax',
    path: '/',
    default: () => null
  })

  const isAuthenticated = computed(() => !!token.value)
  const isOperation = computed(() => user.value?.role === 'operation')

  function setAuth(data: 
      {token: string
      email: string,
      role: 'cs' | 'operation'} ) {
        console.log('Type of data:', typeof data) // If this says "string", we found the bug!
    
    // If it is a string, we have to parse it manually
    const parsedData = typeof data === 'string' ? JSON.parse(data) : data

    console.log('Parsed Token:', parsedData.token)
    token.value = data.token
    user.value = {
        email: data.email,
        role: data.role
     }
  }

  function setUser(data: User) {
    user.value = data
  }

  function clear() {
    token.value = null
    user.value = null
  }

  return {
    token,
    user,
    isAuthenticated,
    isOperation,
    setAuth,
    setUser,
    clear
  }
})