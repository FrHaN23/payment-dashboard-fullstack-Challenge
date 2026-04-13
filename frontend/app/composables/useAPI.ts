export const useApi = () => {
  const config = useRuntimeConfig()
  const auth = useAuthStore() 

  return $fetch.create({
    baseURL: config.public.apiBase as string,
    headers: {
        'accept': 'application/json',
        'content-type': 'application/json'  
    },
    onRequest({ options }) {
      if (auth.token) {
        const headers = new Headers(options.headers)
        headers.set('Authorization', `Bearer ${auth.token}`)
        options.headers = headers
      }
    },
    onResponse({ response }) {
      if (typeof response._data === 'string') {
        try {
          response._data = JSON.parse(response._data)
        } catch (e) {
          console.error('Failed to parse response data:', e)
        }
      }
    },
    onResponseError({ response }) {
      if (response.status === 401) {
        auth.clear()
        navigateTo('/login')
      }
    }
  })
}