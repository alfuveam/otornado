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
          <NuxtLink v-if="isStaff" :to="can('users') || can('reports') ? '/admin' : '/admin/questionarios'" class="bg-yellow-500 hover:bg-yellow-600 text-slate-900 px-3 py-1.5 rounded font-bold text-xs transition-colors shadow-sm flex items-center gap-1.5 uppercase">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path></svg>
            {{ $t('admin.title') }}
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
    <footer class="bg-[#002244] border-t border-blue-900/60 text-blue-200 py-6 text-xs mt-auto no-print">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 grid grid-cols-1 sm:grid-cols-3 items-center gap-3">
        <p class="text-center sm:text-left">&copy; 2026 O tornado.</p>
        <div class="flex justify-center">
          <a
            href="https://github.com/alfuveam/otornado"
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex items-center gap-1.5 text-blue-200 hover:text-white transition-colors underline-offset-4 hover:underline"
          >
            <svg class="w-4 h-4 shrink-0" fill="currentColor" viewBox="0 0 24 24" aria-hidden="true">
              <path fill-rule="evenodd" clip-rule="evenodd" d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.53 1.032 1.53 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0112 6.844c.85.004 1.705.115 2.504.337 1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0022 12.017C22 6.484 17.522 2 12 2z" />
            </svg>
            <span>{{ $t('footer.github') }}</span>
          </a>
        </div>
        <div class="flex items-center justify-center sm:justify-end gap-2">
          <svg class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 5h12M9 3v2m1.048 9.5A18.022 18.022 0 016.412 9m6.088 9h7M11 21l5-10 5 10M12.751 5C11.783 10.77 8.07 15.61 3 18.129"></path></svg>
          <span>{{ $t('footer.language') }}</span>
          <LanguageSelect :label="$t('footer.language')" />
        </div>
      </div>
    </footer>


  </div>
</template>

<script setup>
const router = useRouter()
const { isAuthenticated, isStaff, can, loginWithGoogle, logout, fetchUser } = useAuth()

// Tenta buscar o usuário no cliente caso o token já exista
onMounted(() => {
  fetchUser()
})
</script>
