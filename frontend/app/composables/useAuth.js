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
  // Acessos da equipe: ver internal/handlers/staff.go no backend.
  const isStaff = computed(() => !!user.value?.abilities?.length)
  const can = (area, need = 'read') => {
    const have = user.value?.areas?.[area]
    return have === 'write' || (have === 'read' && need === 'read')
  }

  return {
    token,
    user,
    isAuthenticated,
    isStaff,
    can,
    loginWithGoogle,
    logout,
    fetchUser
  }
}
