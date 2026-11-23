<template>
  <div class="min-h-screen bg-gray-50 flex flex-col font-sans">
    <!-- NOAA Style Header -->
    <header class="bg-[#003366] text-white shadow-md no-print">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4 flex flex-col sm:flex-row justify-between items-center gap-4">
        <div class="flex items-center gap-3 w-full justify-center sm:justify-start sm:w-auto">
          <div class="w-12 h-12 bg-white rounded-full flex items-center justify-center text-[#003366] font-bold text-xl border-2 border-yellow-500 shadow-sm cursor-pointer overflow-hidden p-1 shrink-0" @click="router.push('/')">
            <img src="~/assets/logo.png" :alt="$t('nav.logoAlt')" class="w-full h-full object-contain" />
          </div>
          <div class="text-left">
            <h1 class="text-xl sm:text-2xl font-bold uppercase tracking-wider leading-tight cursor-pointer" @click="router.push('/')">O tornado</h1>
            <p class="text-xs sm:text-sm text-blue-200">{{ $t('app.tagline') }}</p>
          </div>
        </div>
        <div class="flex items-center gap-4 w-full justify-center sm:justify-end sm:w-auto">
          <NuxtLink v-if="canModerate" to="/admin" class="bg-yellow-500 hover:bg-yellow-600 text-slate-900 px-3 py-1.5 rounded font-bold text-xs transition-colors shadow-sm flex items-center gap-1.5 uppercase">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path></svg>
            {{ $t('nav.moderation') }}
          </NuxtLink>

          <NuxtLink v-if="isAuthenticated" to="/dashboard" class="text-blue-200 hover:text-white font-medium text-sm">
            {{ $t('nav.dashboard') }}
          </NuxtLink>

          <NuxtLink to="/ajuda" class="text-blue-200 hover:text-white font-medium text-sm">
            {{ $t('nav.help') }}
          </NuxtLink>

          <button v-if="!isAuthenticated" @click="loginWithGoogle" class="bg-white text-[#003366] hover:bg-gray-100 px-4 py-2 rounded font-bold text-sm transition-colors shadow-sm flex items-center gap-2 uppercase">
            <svg class="w-4 h-4 shrink-0" fill="currentColor" viewBox="0 0 24 24"><path d="M21.35,11.1H12.18V13.83H18.69C18.36,17.64 15.19,19.27 12.19,19.27C8.36,19.27 5,16.25 5,12C5,7.9 8.2,4.73 12.2,4.73C15.29,4.73 17.1,6.7 17.1,6.7L19,4.72C19,4.72 16.56,2 12.1,2C6.42,2 2.03,6.8 2.03,12C2.03,17.05 6.16,22 12.25,22C17.6,22 21.5,18.33 21.5,12.91C21.5,11.76 21.35,11.1 21.35,11.1V11.1Z" /></svg>
            {{ $t('nav.login') }}
          </button>
          
          <button v-if="isAuthenticated" @click="logout" class="text-red-300 hover:text-red-100 font-medium text-sm">
            {{ $t('nav.logout') }}
          </button>
        </div>
      </div>
      <!-- Red Alert Banner (Link para a página de monitoramento) -->
      <!-- <NuxtLink 
        to="/el-nino" 
        class="block bg-[#B30000] hover:bg-[#8B0000] px-4 py-2 text-center text-xs font-bold tracking-wider shadow-inner text-white uppercase transition-colors flex items-center justify-center gap-2 group cursor-pointer"
      >
        <span class="inline-block w-2 h-2 rounded-full bg-yellow-400 animate-ping"></span>
        <span>Acompanhe as notícias e o monitoramento do El Niño no Brasil</span>
        <span class="text-yellow-300 group-hover:translate-x-1 transition-transform">&rarr;</span>
      </NuxtLink> -->
    </header>

    <!-- Main Content Area -->
    <main class="flex-1 w-full max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <slot />
    </main>

    <!-- Footer -->
    <footer class="bg-[#002244] text-blue-200 py-6 text-xs mt-auto no-print">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 flex flex-col sm:flex-row items-center justify-between gap-3">
        <p>&copy; 2026 O tornado.</p>
        <label class="flex items-center gap-2">
          <svg class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 5h12M9 3v2m1.048 9.5A18.022 18.022 0 016.412 9m6.088 9h7M11 21l5-10 5 10M12.751 5C11.783 10.77 8.07 15.61 3 18.129"></path></svg>
          <span>{{ $t('footer.language') }}</span>
          <select
            :value="locale"
            class="bg-[#003366] text-white border border-blue-400/40 rounded px-2 py-1 text-xs focus:outline-none focus:ring-2 focus:ring-yellow-500"
            @change="setLocale($event.target.value)"
          >
            <option v-for="l in locales" :key="l.code" :value="l.code">{{ l.name }}</option>
          </select>
        </label>
      </div>
    </footer>


  </div>
</template>

<script setup>
const router = useRouter()
const { locale, locales, setLocale } = useI18n()
const { isAuthenticated, canModerate, loginWithGoogle, logout, fetchUser } = useAuth()

// Tenta buscar o usuário no cliente caso o token já exista
onMounted(() => {
  fetchUser()
})
</script>
