<template>
  <div class="min-h-screen bg-gray-50 flex flex-col font-sans">
    <!-- NOAA Style Header -->
    <header class="bg-[#003366] text-white shadow-md no-print">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4 flex flex-col sm:flex-row justify-between items-center gap-4">
        <div class="flex items-center gap-3 w-full justify-center sm:justify-start sm:w-auto">
          <div class="w-12 h-12 bg-white rounded-full flex items-center justify-center text-[#003366] font-bold text-xl border-2 border-yellow-500 shadow-sm cursor-pointer overflow-hidden p-1 shrink-0" @click="router.push('/')">
            <img src="~/assets/logo.png" alt="Logo" class="w-full h-full object-contain" />
          </div>
          <div class="text-left">
            <h1 class="text-xl sm:text-2xl font-bold uppercase tracking-wider leading-tight cursor-pointer" @click="router.push('/')">O tornado</h1>
            <p class="text-xs sm:text-sm text-blue-200">Sistema de Análise de Tempo Severo</p>
          </div>
        </div>
        <div class="flex items-center gap-4 w-full justify-center sm:justify-end sm:w-auto">
          <NuxtLink v-if="isAuthenticated" to="/dashboard" class="text-blue-200 hover:text-white font-medium text-sm">
            Meu Painel
          </NuxtLink>
          
          <button v-if="!isAuthenticated" @click="loginWithGoogle" class="bg-white text-[#003366] hover:bg-gray-100 px-4 py-2 rounded font-bold text-sm transition-colors shadow-sm flex items-center gap-2 uppercase">
            <svg class="w-4 h-4 shrink-0" fill="currentColor" viewBox="0 0 24 24"><path d="M21.35,11.1H12.18V13.83H18.69C18.36,17.64 15.19,19.27 12.19,19.27C8.36,19.27 5,16.25 5,12C5,7.9 8.2,4.73 12.2,4.73C15.29,4.73 17.1,6.7 17.1,6.7L19,4.72C19,4.72 16.56,2 12.1,2C6.42,2 2.03,6.8 2.03,12C2.03,17.05 6.16,22 12.25,22C17.6,22 21.5,18.33 21.5,12.91C21.5,11.76 21.35,11.1 21.35,11.1V11.1Z" /></svg>
            Entrar
          </button>
          
          <button v-if="isAuthenticated" @click="logout" class="text-red-300 hover:text-red-100 font-medium text-sm">
            Sair
          </button>
        </div>
      </div>
      <!-- Red Alert Banner -->
      <div class="bg-[#B30000] px-4 py-1.5 text-center text-xs font-semibold tracking-wide shadow-inner text-white uppercase">
        Acompanhe as notícias sobre o el nino no Brasil
      </div>
    </header>

    <!-- Main Content Area -->
    <main class="flex-1 w-full max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <slot />
    </main>

    <!-- Footer -->
    <footer class="bg-[#002244] text-blue-200 py-6 text-center text-xs mt-auto no-print">
      <p>&copy; 2026 O tornado. Uso estritamente acadêmico.</p>
    </footer>


  </div>
</template>

<script setup>
const router = useRouter()
const { isAuthenticated, loginWithGoogle, logout, fetchUser } = useAuth()

// Tenta buscar o usuário no cliente caso o token já exista
onMounted(() => {
  fetchUser()
})
</script>
