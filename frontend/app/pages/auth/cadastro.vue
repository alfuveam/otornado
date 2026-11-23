<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50">
    <div class="bg-white text-gray-900 p-8 rounded-lg shadow-md max-w-md w-full">
      <h2 class="text-2xl font-bold text-[#003366] mb-6 uppercase tracking-wide text-center">{{ $t('auth.register.title') }}</h2>

      <p class="text-gray-600 mb-6 text-sm text-center">
        {{ $t('auth.register.intro') }}
      </p>

      <form @submit.prevent="register" class="space-y-4" novalidate>
        <div>
          <label for="name" class="block text-sm font-medium text-gray-700 mb-1">{{ $t('auth.name') }}</label>
          <input
            id="name"
            v-model="name"
            type="text"
            autocomplete="name"
            required
            minlength="2"
            class="w-full border border-gray-300 rounded px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-[#003366]"
          >
        </div>

        <div>
          <label for="email" class="block text-sm font-medium text-gray-700 mb-1">{{ $t('auth.email') }}</label>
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
          <label for="password" class="block text-sm font-medium text-gray-700 mb-1">{{ $t('auth.password') }}</label>
          <input
            id="password"
            v-model="password"
            type="password"
            autocomplete="new-password"
            required
            minlength="8"
            aria-describedby="password-hint"
            class="w-full border border-gray-300 rounded px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-[#003366]"
          >
          <p id="password-hint" class="text-xs text-gray-500 mt-1">{{ $t('auth.register.passwordHint') }}</p>
        </div>

        <div>
          <label for="password-confirm" class="block text-sm font-medium text-gray-700 mb-1">{{ $t('auth.register.passwordConfirm') }}</label>
          <input
            id="password-confirm"
            v-model="passwordConfirm"
            type="password"
            autocomplete="new-password"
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
          {{ loading ? $t('auth.register.submitting') : $t('auth.register.submit') }}
        </button>
      </form>

      <p class="mt-6 text-sm text-gray-600 text-center">
        {{ $t('auth.register.hasAccount') }}
        <NuxtLink to="/auth/login" class="text-[#003366] font-medium hover:underline">{{ $t('nav.login') }}</NuxtLink>
      </p>

      <div class="mt-4 border-t border-gray-100 pt-4 text-center">
        <NuxtLink to="/" class="text-sm text-[#003366] hover:underline">
          &larr; {{ $t('auth.backHome') }}
        </NuxtLink>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const router = useRouter()
const { t } = useI18n()
const { token, fetchUser } = useAuth()
const config = useRuntimeConfig()
const apiBase = config.public.apiBaseUrl

const name = ref('')
const email = ref('')
const password = ref('')
const passwordConfirm = ref('')
const loading = ref(false)
const error = ref('')

const captchaEl = ref(null)
const { token: captchaToken, reset: resetCaptcha } = useTurnstile(captchaEl, (msg) => { error.value = msg })

const register = async () => {
  error.value = ''
  if (name.value.trim().length < 2) {
    error.value = t('auth.register.nameRequired')
    return
  }
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.value.trim())) {
    error.value = t('auth.register.emailInvalid')
    return
  }
  if (password.value.length < 8) {
    error.value = t('auth.register.passwordShort')
    return
  }
  if (password.value !== passwordConfirm.value) {
    error.value = t('auth.register.passwordMismatch')
    return
  }
  if (!captchaToken.value) {
    error.value = t('auth.captchaRequired')
    return
  }

  loading.value = true
  try {
    const res = await $fetch(`${apiBase}/auth/register`, {
      method: 'POST',
      body: { name: name.value.trim(), email: email.value.trim(), password: password.value, captchaToken: captchaToken.value }
    })
    token.value = res.token
    await fetchUser()
    router.push('/dashboard')
  } catch (e) {
    error.value = e?.statusCode === 429
      ? t('auth.tooManyAttempts')
      : (e?.data?.error || t('auth.register.error'))
    resetCaptcha()
  } finally {
    loading.value = false
  }
}
</script>
