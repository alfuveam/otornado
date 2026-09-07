<template>
  <div>
    <div class="mb-6 flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 border-b border-gray-200 pb-4">
      <div>
        <h2 class="text-2xl font-bold text-[#003366] uppercase tracking-wide">Painel do Analista</h2>
        <p class="text-gray-600 mt-1">Bem-vindo, {{ user?.name }}</p>
      </div>
      <div class="flex flex-col sm:flex-row gap-2 w-full sm:w-auto">
        <button @click="isSettingsOpen = true" class="bg-gray-200 hover:bg-gray-300 text-[#003366] px-4 py-2 rounded font-bold text-sm transition-colors shadow-sm uppercase w-full sm:w-auto flex items-center justify-center gap-2">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"></path><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"></path></svg>
          Configurações IA
        </button>
        <button @click="router.push('/editor/new')" class="bg-[#003366] hover:bg-[#002244] text-white px-4 py-2 rounded font-bold text-sm transition-colors shadow-sm uppercase w-full sm:w-auto">
          + Novo Boletim Oficial
        </button>
      </div>
    </div>

    <div class="flex border-b border-gray-200 mb-5 gap-1">
      <button @click="activeTab = 'reports'" :class="['px-4 py-2 text-sm font-bold border-b-2', activeTab === 'reports' ? 'border-[#003366] text-[#003366]' : 'border-transparent text-gray-500 hover:text-gray-800']">Meus boletins</button>
      <button @click="activeTab = 'templates'; fetchTemplates()" :class="['px-4 py-2 text-sm font-bold border-b-2', activeTab === 'templates' ? 'border-[#003366] text-[#003366]' : 'border-transparent text-gray-500 hover:text-gray-800']">Modelos da comunidade</button>
    </div>

    <!-- Lista de Relatórios -->
    <div v-if="activeTab === 'reports'">
      <div v-if="pending" class="flex justify-center py-12">
        <div class="animate-spin h-8 w-8 border-4 border-[#003366] border-t-transparent rounded-full"></div>
      </div>
      <div v-else-if="error" class="bg-red-50 text-red-700 p-4 rounded border border-red-200">
        Erro ao carregar seus boletins.
      </div>
      <div v-else-if="reports.length === 0" class="text-center py-12 bg-white rounded shadow-sm border border-gray-200">
        <p class="text-gray-500">Você ainda não possui boletins registrados.</p>
      </div>
      <div v-else class="bg-white rounded shadow-sm border border-gray-200 overflow-x-auto">
        <table class="w-full text-left text-sm text-gray-600 min-w-[600px]">
          <thead class="bg-gray-100 text-gray-800 uppercase text-xs border-b border-gray-200">
            <tr>
              <th class="px-6 py-3">Data</th>
              <th class="px-6 py-3">Título</th>
		      <th class="px-6 py-3 text-center">Tipo</th>
              <th class="px-6 py-3 text-center">Público</th>
              <th class="px-6 py-3 text-center">Ações</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in reports" :key="r.id" class="border-b border-gray-100 hover:bg-gray-50">
              <td class="px-6 py-3 whitespace-nowrap">{{ formatDate(r.createdAt) }}</td>
              <td class="px-6 py-3 font-medium text-gray-900">{{ r.title || 'Sem Título' }}</td>
		      <td class="px-6 py-3 text-center">
		        <span v-if="r.templateId" class="px-2 py-1 bg-violet-100 text-violet-800 rounded text-xs font-bold" title="Criado a partir de um modelo">TEXTO FINAL (MODELO)</span>
		        <span v-else class="px-2 py-1 bg-blue-100 text-blue-800 rounded text-xs font-bold">TEXTO FINAL</span>
		      </td>
              <td class="px-6 py-3 text-center">
                <span v-if="r.isPublic" class="px-2 py-1 bg-green-100 text-green-800 rounded text-xs font-bold">SIM</span>
                <span v-else class="px-2 py-1 bg-gray-100 text-gray-800 rounded text-xs font-bold">NÃO</span>
              </td>
              <td class="px-6 py-3 text-center space-x-3">
                <button @click="router.push(`/editor/${r.id}`)" class="text-blue-600 font-bold hover:underline">Editar</button>
                <button @click="toggleVisibility(r)" class="text-gray-600 font-bold hover:underline">{{ r.isPublic ? 'Ocultar' : 'Publicar' }}</button>
                <button @click="deleteReport(r.id)" class="text-red-600 font-bold hover:underline">Excluir</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Biblioteca de modelos, disponível somente dentro do painel autenticado -->
    <div v-else>
      <div class="mb-5">
        <h3 class="text-lg font-bold text-[#003366]">Modelos da comunidade</h3>
        <p class="text-sm text-gray-600 mt-1">Busque pelo assunto ou pelo texto do padrão e crie uma cópia que você poderá editar livremente.</p>
      </div>
      <form @submit.prevent="fetchTemplates" class="flex gap-2 mb-6">
        <input v-model="templateQuery" type="search" placeholder="Buscar no título, descrição ou conteúdo..." class="flex-1 rounded border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500" />
        <button class="bg-[#003366] hover:bg-[#002244] text-white px-4 py-2 rounded font-bold text-sm">Buscar</button>
      </form>
      <div v-if="templatesPending" class="flex justify-center py-12"><div class="animate-spin h-8 w-8 border-4 border-[#003366] border-t-transparent rounded-full"></div></div>
      <div v-else-if="templatesError" class="bg-red-50 text-red-700 p-4 rounded border border-red-200">Não foi possível carregar os modelos.</div>
      <div v-else-if="templates.length === 0" class="text-center py-12 bg-white rounded shadow-sm border border-gray-200 text-gray-500">Nenhum modelo encontrado.</div>
      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
        <article v-for="template in templates" :key="template.id" class="bg-white border border-gray-200 rounded-lg shadow-sm p-5 flex flex-col gap-3">
		  <template v-if="editingTemplate === template.id">
			<input v-model="templateForm.title" class="w-full border border-gray-300 rounded px-2 py-1 font-bold text-[#003366]" placeholder="Nome do modelo" />
			<textarea v-model="templateForm.description" class="w-full border border-gray-300 rounded px-2 py-1 text-sm text-gray-900 bg-white" rows="2" placeholder="Descrição"></textarea>
			
			<!-- Edição de Skills do Modelo -->
			<div class="border border-violet-200 bg-violet-50/50 rounded p-2.5 space-y-2">
			  <div class="flex justify-between items-center">
				<label class="text-xs font-bold text-violet-900 uppercase">Skills da IA (Prompts Pré-definidos)</label>
				<button type="button" @click="addSkillToForm" class="text-xs font-bold bg-violet-600 hover:bg-violet-700 text-white px-2 py-0.5 rounded">+ Nova Skill</button>
			  </div>
			  <div v-if="templateForm.skills.length === 0" class="text-xs text-gray-500 italic">Nenhuma skill configurada para este modelo.</div>
			  <div v-for="(sk, sIdx) in templateForm.skills" :key="sIdx" class="bg-white border border-violet-200 rounded p-2 text-xs space-y-1">
				<div class="flex justify-between items-center gap-1">
				  <input v-model="sk.name" class="flex-1 font-bold border border-gray-300 rounded px-1.5 py-0.5 text-xs text-violet-950" placeholder="Nome da skill (ex: Tom Formal)" />
				  <button type="button" @click="removeSkillFromForm(sIdx)" class="text-red-500 hover:text-red-700 text-xs font-bold px-1">✕</button>
				</div>
				<textarea v-model="sk.promptText" rows="2" class="w-full border border-gray-300 rounded px-1.5 py-0.5 text-xs bg-white text-gray-800" placeholder="Instruções para a IA enviadas antes do prompt..."></textarea>
			  </div>
			</div>

			<label class="text-xs text-gray-600">Atualizar conteúdo usando meu texto final:
			  <select v-model="templateForm.reportId" class="mt-1 w-full border border-gray-300 rounded px-2 py-1 text-sm bg-white"><option value="">Manter conteúdo atual</option><option v-for="report in reports" :key="report.id" :value="report.id">{{ report.title || 'Sem título' }}</option></select>
			</label>
			<div class="flex gap-2"><button @click="updateTemplate(template)" class="bg-[#003366] text-white px-3 py-1.5 rounded text-xs font-bold">Salvar alterações</button><button @click="editingTemplate = null" class="text-gray-600 text-xs font-bold">Cancelar</button></div>
		  </template>
		  <template v-else>
			<div>
			  <h4 class="font-bold text-[#003366] text-lg">{{ template.title }}</h4>
			  <p class="text-sm text-gray-600 mt-1 whitespace-pre-line">{{ template.description || 'Modelo sem descrição.' }}</p>
			  
			  <!-- Badges de Skills -->
			  <div v-if="template.skills && template.skills.length > 0" class="mt-2.5 flex flex-wrap gap-1">
				<span v-for="(sk, sIdx) in template.skills" :key="sIdx" class="px-2 py-0.5 bg-violet-100 text-violet-800 rounded text-[11px] font-bold border border-violet-200" :title="sk.promptText">
				  ⚡ {{ sk.name || `Skill #${sIdx + 1}` }}
				</span>
			  </div>
			</div>
		  </template>
          <div class="text-xs text-gray-500 mt-auto">Por {{ template.createdBy?.name || 'Comunidade' }} · {{ template.pages?.length || 0 }} página(s)</div>
		  <template v-if="editingTemplate !== template.id"><button @click="useTemplate(template)" :disabled="creatingTemplate === template.id" class="bg-[#003366] hover:bg-[#002244] disabled:opacity-60 text-white px-3 py-2 rounded font-bold text-xs uppercase">{{ creatingTemplate === template.id ? 'Criando...' : 'Usar este modelo' }}</button>
		  <div v-if="template.createdById === user?.id" class="flex gap-3 text-xs font-bold"><button @click="startTemplateEdit(template)" class="text-blue-600 hover:underline">Editar / atualizar</button><button @click="deleteTemplate(template)" class="text-red-600 hover:underline">Excluir</button></div></template>
        </article>
      </div>
    </div>

    <!-- Modal de Configurações -->
    <SettingsModal 
      :isOpen="isSettingsOpen" 
      :provider="apiProvider" 
      :apiKey="apiKey" 
      @close="isSettingsOpen = false" 
      @save="saveSettings" 
    />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useLocalStorage } from '@vueuse/core'
import SettingsModal from '~/components/SettingsModal.vue'

definePageMeta({
  middleware: [
    function () {
      const { isAuthenticated } = useAuth()
      if (!isAuthenticated.value) return navigateTo('/login')
    }
  ]
})

const router = useRouter()
const { user, token } = useAuth()
const config = useRuntimeConfig()
const apiBase = import.meta.server ? (config.apiBaseUrl || config.public.apiBaseUrl) : config.public.apiBaseUrl

const activeTab = ref('reports')
const isSettingsOpen = ref(false)
const apiProvider = useLocalStorage('tornado-provider', 'gemini')
const apiKey = useLocalStorage('tornado-apikey', '')

const reports = ref([])
const pending = ref(true)
const error = ref(null)

const templates = ref([])
const templatesPending = ref(false)
const templatesError = ref(null)
const templateQuery = ref('')
const creatingTemplate = ref(null)
const editingTemplate = ref(null)
const templateForm = ref({ title: '', description: '', skills: [], reportId: '' })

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
    templates.value = await $fetch(`${apiBase}/templates`, { query: templateQuery.value.trim() ? { q: templateQuery.value.trim() } : undefined })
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
    alert(err?.data?.error || 'Não foi possível criar o boletim a partir do modelo.')
  } finally {
    creatingTemplate.value = null
  }
}

const addSkillToForm = () => {
  templateForm.value.skills.push({
    id: Date.now().toString(),
    name: '',
    promptText: ''
  })
}

const removeSkillFromForm = (idx) => {
  templateForm.value.skills.splice(idx, 1)
}

const startTemplateEdit = (template) => {
  editingTemplate.value = template.id
  templateForm.value = {
    title: template.title,
    description: template.description || '',
    skills: JSON.parse(JSON.stringify(template.skills || [])),
    reportId: ''
  }
}

const updateTemplate = async (template) => {
  if (!templateForm.value.title.trim()) return alert('Informe o nome do modelo.')
  try {
    await $fetch(`${apiBase}/templates/${template.id}`, { method: 'PUT', headers: { Authorization: `Bearer ${token.value}` }, body: templateForm.value })
    editingTemplate.value = null
    await fetchTemplates()
  } catch (err) {
    alert(err?.data?.error || 'Não foi possível atualizar o modelo.')
  }
}

const deleteTemplate = async (template) => {
  if (!confirm(`Excluir o modelo “${template.title}”? Esta ação não pode ser desfeita.`)) return
  try {
    await $fetch(`${apiBase}/templates/${template.id}`, { method: 'DELETE', headers: { Authorization: `Bearer ${token.value}` } })
    await fetchTemplates()
  } catch (err) {
    alert(err?.data?.error || 'Não foi possível excluir o modelo.')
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
    alert(err?.data?.error || 'Não foi possível alterar a visibilidade.')
  }
}

const deleteReport = async (id) => {
  if (!confirm('Excluir este boletim? Esta ação não pode ser desfeita.')) return
  try {
    await $fetch(`${apiBase}/reports/${id}`, {
      method: 'DELETE',
      headers: { Authorization: `Bearer ${token.value}` }
    })
    reports.value = reports.value.filter(r => r.id !== id)
  } catch (err) {
    alert(err?.data?.error || 'Não foi possível excluir o boletim.')
  }
}

const formatDate = (dateStr) => {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit', year: 'numeric' })
}

const saveSettings = (config) => {
  apiProvider.value = config.provider
  apiKey.value = config.apiKey
  alert("Configurações salvas com sucesso!")
}

onMounted(() => {
  fetchReports()
})
</script>
