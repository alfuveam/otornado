<template>
  <div>
    <div class="mb-8 border-b border-gray-200 pb-4">
      <h2 class="text-2xl font-bold text-[#003366] uppercase tracking-wide">{{ $t('home.title') }}</h2>
      <p class="text-gray-600 mt-1">{{ $t('home.subtitle') }}</p>
    </div>

    <form @submit.prevent="applySearch" class="flex gap-2 mb-6" role="search">
      <input
        v-model="searchInput"
        type="search"
        :placeholder="$t('home.searchPlaceholder')"
        :aria-label="$t('home.searchLabel')"
        class="flex-1 min-w-0 rounded border border-gray-300 bg-white text-gray-900 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
      />
      <button class="bg-[#003366] hover:bg-[#002244] text-white px-4 py-2 rounded font-bold text-sm">{{ $t('common.search') }}</button>
    </form>

    <ClientOnly>
      <div v-if="pending" class="flex justify-center py-12">
        <div class="animate-spin h-8 w-8 border-4 border-[#003366] border-t-transparent rounded-full"></div>
      </div>

      <div v-else-if="error" class="bg-red-50 text-red-700 p-4 rounded border border-red-200">
        {{ $t('home.loadError') }}
      </div>

      <div v-else-if="!reports || reports.length === 0" class="text-center py-12 bg-white rounded shadow-sm border border-gray-200">
        <p v-if="searchQuery" class="text-gray-500">{{ $t('home.noResults', { query: searchQuery }) }}</p>
        <p v-else class="text-gray-500">{{ $t('home.empty') }}</p>
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div 
          v-for="report in (reports || [])" 
          :key="report.id" 
          class="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden hover:shadow-md transition-shadow flex flex-col group cursor-pointer"
          @click="navigateTo(`/report/${report.id}`)"
        >
          <div class="bg-gray-50 px-4 py-3 border-b border-gray-200">
            <span class="text-xs font-bold text-gray-500 uppercase">{{ formatDate(report.createdAt) }}</span>
            <h3 class="font-bold text-[#003366] mt-1 line-clamp-2 group-hover:underline" :title="shownVersion(report).title">
              {{ shownVersion(report).title || $t('home.untitled') }}
            </h3>
          </div>

          <div class="relative w-full bg-gray-100 overflow-hidden flex justify-center items-start p-4" style="height: 300px;">
            <template v-if="getReportPreview(report)">
              <div class="w-full h-full bg-white p-4 shadow-sm border border-gray-200 rounded text-xs overflow-hidden leading-relaxed text-gray-800 pointer-events-none group-hover:border-blue-300 transition-colors">
                <div v-html="sanitizeHtml(getReportPreview(report))" class="report-html-content text-xs"></div>
              </div>
              <!-- Gradient overlay for smooth fade -->
              <div class="absolute bottom-0 left-0 w-full h-20 bg-gradient-to-t from-gray-100 via-gray-100/80 to-transparent pointer-events-none flex items-end justify-center pb-2">
                <span class="text-xs font-bold text-[#003366] bg-white/90 backdrop-blur px-3.5 py-1.5 rounded-full shadow-sm border border-blue-100 group-hover:bg-[#003366] group-hover:text-white transition-colors">
                  {{ $t('home.read') }} &rarr;
                </span>
              </div>
            </template>
            <div v-else class="flex items-center justify-center h-full text-gray-400 text-sm">{{ $t('home.noPreview') }}</div>
          </div>

          <div class="bg-gray-50 px-4 py-3 border-t border-gray-200 flex justify-between items-center text-xs text-gray-500 gap-2">
            <span class="truncate">{{ $t('home.author', { name: report.createdBy?.name || $t('home.official') }) }}</span>
            <NuxtLink 
              :to="`/report/${report.id}`" 
              class="bg-[#003366] hover:bg-[#002244] text-white px-3 py-1.5 rounded font-bold transition-colors text-xs uppercase"
              @click.stop
            >
              {{ $t('common.open') }}
            </NuxtLink>
          </div>
        </div>
      </div>
      <template #fallback>
        <div class="flex justify-center py-12">
          <div class="animate-spin h-8 w-8 border-4 border-[#003366] border-t-transparent rounded-full"></div>
        </div>
      </template>
    </ClientOnly>
  </div>
</template>

<script setup>
import { documentVersion, pickDocumentLanguage } from '~/utils/documentLanguages'
const config = useRuntimeConfig()
const { locale } = useI18n()
// Cada relatório aparece na versão do idioma da interface, quando existe.
const shownVersion = (report) => documentVersion(report, pickDocumentLanguage(report, locale.value))
const baseURL = import.meta.server ? (config.apiBaseUrl || config.public.apiBaseUrl) : config.public.apiBaseUrl

const searchInput = ref('')
const searchQuery = ref('')

const { data: reports, pending, error } = await useFetch('/reports/public', {
  baseURL,
  query: computed(() => (searchQuery.value ? { q: searchQuery.value } : {}))
})

const applySearch = () => {
  searchQuery.value = searchInput.value.trim()
}

// Busca enquanto digita, com uma pequena espera para não disparar a cada tecla.
let searchTimer
watch(searchInput, () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(applySearch, 350)
})
onBeforeUnmount(() => clearTimeout(searchTimer))

const getReportPreview = (report) => {
  if (!report) return ''
  const pages = shownVersion(report).pages
  if (pages.length > 0 && pages[0].content) {
    return pages[0].content
  }
  return report.publishText || report.description || ''
}

const formatDate = (dateString) => {
  if (!dateString) return ''
  // Normalizar datas do banco (SQL / ISO) para compatibilidade estrita com SpiderMonkey (Firefox)
  const isoStr = typeof dateString === 'string' ? dateString.replace(' ', 'T') : dateString
  const date = new Date(isoStr)
  if (isNaN(date.getTime())) return ''
  try {
    return new Intl.DateTimeFormat(locale.value, {
      timeZone: 'America/Sao_Paulo',
      day: '2-digit', month: '2-digit', year: 'numeric',
      hour: '2-digit', minute: '2-digit'
    }).format(date)
  } catch (e) {
    return ''
  }
}
</script>

<style>
.report-html-content p {
  margin-bottom: 0.5em;
}
.report-html-content h1,
.report-html-content h2,
.report-html-content h3 {
  font-weight: bold;
  color: #003366;
}
</style>
