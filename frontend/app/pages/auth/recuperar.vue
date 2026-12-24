<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50">
    <div class="bg-white text-gray-900 p-8 rounded-lg shadow-md max-w-md w-full">
      <h2 class="text-2xl font-bold text-[#003366] mb-6 uppercase tracking-wide text-center">{{ $t('auth.recover.title') }}</h2>

      <p v-if="step === 'done'" role="status" class="text-sm text-gray-700 text-center">{{ $t('auth.recover.changed') }}</p>

      <!-- v-show: o captcha é desenhado uma vez só, dentro deste formulário -->
      <form v-show="step === 'email'" @submit.prevent="requestCode" class="space-y-4">
        <p class="text-gray-600 text-sm text-center">{{ $t('auth.recover.intro') }}</p>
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

        <div ref="captchaEl" class="flex justify-center min-h-[65px]"></div>

        <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>

        <button type="submit" :disabled="loading || !captchaToken" class="w-full bg-[#003366] text-white rounded px-4 py-2 text-sm font-medium hover:bg-[#002244] disabled:opacity-50">
          {{ $t('auth.recover.send') }}
        </button>
      </form>

      <form v-if="step === 'code'" @submit.prevent="changePassword" class="space-y-4">
        <p role="status" class="text-gray-600 text-sm text-center">{{ $t('auth.recover.sent', { minutes }) }}</p>
        <div>
          <label for="code" class="block text-sm font-medium text-gray-700 mb-1">{{ $t('auth.recover.code') }}</label>
          <input
            id="code"
            v-model.trim="code"
            type="text"
            inputmode="numeric"
            autocomplete="one-time-code"
            maxlength="6"
            required
            class="w-full border border-gray-300 rounded px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-[#003366]"
          >
        </div>

        <div>
          <label for="password" class="block text-sm font-medium text-gray-700 mb-1">{{ $t('auth.recover.newPassword') }}</label>
          <input
            id="password"
            v-model="password"
            type="password"
            autocomplete="new-password"
            minlength="8"
            aria-describedby="password-hint"
            required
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

        <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>

        <button type="submit" :disabled="loading" class="w-full bg-[#003366] text-white rounded px-4 py-2 text-sm font-medium hover:bg-[#002244] disabled:opacity-50">
          {{ $t('auth.recover.submit') }}
        </button>
        <button type="button" class="w-full text-sm text-[#003366] hover:underline" @click="restart">
          {{ $t('auth.recover.otherEmail') }}
        </button>
      </form>

      <p class="mt-6 text-sm text-center">
        <NuxtLink to="/auth/login" class="text-[#003366] font-medium hover:underline">{{ $t('auth.recover.backToLogin') }}</NuxtLink>
      </p>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const { t, locale } = useI18n()
const apiBase = useRuntimeConfig().public.apiBaseUrl
const step = ref('email') // 'email' | 'code' | 'done'
const email = ref('')
const code = ref('')
const password = ref('')
const passwordConfirm = ref('')
const minutes = ref(15)
const loading = ref(false)
const error = ref('')
const captchaEl = ref(null)
const { token: captchaToken, reset: resetCaptcha } = useTurnstile(captchaEl, (msg) => { error.value = msg })

const send = async (path, body) => {
  error.value = ''
  loading.value = true
  try {
    return await $fetch(`${apiBase}/auth/${path}`, { method: 'POST', body })
  } catch (e) {
    error.value = e?.data?.code === 'invalid_code'
      ? t('auth.recover.invalidCode')
      : (e?.data?.error || t(e?.statusCode === 429 ? 'auth.tooManyAttempts' : 'auth.authError'))
    return null
  } finally {
    loading.value = false
  }
}

const requestCode = async () => {
  const res = await send('recovery', { email: email.value.trim(), locale: locale.value, captchaToken: captchaToken.value })
  resetCaptcha()
  if (!res) return
  minutes.value = res.minutes
  step.value = 'code'
}

const changePassword = async () => {
  if (password.value !== passwordConfirm.value) {
    error.value = t('auth.register.passwordMismatch')
    return
  }
  if (await send('recovery/reset', { email: email.value.trim(), code: code.value, password: password.value })) step.value = 'done'
}

const restart = () => {
  error.value = ''
  code.value = ''
  step.value = 'email'
}
</script>
