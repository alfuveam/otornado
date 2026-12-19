<template>
  <div class="report-reader min-h-screen bg-gray-100 flex flex-col font-sans">
    <!-- Header / Action Bar (hidden on print) -->
    <header class="bg-[#003366] text-white px-4 py-3 shadow-md no-print sticky top-0 z-50">
      <div class="max-w-6xl mx-auto flex flex-col sm:flex-row justify-between items-center gap-3">
        <div class="flex items-center gap-4 w-full sm:w-auto">
          <NuxtLink to="/" class="text-blue-200 hover:text-white flex items-center gap-1 font-bold text-sm shrink-0">
            &larr; {{ $t('report.back') }}
          </NuxtLink>
          <div class="h-5 w-px bg-blue-800 hidden sm:block"></div>
          <span class="text-xs bg-blue-900/80 text-blue-200 px-2 py-1 rounded uppercase tracking-wider font-semibold">
            {{ $t('report.reading') }}
          </span>
        </div>

        <div class="flex items-center gap-3 w-full sm:w-auto justify-end">
          <button 
            @click="triggerPrint" 
            class="bg-emerald-600 hover:bg-emerald-700 text-white px-4 py-2 rounded text-sm font-bold uppercase transition-colors shadow flex items-center gap-2"
            :title="$t('report.printHint')"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 17h2a2 2 0 002-2v-4a2 2 0 00-2-2H5a2 2 0 00-2 2v4a2 2 0 002 2h2m2 4h6a2 2 0 002-2v-4a2 2 0 00-2-2H9a2 2 0 00-2 2v4a2 2 0 002 2zm8-12V5a2 2 0 00-2-2H9a2 2 0 00-2 2v4h10z"></path>
            </svg>
            {{ $t('report.print') }}
          </button>
        </div>
      </div>
    </header>

    <!-- State Loading / Error -->
    <div v-if="pending" class="flex-1 flex justify-center items-center py-20">
      <div class="animate-spin h-10 w-10 border-4 border-[#003366] border-t-transparent rounded-full"></div>
    </div>

    <div v-else-if="error || !report" class="flex-1 max-w-4xl mx-auto px-4 py-16 w-full text-center">
      <div class="bg-red-50 text-red-700 p-6 rounded-lg border border-red-200 shadow-sm">
        <h2 class="text-xl font-bold mb-2">{{ $t('report.notFound') }}</h2>
        <p class="text-sm">{{ $t('report.notFoundText') }}</p>
        <NuxtLink to="/" class="inline-block mt-4 bg-[#003366] text-white px-4 py-2 rounded font-bold text-sm">
          {{ $t('auth.backHome') }}
        </NuxtLink>
      </div>
    </div>

    <!-- Main Report Body (HTML Rendered) -->
    <main v-else :lang="shownLanguage" class="report-body flex-1 flex flex-col items-center w-full px-4 py-8">
      
      <!-- Document Header Metadata Card -->
		<div class="report-metadata bg-white rounded-lg shadow-sm border border-gray-200 p-6 mb-8 no-print w-full box-border" :style="{ maxWidth: reportWidth }">
        <div class="flex flex-col md:flex-row justify-between items-start md:items-center gap-4 border-b border-gray-100 pb-4 mb-4">
          <div>
			<span class="text-xs font-bold text-gray-400 uppercase tracking-widest block mb-1">{{ documentTypeLabel }}</span>
            <h1 class="text-2xl sm:text-3xl font-extrabold text-[#003366]">{{ version.title || dt('home.untitled') }}</h1>
            <div v-if="versionLanguages.length > 1" class="mt-2 flex flex-wrap gap-1" role="group" :aria-label="dt('docLanguage.label')">
              <button v-for="code in versionLanguages" :key="code" type="button" @click="chosenLanguage = code" :aria-pressed="code === shownLanguage" :lang="code"
                :class="['px-2 py-0.5 rounded text-xs font-bold border', code === shownLanguage ? 'bg-[#003366] text-white border-[#003366]' : 'bg-white text-[#003366] border-gray-300 hover:bg-gray-50']">
                {{ dt(`docLanguage.names.${documentLanguageInfo(code).key}`) }}
              </button>
            </div>
          </div>
          <div class="text-left md:text-right shrink-0">
            <span class="text-xs text-gray-500 block">{{ dt('report.publishedAt') }}</span>
            <span class="text-sm font-semibold text-gray-700">{{ formatDate(report.createdAt) }}</span>
          </div>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-4 text-xs text-gray-600">
          <div class="flex items-center gap-2">
            <svg class="w-4 h-4 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"></path>
            </svg>
            <i18n-t keypath="report.author" tag="span" scope="global" :locale="shownLanguage"><template #name><strong class="text-gray-800">{{ report.createdBy?.name || dt('report.system') }}</strong></template></i18n-t>
          </div>
          <div class="flex items-center gap-2">
            <span class="px-2.5 py-0.5 rounded-full bg-emerald-100 text-emerald-800 font-bold">
              {{ dt('report.pageCount', displayPages.length) }}
            </span>
          </div>
        </div>
      </div>

      <!-- Printable Pages Container -->
      <div id="printable-report-content" class="space-y-8 print:space-y-0 w-full flex flex-col items-center">
        <div 
          v-for="(page, index) in displayPages" 
          :key="page.id || index"
          class="report-page bg-white rounded-lg shadow-md border border-gray-200 transition-shadow hover:shadow-lg relative overflow-hidden print:shadow-none print:border-none print:p-0 print:m-0 print:rounded-none shrink-0 box-border"
		  :style="reportPageStyle"
        >
          <!-- Running Section Header (displayed on web page and print/PDF) -->
          <div class="report-section-heading text-xs font-bold text-[#003366] uppercase tracking-wider mb-4 pb-2 border-b border-gray-200 flex justify-between items-center select-none">
            <div class="flex items-center gap-1.5 min-w-0">
              <span class="bg-blue-100 text-[#003366] px-2 py-0.5 rounded font-extrabold text-[11px] truncate">
                {{ page.sectionTitle || page.title || dt('report.section') }}
              </span>
              <span v-if="page.subSectionTitle" class="text-blue-700 font-bold truncate">
                &rsaquo; {{ page.subSectionTitle }}
              </span>
              <span v-if="page.title && page.title !== page.sectionTitle" class="text-gray-500 font-normal truncate">
                &rsaquo; {{ page.title }}
              </span>
            </div>
            <span class="text-gray-400 text-[10px] font-mono shrink-0 ml-2">{{ dt('report.pageOf', { n: index + 1, total: displayPages.length }) }}</span>
          </div>

          <!-- Page Content (Rich HTML) -->
          <div 
            class="report-html-content"
            v-html="sanitizeHtml(page.content)"
          ></div>
        </div>
      </div>

    </main>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { documentLanguageInfo, documentVersion, documentVersionLanguages, pickDocumentLanguage } from '~/utils/documentLanguages'

definePageMeta({ layout: false })

const route = useRoute()
const { t, locale } = useI18n()
const { $i18n } = useNuxtApp()
const config = useRuntimeConfig()
const baseURL = import.meta.server ? (config.apiBaseUrl || config.public.apiBaseUrl) : config.public.apiBaseUrl

const { token } = useAuth()

// O token deixa autor, editores e moderação abrirem boletins privados.
const { data: report, pending, error } = await useFetch(`/reports/${route.params.id}`, {
  baseURL,
  headers: token.value ? { Authorization: `Bearer ${token.value}` } : {}
})

// Versão exibida: a escolhida nos botões, senão a do idioma da interface (se
// existir), senão a principal.
const chosenLanguage = ref(null)
const versionLanguages = computed(() => report.value ? documentVersionLanguages(report.value) : [])
const shownLanguage = computed(() => pickDocumentLanguage(report.value, chosenLanguage.value || locale.value))
const version = computed(() => documentVersion(report.value, shownLanguage.value))

// Os textos do cartão e das páginas seguem o idioma da versão exibida, não o
// da interface. As mensagens dos idiomas são carregadas sob demanda, então as
// das versões existentes são carregadas antes de renderizar (SSR e hidratação).
if (report.value) {
  await Promise.all(versionLanguages.value.map(code => $i18n.loadLocaleMessages(code).catch(() => {})))
}
const dt = (key, arg) => t(key, arg ?? {}, { locale: shownLanguage.value })

const displayPages = computed(() => {
  if (!report.value) return []
  if (version.value.pages.length > 0) {
    return version.value.pages
  }
  // Fallback for reports created without structured pages array
  const text = report.value.publishText || report.value.description || `<p>${dt('report.noContent')}</p>`
  return [{ id: 'default-page', title: dt('report.mainContent'), content: text, pageOrder: 0 }]
})

const reportWidth = computed(() => `${report.value?.paperWidthMm || 210}mm`)
const reportPageStyle = computed(() => ({
  '--report-width': reportWidth.value,
  '--report-height': `${report.value?.paperHeightMm || 297}mm`,
}))
// Sem @page size o navegador imprime na folha padrão (A4/Carta), seja qual for
// o formato do documento. O @page não aceita variável CSS, então vai pelo head.
useHead({
  style: [{
    key: 'report-page-size',
    innerHTML: computed(() => `@page { size: ${report.value?.paperWidthMm || 210}mm ${report.value?.paperHeightMm || 297}mm; margin: 0; }`)
  }]
})
const documentTypeLabel = computed(() => dt(`report.kind.${['boletim', 'relatorio', 'alerta'].includes(report.value?.documentType) ? report.value.documentType : 'boletim'}`))

const { isNative, openInBrowser } = useNativeApp()

const triggerPrint = () => {
  if (isNative) {
    openInBrowser(route.fullPath)
  } else if (typeof window !== 'undefined') {
    window.print()
  }
}

const formatDate = (dateString) => {
  if (!dateString) return ''
  const isoStr = typeof dateString === 'string' ? dateString.replace(' ', 'T') : dateString
  const date = new Date(isoStr)
  if (isNaN(date.getTime())) return ''
  try {
    return new Intl.DateTimeFormat(shownLanguage.value, {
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
.report-reader { min-width: 0; }
.report-reader .report-page {
  width: min(100%, var(--report-width));
  min-width: 0;
  min-height: var(--report-height);
  padding: 20mm;
}
.report-reader .report-metadata { overflow-wrap: anywhere; }
.report-reader .report-section-heading > div { flex: 1; }
@media screen and (max-width: 767px) {
  .report-reader > header { padding: 10px 12px; }
  .report-reader > header button { min-height: 44px; width: 100%; justify-content: center; }
  .report-reader .report-body { padding: 16px 12px; }
  .report-reader .report-metadata { padding: 16px; margin-bottom: 16px; }
  .report-reader .report-page { min-height: 0; padding: 16px; }
  .report-reader .report-section-heading { flex-wrap: wrap; gap: 8px; align-items: flex-start; }
  .report-reader .report-section-heading > div { flex-basis: 100%; }
  .report-reader .report-section-heading > span { margin-left: 0; }
  .report-reader .report-html-content { overflow-wrap: anywhere !important; }
  .report-reader .report-html-content pre { white-space: pre-wrap; overflow-wrap: anywhere; }
  .report-reader .report-html-content table { display: block; max-width: 100%; overflow-x: auto; }
}

/* Estilos Tipográficos Idênticos ao Editor */
.report-html-content {
  font-family: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif !important;
  color: #1f2937 !important;
  font-size: 1.05rem !important;
  line-height: 1.75 !important;
  word-wrap: break-word !important;
  overflow-wrap: break-word !important;
  box-sizing: border-box !important;
}

.report-html-content h1 {
  font-size: 2em !important;
  font-weight: 800 !important;
  color: #003366 !important;
  margin-top: 0.8em !important;
  margin-bottom: 0.4em !important;
  line-height: 1.2 !important;
}

.report-html-content h2 {
  font-size: 1.5em !important;
  font-weight: 700 !important;
  color: #003366 !important;
  margin-top: 1em !important;
  margin-bottom: 0.5em !important;
  line-height: 1.3 !important;
}

.report-html-content h3 {
  font-size: 1.25em !important;
  font-weight: 600 !important;
  color: #003366 !important;
  margin-top: 1em !important;
  margin-bottom: 0.5em !important;
}

.report-html-content p {
  margin-top: 0.5em !important;
  margin-bottom: 0.8em !important;
}

.report-html-content ul {
  list-style-type: disc !important;
  padding-left: 1.5em !important;
  margin-top: 0.5em !important;
  margin-bottom: 0.8em !important;
}

.report-html-content ol {
  list-style-type: decimal !important;
  padding-left: 1.5em !important;
  margin-top: 0.5em !important;
  margin-bottom: 0.8em !important;
}

.report-html-content li {
  margin-bottom: 0.25em !important;
}

.report-html-content strong {
  font-weight: 700 !important;
  color: #111827 !important;
}

.report-html-content em {
  font-style: italic !important;
}

.report-html-content blockquote {
  border-left: 4px solid #003366 !important;
  padding-left: 1rem !important;
  margin-top: 1rem !important;
  margin-bottom: 1rem !important;
  font-style: italic !important;
  color: #4b5563 !important;
  background-color: #f8fafc !important;
  padding-top: 0.5rem !important;
  padding-bottom: 0.5rem !important;
}

.report-html-content img {
  max-width: 100% !important;
  height: auto !important;
  border-radius: 0.375rem !important;
  margin-top: 0.8em !important;
  margin-bottom: 0.8em !important;
  display: block !important;
}

.report-html-content a {
  color: #2563eb !important;
  text-decoration: underline !important;
}

/* Estilos Específicos para Impressão (Imprimir / Salvar PDF do Navegador) */
@media print {
  .report-reader .report-page { width: var(--report-width); min-width: var(--report-width); }

  .no-print {
    display: none !important;
  }

  body, html {
    background: #ffffff !important;
    color: #000000 !important;
    padding: 0 !important;
    margin: 0 !important;
  }

  main {
    max-width: 100% !important;
    padding: 0 !important;
    margin: 0 !important;
  }

  .report-page {
    page-break-after: always;
    break-after: page;
    /* A folha já tem o tamanho do documento (@page); min-height igual à
       folha pode virar uma página em branco extra por arredondamento. */
    min-height: auto !important;
    padding: 15mm !important;
    box-shadow: none !important;
    border: none !important;
    background: #ffffff !important;
  }

  .report-page:last-child {
    page-break-after: auto;
    break-after: auto;
  }

  .report-html-content {
    color: #000000 !important;
    font-size: 11pt !important;
    line-height: 1.5 !important;
  }

  .report-html-content h1,
  .report-html-content h2,
  .report-html-content h3 {
    color: #000000 !important;
    page-break-after: avoid;
    break-after: avoid;
  }

  .report-html-content img {
    max-width: 100% !important;
    page-break-inside: avoid;
    break-inside: avoid;
  }
}
</style>
