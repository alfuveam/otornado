<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50">
    <div class="bg-white text-gray-900 p-8 rounded-lg shadow-md max-w-md w-full text-center">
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
      
      <div class="flex items-center my-6 text-xs text-gray-400 uppercase">
        <span class="flex-1 border-t border-gray-200"></span>
        <span class="px-3">ou</span>
        <span class="flex-1 border-t border-gray-200"></span>
      </div>

      <form @submit.prevent="loginWithPassword" class="space-y-4 text-left">
        <div>
          <label for="email" class="block text-sm font-medium text-gray-700 mb-1">E-mail</label>
          <input
            id="email"
            v-model="email"
            type="email"
            autocomplete="email"
            required
            class="w-full border border-gray-300 rounded px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-[#003366]"
          >
        </div>
        <div>
          <label for="password" class="block text-sm font-medium text-gray-700 mb-1">Senha</label>
          <input
            id="password"
            v-model="password"
            type="password"
            autocomplete="current-password"
            required
            class="w-full border border-gray-300 rounded px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-[#003366]"
          >
        </div>

        <div ref="captchaEl" class="flex justify-center min-h-[65px]"></div>

        <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>

        <button
          type="submit"
          :disabled="loading || !captchaToken"
          class="w-full bg-[#003366] text-white rounded px-4 py-2 text-sm font-medium hover:bg-[#002244] disabled:opacity-50"
        >
          Entrar com e-mail
        </button>
      </form>

      <p class="mt-6 text-sm text-gray-600">
        Não tem conta?
        <NuxtLink to="/auth/cadastro" class="text-[#003366] font-medium hover:underline">Cadastre-se</NuxtLink>
      </p>

      <div class="mt-4 border-t border-gray-100 pt-4">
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
const email = ref('')
const password = ref('')
const error = ref('')
const captchaEl = ref(null)
const { token: captchaToken, reset: resetCaptcha } = useTurnstile(captchaEl, (msg) => { error.value = msg })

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

const loginWithPassword = async () => {
  error.value = ''
  if (!captchaToken.value) {
    error.value = 'Conclua a verificação de segurança.'
    return
  }
  loading.value = true
  try {
    const res = await $fetch(`${apiBase}/auth/login`, {
      method: 'POST',
      body: { email: email.value.trim(), password: password.value, captchaToken: captchaToken.value }
    })
    token.value = res.token
    await fetchUser()
    router.push('/dashboard')
  } catch (e) {
    error.value = e?.statusCode === 429
      ? 'Muitas tentativas. Aguarde um minuto e tente novamente.'
      : (e?.data?.error || 'Erro na autenticação. Tente novamente.')
    resetCaptcha()
  } finally {
    loading.value = false
  }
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
