<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50">
    <div class="bg-white p-8 rounded-lg shadow-md max-w-md w-full text-center">
      <h2 class="text-2xl font-bold text-[#003366] mb-6 uppercase tracking-wide">Acesso ao Sistema</h2>
      
      <p class="text-gray-600 mb-8 text-sm">
        Para acessar o painel de geração de boletins e visualização de alertas, autentique-se usando sua conta oficial.
      </p>

      <div v-if="loading" class="flex justify-center mb-6">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-[#003366]"></div>
      </div>
      
      <!-- No app: login nativo (o botão web do Google não funciona em WebView) -->
      <button
        v-if="isNative"
        @click="loginNative"
        :disabled="loading"
        class="w-full border border-gray-300 rounded px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
      >
        Entrar com Google
      </button>
      <!-- Google Sign In Button Container -->
      <div v-else id="google-btn-container" class="flex justify-center min-h-[40px]"></div>
      
      <div class="mt-6 border-t border-gray-100 pt-4">
        <NuxtLink to="/" class="text-sm text-[#003366] hover:underline">
          &larr; Voltar para a página inicial
        </NuxtLink>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'

const router = useRouter()
const { token, fetchUser } = useAuth()
const config = useRuntimeConfig()
const apiBase = config.public.apiBaseUrl
const loading = ref(false)
const { isNative, getGoogleIdToken } = useNativeApp()

onMounted(() => {
  if (isNative) return
  // Carrega o script do Google de forma assíncrona
  const script = document.createElement('script')
  script.src = 'https://accounts.google.com/gsi/client'
  script.async = true
  script.defer = true
  script.onload = () => {
    window.google.accounts.id.initialize({
      client_id: config.public.googleClientId,
      callback: handleCredentialResponse
    })
    window.google.accounts.id.renderButton(
      document.getElementById('google-btn-container'),
      { theme: 'outline', size: 'large', type: 'standard', text: 'signin_with' }
    )
  }
  document.head.appendChild(script)
})

const loginNative = async () => {
  loading.value = true
  let idToken
  try {
    idToken = await getGoogleIdToken()
  } catch (error) {
    console.error('Login nativo com Google falhou:', error)
    alert("Erro na autenticação. Tente novamente.")
  } finally {
    loading.value = false
  }
  if (idToken) await handleCredentialResponse({ credential: idToken })
}

const handleCredentialResponse = async (response) => {
  loading.value = true
  try {
    const res = await $fetch(`${apiBase}/auth/google/verify`, {
      method: 'POST',
      body: { credential: response.credential }
    })
    
    // Salva o token localmente e carrega o usuário
    token.value = res.token
    await fetchUser()
    
    router.push('/dashboard')
  } catch (error) {
    alert("Erro na autenticação. Tente novamente.")
  } finally {
    loading.value = false
  }
}
</script>
