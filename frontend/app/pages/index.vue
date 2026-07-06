<template>
  <div>
    <div class="mb-8 border-b border-gray-200 pb-4">
      <h2 class="text-2xl font-bold text-[#003366] uppercase tracking-wide">Boletins Públicos Recentes</h2>
      <p class="text-gray-600 mt-1">Acompanhe as últimas análises e alertas meteorológicos oficiais.</p>
    </div>

    <div v-if="pending" class="flex justify-center py-12">
      <div class="animate-spin h-8 w-8 border-4 border-[#003366] border-t-transparent rounded-full"></div>
    </div>

    <div v-else-if="error" class="bg-red-50 text-red-700 p-4 rounded border border-red-200">
      Erro ao carregar boletins. Tente novamente mais tarde.
    </div>

    <div v-else-if="reports.length === 0" class="text-center py-12 bg-white rounded shadow-sm border border-gray-200">
      <p class="text-gray-500">Nenhum boletim oficial publicado no momento.</p>
    </div>

    <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      <div v-for="report in reports" :key="report.id" class="bg-white rounded shadow-sm border border-gray-200 overflow-hidden hover:shadow-md transition-shadow flex flex-col">
        <div class="bg-gray-50 px-4 py-3 border-b border-gray-200">
          <span class="text-xs font-bold text-gray-500 uppercase">{{ formatDate(report.createdAt) }}</span>
          <h3 class="font-bold text-[#003366] mt-1 line-clamp-2" :title="report.title">{{ report.title || 'Boletim Sem Título' }}</h3>
        </div>
        <div class="p-4 flex-1">
          <p class="text-gray-700 text-sm line-clamp-4">{{ report.description || 'Sem descrição.' }}</p>
        </div>
        <div class="bg-gray-50 px-4 py-3 border-t border-gray-200 flex justify-between items-center text-xs text-gray-500">
          <span>Autor: {{ report.createdBy?.name || 'Desconhecido' }}</span>
          <button @click="openReport(report)" class="text-[#003366] font-bold hover:underline">Ler Mais</button>
        </div>
      </div>
    </div>
    
    <!-- Report Modal -->
    <div v-if="selectedReport" class="fixed inset-0 bg-gray-900 bg-opacity-75 flex items-center justify-center z-50 p-4">
      <div class="bg-white rounded shadow-2xl w-full max-w-3xl max-h-[90vh] flex flex-col">
        <div class="px-6 py-4 border-b border-gray-200 flex justify-between items-center bg-[#003366] text-white">
          <h2 class="text-lg font-bold uppercase tracking-wide">{{ selectedReport.title }}</h2>
          <button @click="selectedReport = null" class="text-white hover:text-gray-200 font-bold">&times; Fechar</button>
        </div>
        <div class="p-6 overflow-y-auto flex-1 font-serif text-gray-800 leading-relaxed whitespace-pre-wrap">
          {{ selectedReport.publishText }}
        </div>
        <div class="px-6 py-3 border-t border-gray-200 bg-gray-50 text-xs text-gray-500">
          Publicado em: {{ formatDate(selectedReport.createdAt) }} por {{ selectedReport.createdBy?.name || 'Desconhecido' }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const config = useRuntimeConfig()
const apiBase = config.public.apiBaseUrl

const { data: reports, pending, error } = useFetch(`${apiBase}/reports/public`)

const selectedReport = ref(null)

const formatDate = (dateString) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return new Intl.DateTimeFormat('pt-BR', {
    day: '2-digit', month: '2-digit', year: 'numeric',
    hour: '2-digit', minute: '2-digit'
  }).format(date)
}

const openReport = (report) => {
  selectedReport.value = report
}
</script>
