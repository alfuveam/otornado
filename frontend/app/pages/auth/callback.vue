<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50">
    <div class="text-center">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-[#003366] mx-auto mb-4"></div>
      <p class="text-gray-600 font-medium">{{ $t('auth.callback') }}</p>
    </div>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'

const route = useRoute()
const router = useRouter()
const { token, fetchUser } = useAuth()

onMounted(async () => {
  const urlToken = route.query.token
  if (urlToken) {
    token.value = urlToken
    await fetchUser()
    router.push('/dashboard')
  } else {
    // Falha na autenticação
    router.push('/')
  }
})
</script>
