export const useAuth = () => {
  const token = useCookie('auth_token', { maxAge: 60 * 60 * 24 * 7 }) // 7 days
  const user = useState('auth_user', () => null)

  const config = useRuntimeConfig()
  const apiBase = config.public.apiBaseUrl

  const loginWithGoogle = () => {
    // Redireciona para a página frontend de login
    navigateTo('/auth/login')
  }

  const logout = () => {
    token.value = null
    user.value = null
    navigateTo('/')
  }

  const fetchUser = async () => {
    if (!token.value) return null

    try {
      const data = await $fetch(`${apiBase}/auth/me`, {
        headers: {
          Authorization: `Bearer ${token.value}`
        }
      })
      user.value = data
      return data
    } catch (e) {
      // Token invalid or expired
      token.value = null
      user.value = null
      return null
    }
  }

  const isAuthenticated = computed(() => !!token.value)
  const isAdmin = computed(() => user.value?.role === 3)
  const isCommunityManager = computed(() => user.value?.role === 2)
  const canModerate = computed(() => user.value?.role === 3 || user.value?.role === 2)

  return {
    token,
    user,
    isAuthenticated,
    isAdmin,
    isCommunityManager,
    canModerate,
    loginWithGoogle,
    logout,
    fetchUser
  }
}
