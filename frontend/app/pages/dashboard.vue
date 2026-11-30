<template>
  <div>
    <div class="mb-6 flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 border-b border-gray-200 pb-4">
      <div>
        <h2 class="text-2xl font-bold text-[#003366] uppercase tracking-wide">{{ $t('dashboard.title') }}</h2>
        <p class="text-gray-600 mt-1">{{ $t('dashboard.welcome', { name: user?.name }) }}</p>
      </div>
      <div class="flex flex-col sm:flex-row gap-2 w-full sm:w-auto">
        <button @click="isSettingsOpen = true" class="bg-gray-200 hover:bg-gray-300 text-[#003366] px-4 py-2 rounded font-bold text-sm transition-colors shadow-sm uppercase w-full sm:w-auto flex items-center justify-center gap-2">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"></path><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"></path></svg>
          {{ $t('dashboard.aiSettings') }}
        </button>
        <button @click="router.push('/editor/new')" class="bg-[#003366] hover:bg-[#002244] text-white px-4 py-2 rounded font-bold text-sm transition-colors shadow-sm uppercase w-full sm:w-auto">
          + {{ $t('dashboard.newReport') }}
        </button>
      </div>
    </div>

    <div class="flex border-b border-gray-200 mb-5 gap-1">
      <button @click="activeTab = 'reports'" :class="['px-4 py-2 text-sm font-bold border-b-2', activeTab === 'reports' ? 'border-[#003366] text-[#003366]' : 'border-transparent text-gray-500 hover:text-gray-800']">{{ $t('dashboard.tabReports') }}</button>
      <button @click="activeTab = 'templates'; fetchTemplates()" :class="['px-4 py-2 text-sm font-bold border-b-2', activeTab === 'templates' ? 'border-[#003366] text-[#003366]' : 'border-transparent text-gray-500 hover:text-gray-800']">{{ $t('dashboard.tabTemplates') }}</button>
    </div>

    <!-- Lista de Relatórios -->
    <div v-if="activeTab === 'reports'">
      <div v-if="!pending && !error && reports.length > 0" class="mb-4" role="search">
        <input v-model="reportQuery" type="search" :placeholder="$t('dashboard.reportSearchPlaceholder')" :aria-label="$t('dashboard.reportSearchLabel')" class="w-full rounded border border-gray-300 bg-white text-gray-900 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500" />
      </div>
      <div v-if="pending" class="flex justify-center py-12">
        <div class="animate-spin h-8 w-8 border-4 border-[#003366] border-t-transparent rounded-full"></div>
      </div>
      <div v-else-if="error" class="bg-red-50 text-red-700 p-4 rounded border border-red-200">
        {{ $t('dashboard.loadError') }}
      </div>
      <div v-else-if="reports.length === 0" class="text-center py-12 bg-white rounded shadow-sm border border-gray-200">
        <p class="text-gray-500">{{ $t('dashboard.empty') }}</p>
      </div>
      <div v-else-if="filteredReports.length === 0" class="text-center py-12 bg-white rounded shadow-sm border border-gray-200">
        <p class="text-gray-500">{{ $t('home.noResults', { query: reportQuery.trim() }) }}</p>
      </div>
      <div v-else class="bg-white rounded shadow-sm border border-gray-200 overflow-x-auto">
        <table class="w-full text-left text-sm text-gray-600 min-w-[600px]">
          <thead class="bg-gray-100 text-gray-800 uppercase text-xs border-b border-gray-200">
            <tr>
              <th class="px-6 py-3">{{ $t('dashboard.colDate') }}</th>
              <th class="px-6 py-3">{{ $t('dashboard.colTitle') }}</th>
		      <th class="px-6 py-3 text-center">{{ $t('dashboard.colType') }}</th>
              <th class="px-6 py-3 text-center">{{ $t('dashboard.colPublic') }}</th>
              <th class="px-6 py-3 text-center">{{ $t('dashboard.colActions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in filteredReports" :key="r.id" class="border-b border-gray-100 hover:bg-gray-50">
              <td class="px-6 py-3 whitespace-nowrap">{{ formatDate(r.createdAt) }}</td>
              <td class="px-6 py-3 font-medium text-gray-900">
                <span v-for="code in documentVersionLanguages(r)" :key="code" class="mr-1 px-1.5 py-0.5 bg-sky-100 text-sky-800 rounded text-[11px] font-bold align-middle" :title="langName(code)">{{ langInfo(code).short }}</span>
                <span class="ml-1">{{ shownVersion(r).title || $t('common.untitled') }}</span>
              </td>
		      <td class="px-6 py-3 text-center">
		        <span v-if="r.isTemplate" class="px-2 py-1 bg-violet-100 text-violet-800 rounded text-xs font-bold">{{ $t('dashboard.typeTemplate') }}</span>
		        <span v-else class="px-2 py-1 bg-blue-100 text-blue-800 rounded text-xs font-bold">{{ $t('dashboard.typeFinal') }}</span>
		      </td>
              <td class="px-6 py-3 text-center">
                <span v-if="r.isPublic" class="px-2 py-1 bg-green-100 text-green-800 rounded text-xs font-bold">{{ $t('common.yes') }}</span>
                <span v-else class="px-2 py-1 bg-gray-100 text-gray-800 rounded text-xs font-bold">{{ $t('common.no') }}</span>
              </td>
              <td class="px-6 py-3 text-center space-x-3">
                <button @click="router.push(`/editor/${r.id}`)" class="text-blue-600 font-bold hover:underline">{{ $t('common.edit') }}</button>
                <button @click="toggleVisibility(r)" class="text-gray-600 font-bold hover:underline">{{ r.isPublic ? $t('dashboard.hide') : $t('dashboard.publish') }}</button>
                <button @click="deleteReport(r.id)" class="text-red-600 font-bold hover:underline">{{ $t('common.delete') }}</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Biblioteca de modelos, disponível somente dentro do painel autenticado -->
    <div v-else>
      <div class="mb-5">
        <h3 class="text-lg font-bold text-[#003366]">{{ $t('dashboard.tabTemplates') }}</h3>
        <p class="text-sm text-gray-600 mt-1">{{ $t('dashboard.templatesIntro') }}</p>
      </div>
      <form @submit.prevent="fetchTemplates" class="flex flex-wrap sm:flex-nowrap gap-2 mb-6">
        <input v-model="templateQuery" type="search" :placeholder="$t('dashboard.templateSearchPlaceholder')" class="flex-1 min-w-0 rounded border border-gray-300 bg-white text-gray-900 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500" />
        <select v-model="templateLanguage" @change="fetchTemplates" :aria-label="$t('docLanguage.filterLabel')" :title="$t('docLanguage.filterLabel')" class="rounded border border-gray-300 bg-white text-gray-900 px-2 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500">
          <option value="">{{ $t('docLanguage.all') }}</option>
          <option v-for="lang in DOCUMENT_LANGUAGES" :key="lang.code" :value="lang.code">{{ $t(`docLanguage.names.${lang.key}`) }}</option>
        </select>
        <button class="bg-[#003366] hover:bg-[#002244] text-white px-4 py-2 rounded font-bold text-sm">{{ $t('common.search') }}</button>
      </form>
      <div v-if="templatesPending" class="flex justify-center py-12"><div class="animate-spin h-8 w-8 border-4 border-[#003366] border-t-transparent rounded-full"></div></div>
      <div v-else-if="templatesError" class="bg-red-50 text-red-700 p-4 rounded border border-red-200">{{ $t('dashboard.templatesLoadError') }}</div>
      <div v-else-if="templates.length === 0" class="text-center py-12 bg-white rounded shadow-sm border border-gray-200 text-gray-500">{{ $t('dashboard.templatesEmpty') }}</div>
      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
        <article v-for="template in templates" :key="template.id" class="bg-white border border-gray-200 rounded-lg shadow-sm p-5 flex flex-col gap-3">
			<div>
			  <div class="flex items-start justify-between gap-2">
				<h4 class="font-bold text-[#003366] text-lg" :lang="shownVersion(template).language">{{ shownVersion(template).title }}</h4>
				<div class="shrink-0 flex gap-1">
				  <span v-for="code in documentVersionLanguages(template)" :key="code" class="px-1.5 py-0.5 bg-sky-100 text-sky-800 rounded text-[11px] font-bold" :title="langName(code)">{{ langInfo(code).short }}</span>
				  <span class="px-1.5 py-0.5 bg-gray-100 text-gray-700 rounded text-[11px] font-bold" :title="$t('dashboard.publishedVersion')">v{{ template.version || 1 }}</span>
				</div>
			  </div>
			  <p class="text-sm text-gray-600 mt-1 whitespace-pre-line" :lang="shownVersion(template).language">{{ shownVersion(template).description || $t('dashboard.templateNoDescription') }}</p>
			  
			  <!-- Badges de Skills -->
			  <div v-if="template.skills && template.skills.length > 0" class="mt-2.5 flex flex-wrap gap-1">
				<span v-for="(sk, sIdx) in template.skills" :key="sIdx" class="px-2 py-0.5 bg-violet-100 text-violet-800 rounded text-[11px] font-bold border border-violet-200" :title="sk.promptText">
				  ⚡ {{ sk.name || `Skill #${sIdx + 1}` }}
				</span>
			  </div>
			</div>
          <div class="text-xs text-gray-500 mt-auto">{{ $t('dashboard.templateBy', { name: template.createdBy?.name || $t('dashboard.community') }) }} · {{ $t('common.pages', shownVersion(template).pages.length) }}</div>
		  <button @click="useTemplate(template)" :disabled="creatingTemplate === template.id" class="bg-[#003366] hover:bg-[#002244] disabled:opacity-60 text-white px-3 py-2 rounded font-bold text-xs uppercase">{{ creatingTemplate === template.id ? $t('dashboard.creating') : $t('dashboard.useTemplate') }}</button>
		  <div v-if="template.createdById === user?.id" class="flex flex-wrap gap-x-3 gap-y-1 text-xs font-bold">
			<button @click="openTemplateEditor(template)" :disabled="openingTemplate === template.id" class="text-blue-600 hover:underline disabled:opacity-60">{{ openingTemplate === template.id ? $t('dashboard.opening') : $t('dashboard.editTemplate') }}</button>
			<button @click="historyTemplate = template" class="text-gray-700 hover:underline">{{ $t('dashboard.history') }}</button>
			<button @click="deleteTemplate(template)" class="text-red-600 hover:underline">{{ $t('common.delete') }}</button>
		  </div>
        </article>
      </div>
    </div>

    <TemplateHistoryModal
      :isOpen="!!historyTemplate"
      :templateId="historyTemplate?.id"
      :templateTitle="historyTemplate?.title"
      @close="historyTemplate = null"
      @restored="fetchTemplates"
    />

    <!-- Modal de Configurações -->
    <SettingsModal 
      :isOpen="isSettingsOpen" 
      :provider="apiProvider" 
      :configs="aiConfigs" 
      @close="isSettingsOpen = false" 
      @save="saveSettings" 
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import SettingsModal from '~/components/SettingsModal.vue'
import TemplateHistoryModal from '~/components/TemplateHistoryModal.vue'
import { DOCUMENT_LANGUAGES, documentLanguageInfo, documentVersion, documentVersionLanguages, pickDocumentLanguage } from '~/utils/documentLanguages'

definePageMeta({
  middleware: [
    function () {
      const { isAuthenticated } = useAuth()
      if (!isAuthenticated.value) return navigateTo('/login')
    }
  ]
})

const router = useRouter()
const { t, locale } = useI18n()
const { user, token } = useAuth()
const config = useRuntimeConfig()
const apiBase = import.meta.server ? (config.apiBaseUrl || config.public.apiBaseUrl) : config.public.apiBaseUrl

const activeTab = ref('reports')
const isSettingsOpen = ref(false)
const { provider: apiProvider, configs: aiConfigs, save: saveAiSettings } = useAiSettings()

const reports = ref([])
const pending = ref(true)
const error = ref(null)

const reportQuery = ref('')

// Texto pesquisável de um boletim: metadados e conteúdo das páginas sem HTML.
// Acentos são ignorados para que "previsao" encontre "previsão".
const normalize = (text) => (text || '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase()
const reportSearchText = (r) => normalize([
  r.title, r.description, r.publishText, r.sourceTemplate?.title,
  ...Object.values(r.translations || {}).flatMap(v => [v.title, v.description]),
  ...(r.pages || []).flatMap(p => [p.title, p.sectionTitle, p.subSectionTitle, (p.content || '').replace(/<[^>]*>/g, ' ')])
].join(' '))

const filteredReports = computed(() => {
  const terms = normalize(reportQuery.value).split(/\s+/).filter(Boolean)
  if (terms.length === 0) return reports.value
  return reports.value.filter(r => {
    const text = reportSearchText(r)
    return terms.every(t => text.includes(t))
  })
})

const templates = ref([])
const templatesPending = ref(false)
const templatesError = ref(null)
const templateQuery = ref('')
// '' = todos os idiomas; senão só modelos escritos no idioma escolhido.
const templateLanguage = ref('')
const langInfo = (code) => documentLanguageInfo(code)
// Relatórios e modelos aparecem na versão do idioma da interface, quando existe.
const shownVersion = (doc) => documentVersion(doc, pickDocumentLanguage(doc, locale.value))
const langName = (code) => t(`docLanguage.names.${documentLanguageInfo(code).key}`)
const creatingTemplate = ref(null)
const openingTemplate = ref(null)
const historyTemplate = ref(null)

// Abre o rascunho privado do modelo no editor completo. O conteúdo só chega
// à comunidade quando o autor publica uma nova versão a partir do editor.
const openTemplateEditor = async (template) => {
  openingTemplate.value = template.id
  try {
    const { reportId } = await $fetch(`${apiBase}/templates/${template.id}/edit`, { method: 'POST', headers: { Authorization: `Bearer ${token.value}` } })
    await router.push(`/editor/${reportId}`)
  } catch (err) {
    alert(err?.data?.error || t('dashboard.errOpenTemplate'))
  } finally {
    openingTemplate.value = null
  }
}

const fetchReports = async () => {
  pending.value = true
  error.value = null
  try {
    reports.value = await $fetch(`${apiBase}/reports/me`, {
      headers: { Authorization: `Bearer ${token.value}` }
    })
  } catch (err) {
    error.value = err
  } finally {
    pending.value = false
  }
}

const fetchTemplates = async () => {
  templatesPending.value = true
  templatesError.value = null
  try {
    const query = {}
    if (templateQuery.value.trim()) query.q = templateQuery.value.trim()
    if (templateLanguage.value) query.language = templateLanguage.value
    templates.value = await $fetch(`${apiBase}/templates`, { query })
  } catch (err) {
    templatesError.value = err
  } finally {
    templatesPending.value = false
  }
}

const useTemplate = async (template) => {
  creatingTemplate.value = template.id
  try {
    const report = await $fetch(`${apiBase}/templates/${template.id}/use`, { method: 'POST', headers: { Authorization: `Bearer ${token.value}` } })
    router.push(`/editor/${report.id}`)
  } catch (err) {
    alert(err?.data?.error || t('dashboard.errUseTemplate'))
  } finally {
    creatingTemplate.value = null
  }
}

const deleteTemplate = async (template) => {
  if (!confirm(t('dashboard.confirmDeleteTemplate', { title: template.title }))) return
  try {
    await $fetch(`${apiBase}/templates/${template.id}`, { method: 'DELETE', headers: { Authorization: `Bearer ${token.value}` } })
    await fetchTemplates()
    await fetchReports()
  } catch (err) {
    alert(err?.data?.error || t('dashboard.errDeleteTemplate'))
  }
}

const toggleVisibility = async (r) => {
  try {
    await $fetch(`${apiBase}/reports/${r.id}`, {
      method: 'PUT',
      headers: { Authorization: `Bearer ${token.value}` },
      body: { isPublic: !r.isPublic }
    })
    r.isPublic = !r.isPublic
  } catch (err) {
    alert(err?.data?.error || t('dashboard.errVisibility'))
  }
}

const deleteReport = async (id) => {
  if (!confirm(t('dashboard.confirmDeleteReport'))) return
  try {
    await $fetch(`${apiBase}/reports/${id}`, {
      method: 'DELETE',
      headers: { Authorization: `Bearer ${token.value}` }
    })
    reports.value = reports.value.filter(r => r.id !== id)
  } catch (err) {
    alert(err?.data?.error || t('dashboard.errDeleteReport'))
  }
}

const formatDate = (dateStr) => {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleDateString(locale.value, { day: '2-digit', month: '2-digit', year: 'numeric' })
}

const saveSettings = (config) => {
  saveAiSettings(config)
  alert(t('dashboard.settingsSaved'))
}

onMounted(() => {
  fetchReports()
})
</script>
