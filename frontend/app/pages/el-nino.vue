<template>
  <div class="space-y-6">
    <!-- Cabeçalho Institucional Padrão O tornado -->
    <div class="border-b border-gray-200 pb-4 flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
      <div>
        <div class="flex items-center gap-2">
          <h2 class="text-2xl font-bold text-[#003366] uppercase tracking-wide">
            Monitoramento do El Niño no Brasil & América do Sul
          </h2>
        </div>
        <p class="text-gray-600 mt-1">
          Acompanhe as anomalias da Temperatura da Superfície do Mar (SST), impactos regionais e notícias meteorológicas. 
          Dados oficiais integrados via <a href="https://www.cpc.ncep.noaa.gov/data/indices/" target="_blank" rel="noopener noreferrer" class="text-[#003366] font-bold underline hover:text-blue-800">NOAA Climate Prediction Center (CPC)</a>.
        </p>
      </div>

      <!-- Botão de Sincronização / Atualização -->
      <button 
        v-if="isAuthenticated"
        @click="refreshData" 
        :disabled="isRefreshing"
        class="bg-gray-100 hover:bg-gray-200 text-[#003366] px-3.5 py-1.5 rounded font-bold text-xs transition-colors border border-gray-300 shadow-sm flex items-center gap-1.5 uppercase shrink-0"
      >
        <svg class="w-3.5 h-3.5" :class="{ 'animate-spin': isRefreshing }" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"></path></svg>
        <span>{{ isRefreshing ? 'Atualizando...' : 'Atualizar Dados' }}</span>
      </button>
    </div>

    <!-- Barra de Indicadores Técnicos ENOS (Estilo NOAA / INMET) -->
    <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
      <!-- Indicador Niño 3.4 -->
      <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-4 flex flex-col justify-between">
        <div>
          <div class="text-xs font-bold text-gray-500 uppercase tracking-wider">Anomalia Niño 3.4 (Ref. Oficial)</div>
          <div class="text-2xl font-extrabold text-[#003366] mt-1">
            {{ formatTempAnomaly(statusData?.current?.nino34) }}
          </div>
          <div class="text-xs text-gray-500 mt-1 flex items-center gap-1">
            <span>Intensidade:</span>
            <strong class="text-gray-800">{{ statusData?.current?.intensity || 'Fraco / Limítrofe' }}</strong>
          </div>
        </div>
        <div class="mt-2 pt-2 border-t border-gray-100 text-[11px]">
          <a href="https://www.cpc.ncep.noaa.gov/data/indices/sstoi.indices" target="_blank" rel="noopener noreferrer" class="text-[#003366] hover:underline font-semibold flex items-center gap-1">
            <span>Fonte: NOAA CPC (sstoi.indices)</span>
            <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14"></path></svg>
          </a>
        </div>
      </div>

      <!-- Fase Climática Ativa -->
      <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-4 flex flex-col justify-between">
        <div>
          <div class="text-xs font-bold text-gray-500 uppercase tracking-wider">Fase Climática</div>
          <div class="text-2xl font-extrabold mt-1" :class="getFaseColor(statusData?.current?.status)">
            {{ statusData?.current?.status || 'El Niño' }}
          </div>
          <div class="text-xs text-gray-500 mt-1 flex items-center gap-1">
            <span>Tendência:</span>
            <strong class="text-gray-800">{{ statusData?.current?.trend || 'Oscilando' }}</strong>
          </div>
        </div>
        <div class="mt-2 pt-2 border-t border-gray-100 text-[11px]">
          <a href="https://www.cpc.ncep.noaa.gov/products/analysis_monitoring/enso_advisory/ensodisc.shtml" target="_blank" rel="noopener noreferrer" class="text-[#003366] hover:underline font-semibold flex items-center gap-1">
            <span>Boletim Oficial NOAA</span>
            <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14"></path></svg>
          </a>
        </div>
      </div>

      <!-- Índice ONI Trimestral -->
      <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-4 flex flex-col justify-between">
        <div>
          <div class="text-xs font-bold text-gray-500 uppercase tracking-wider">Índice ONI (Trimestral)</div>
          <div class="text-2xl font-extrabold text-gray-800 mt-1">
            {{ formatTempAnomaly(statusData?.current?.oni) }}
          </div>
          <div class="text-xs text-gray-500 mt-1">
            Limiar Técnico: <strong class="text-gray-700">±0.5°C</strong>
          </div>
        </div>
        <div class="mt-2 pt-2 border-t border-gray-100 text-[11px]">
          <a href="https://www.cpc.ncep.noaa.gov/products/analysis_monitoring/ensostuff/ONI_v5.php" target="_blank" rel="noopener noreferrer" class="text-[#003366] hover:underline font-semibold flex items-center gap-1">
            <span>Tabela ONI Histórica (NOAA)</span>
            <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14"></path></svg>
          </a>
        </div>
      </div>

      <!-- Região Niño 1+2 (Costa da América do Sul) -->
      <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-4 flex flex-col justify-between">
        <div>
          <div class="text-xs font-bold text-gray-500 uppercase tracking-wider">Niño 1+2 (Costa Peru/Equador)</div>
          <div class="text-2xl font-extrabold text-amber-700 mt-1">
            {{ formatTempAnomaly(statusData?.current?.nino12) }}
          </div>
          <div class="text-xs text-gray-500 mt-1">
            Setor Costeiro Oriental
          </div>
        </div>
        <div class="mt-2 pt-2 border-t border-gray-100 text-[11px]">
          <a href="https://www.cpc.ncep.noaa.gov/data/indices/wksst8110.for" target="_blank" rel="noopener noreferrer" class="text-[#003366] hover:underline font-semibold flex items-center gap-1">
            <span>Fonte: NOAA CPC (wksst8110.for)</span>
            <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14"></path></svg>
          </a>
        </div>
      </div>
    </div>

    <!-- SEÇÃO DO MAPA INTERATIVO & DIAGNÓSTICO REGIONAL -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
      <!-- Coluna do Mapa (7 colunas) -->
      <div class="lg:col-span-7">
        <SouthAmericaElNinoMap 
          v-model="selectedRegion" 
          :current-indices="statusData?.current"
          @select-region="onRegionSelected" 
        />
      </div>

      <!-- Coluna de Notícias da Região Selecionada (5 colunas) -->
      <div class="lg:col-span-5" id="diagnostic-panel">
        <div class="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden transition-all duration-300 flex flex-col h-full min-h-[500px]">
          <!-- Cabeçalho do Painel Regional -->
          <div class="bg-gray-50 px-4 py-3 border-b border-gray-200 flex justify-between items-center gap-2">
            <div>
              <span class="text-[10px] font-bold text-gray-500 uppercase block tracking-wider">Cobertura Regional em Tempo Real</span>
              <h3 class="font-bold text-[#003366] text-sm sm:text-base leading-tight mt-0.5">{{ currentRegionHeader.title }}</h3>
            </div>
            <span class="text-xs font-bold px-2 py-0.5 rounded uppercase shrink-0 bg-blue-100 text-[#003366] border border-blue-200">
              {{ regionNewsList.length }} {{ regionNewsList.length === 1 ? 'notícia' : 'notícias' }}
            </span>
          </div>

          <!-- Aviso Oficial da Defesa Civil -->
          <div class="p-3 bg-amber-50/80 border-b border-amber-200 text-[11px] text-amber-900 flex items-start gap-2">
            <span class="text-sm">⚠️</span>
            <div class="leading-tight text-amber-800">
              <strong>Aviso da Defesa Civil:</strong> Alertas e avisos meteorológicos operacionais à população são de competência exclusiva da 
              <a href="https://www.gov.br/mdr/pt-br/assuntos/protecao-e-defesa-civil" target="_blank" rel="noopener noreferrer" class="font-bold underline hover:text-amber-950">Defesa Civil</a> e do 
              <a href="https://www.gov.br/cemaden/pt-br" target="_blank" rel="noopener noreferrer" class="font-bold underline hover:text-amber-950">CEMADEN</a> / 
              <a href="https://portal.inmet.gov.br/" target="_blank" rel="noopener noreferrer" class="font-bold underline hover:text-amber-950">INMET</a>.
            </div>
          </div>

          <!-- Lista de Notícias Reais da Região Selecionada -->
          <div class="p-3 flex-1 overflow-y-auto max-h-[480px] space-y-2.5">
            <div v-if="regionNewsList.length === 0" class="text-center py-12 px-4 text-gray-500 text-xs">
              <p class="font-semibold text-gray-700 mb-1">Nenhuma matéria específica indexada para esta região no momento.</p>
              <p class="text-[11px] text-gray-500 mb-3">Você pode visualizar todas as notícias gerais do Brasil no feed abaixo.</p>
              <button 
                @click="selectedRegion = 'brasil'" 
                class="bg-gray-100 hover:bg-gray-200 text-[#003366] px-3 py-1.5 rounded font-bold text-xs border border-gray-300 uppercase transition-colors"
              >
                Ver Notícias do Brasil &rarr;
              </button>
            </div>

            <div 
              v-for="item in regionNewsList" 
              :key="item.id"
              class="p-3 rounded border border-gray-200 hover:border-blue-300 hover:shadow-sm transition-all bg-gray-50/50 hover:bg-white cursor-pointer group flex flex-col justify-between"
              @click="openNewsModal(item)"
            >
              <div>
                <div class="flex justify-between items-center text-[10px] text-gray-500 mb-1.5">
                  <span class="font-bold uppercase text-[#003366]">{{ item.source || 'Portal de Notícias' }}</span>
                  <span>{{ formatDate(item.publishedAt) }}</span>
                </div>
                <h4 class="font-bold text-xs sm:text-sm text-gray-900 group-hover:text-[#003366] line-clamp-2 leading-snug">
                  {{ item.title }}
                </h4>
                <p class="text-[11px] text-gray-600 mt-1 line-clamp-2 leading-relaxed">
                  {{ item.summary }}
                </p>
              </div>
              <div class="mt-2.5 pt-1.5 border-t border-gray-100 flex justify-between items-center text-[10px]">
                <span class="bg-gray-200 text-gray-700 px-1.5 py-0.5 rounded font-semibold uppercase text-[9px]">
                  {{ item.category }}
                </span>
                <span class="text-[#003366] font-bold uppercase group-hover:underline flex items-center gap-0.5">
                  <span>Ler Matéria</span>
                  <span>&rarr;</span>
                </span>
              </div>
            </div>
          </div>

          <!-- Rodapé do Painel -->
          <div class="bg-gray-50 px-3 py-2 border-t border-gray-200 text-[11px] text-gray-500 flex justify-between items-center">
            <span>Fonte das matérias: Feeds RSS Oficiais</span>
            <span class="text-[10px] text-gray-400">Clique na notícia para ler</span>
          </div>
        </div>
      </div>
    </div>

    <!-- CENTRAL DE NOTÍCIAS & ARTIGOS TÉCNICOS -->
    <div class="space-y-4">
      <div class="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-3 border-b border-gray-200 pb-3">
        <div>
          <h3 class="text-xl font-bold text-[#003366] uppercase tracking-wide">
            Notícias e Análises Meteorológicas
          </h3>
          <p class="text-xs sm:text-sm text-gray-600 mt-0.5">
            Publicações e alertas sobre os efeitos do El Niño no Brasil.
          </p>
        </div>

        <!-- Filtros por Categoria -->
        <div class="flex flex-wrap gap-1.5">
          <button 
            v-for="cat in newsCategories" 
            :key="cat"
            @click="selectedCategory = cat"
            :class="[
              'px-3 py-1 text-xs font-bold rounded transition-colors uppercase',
              selectedCategory === cat 
                ? 'bg-[#003366] text-white shadow-sm' 
                : 'bg-gray-100 text-gray-700 hover:bg-gray-200 border border-gray-200'
            ]"
          >
            {{ cat }}
          </button>
        </div>
      </div>

      <!-- Feed de Notícias no Padrão do index.vue -->
      <div v-if="filteredNews.length === 0" class="text-center py-10 text-gray-500 bg-white rounded shadow-sm border border-gray-200">
        Nenhuma notícia encontrada para a categoria selecionada.
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div 
          v-for="item in filteredNews" 
          :key="item.id"
          class="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden hover:shadow-md transition-shadow flex flex-col group cursor-pointer"
          @click="openNewsModal(item)"
        >
          <div class="bg-gray-50 px-4 py-3 border-b border-gray-200 flex justify-between items-center text-xs">
            <span class="font-bold text-gray-500 uppercase">{{ formatDate(item.publishedAt) }}</span>
            <span class="bg-blue-100 text-[#003366] font-bold px-2 py-0.5 rounded text-[10px] uppercase">
              {{ item.category }}
            </span>
          </div>

          <div class="p-4 flex-1 flex flex-col justify-between">
            <div>
              <h4 class="font-bold text-[#003366] text-sm sm:text-base group-hover:underline line-clamp-2">
                {{ item.title }}
              </h4>
              <p class="text-xs text-gray-600 mt-2 line-clamp-3 leading-relaxed">
                {{ item.summary }}
              </p>
            </div>

            <div class="mt-4 pt-3 border-t border-gray-100 flex justify-between items-center text-xs text-gray-500">
              <span class="truncate">Fonte: {{ item.source }}</span>
              <span class="text-[#003366] font-bold uppercase text-[11px] group-hover:underline">
                Ler &rarr;
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Links de Acesso Direto às Bases Oficiais de Dados da NOAA CPC -->
    <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-5 space-y-3">
      <div class="flex justify-between items-center border-b border-gray-200 pb-2">
        <h4 class="text-xs font-bold text-gray-500 uppercase tracking-wider">Bases de Dados e Relatórios Oficiais da NOAA CPC:</h4>
        <span class="text-[10px] text-gray-400">Acesso Público Direto</span>
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-3 text-xs">
        <a href="https://www.cpc.ncep.noaa.gov/data/indices/sstoi.indices" target="_blank" rel="noopener noreferrer" class="p-3 bg-gray-50 hover:bg-blue-50 border border-gray-200 rounded text-gray-700 hover:text-[#003366] transition-colors flex items-center justify-between">
          <div>
            <strong class="block text-[#003366]">NOAA sstoi.indices</strong>
            <span class="text-[11px] text-gray-500">Série temporal mensal (1982-presente)</span>
          </div>
          <svg class="w-4 h-4 text-gray-400 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14"></path></svg>
        </a>

        <a href="https://www.cpc.ncep.noaa.gov/data/indices/wksst8110.for" target="_blank" rel="noopener noreferrer" class="p-3 bg-gray-50 hover:bg-blue-50 border border-gray-200 rounded text-gray-700 hover:text-[#003366] transition-colors flex items-center justify-between">
          <div>
            <strong class="block text-[#003366]">NOAA wksst8110.for</strong>
            <span class="text-[11px] text-gray-500">Relatório de anomalias semanais</span>
          </div>
          <svg class="w-4 h-4 text-gray-400 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14"></path></svg>
        </a>

        <a href="https://www.cpc.ncep.noaa.gov/products/analysis_monitoring/enso_advisory/ensodisc.shtml" target="_blank" rel="noopener noreferrer" class="p-3 bg-gray-50 hover:bg-blue-50 border border-gray-200 rounded text-gray-700 hover:text-[#003366] transition-colors flex items-center justify-between">
          <div>
            <strong class="block text-[#003366]">NOAA ENSO Advisory</strong>
            <span class="text-[11px] text-gray-500">Discussões técnicas e prognóstico</span>
          </div>
          <svg class="w-4 h-4 text-gray-400 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14"></path></svg>
        </a>
      </div>
    </div>

    <!-- MODAL DE LEITURA COMPLETA DA NOTÍCIA -->
    <div 
      v-if="activeNewsModal" 
      class="fixed inset-0 z-50 bg-black/50 backdrop-blur-sm flex items-center justify-center p-4"
      @click.self="activeNewsModal = null"
    >
      <div class="bg-white rounded-lg shadow-xl max-w-2xl w-full max-h-[85vh] overflow-y-auto flex flex-col border border-gray-300">
        <!-- Header do Modal -->
        <div class="bg-gray-50 px-6 py-4 border-b border-gray-200 flex justify-between items-start sticky top-0 bg-white">
          <div>
            <span class="text-xs font-bold text-gray-500 uppercase">{{ activeNewsModal.category }} • {{ formatDate(activeNewsModal.publishedAt) }}</span>
            <h3 class="font-bold text-base sm:text-lg text-[#003366] mt-1 leading-snug">{{ activeNewsModal.title }}</h3>
          </div>
          <button @click="activeNewsModal = null" class="text-gray-400 hover:text-gray-700 text-2xl font-bold p-1 leading-none">&times;</button>
        </div>

        <!-- Conteúdo do Modal -->
        <div class="p-6 space-y-4 text-xs sm:text-sm text-gray-700 leading-relaxed">
          <div class="bg-blue-50 border-l-4 border-[#003366] p-3 text-xs text-blue-900 font-medium">
            {{ activeNewsModal.summary }}
          </div>
          <p v-if="activeNewsModal.content" class="whitespace-pre-line text-gray-800">
            {{ activeNewsModal.content }}
          </p>
          <div class="pt-4 border-t border-gray-200 flex justify-between items-center text-xs text-gray-500">
            <span>Fonte: <strong>{{ activeNewsModal.source }}</strong></span>
            <a 
              v-if="activeNewsModal.url" 
              :href="activeNewsModal.url" 
              target="_blank" 
              rel="noopener noreferrer"
              class="bg-[#003366] hover:bg-[#002244] text-white font-bold px-3 py-1.5 rounded transition-colors uppercase text-xs"
            >
              Acessar Link Original &rarr;
            </a>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'

const { token, isAuthenticated } = useAuth()

const config = useRuntimeConfig()
const baseURL = import.meta.server ? (config.apiBaseUrl || config.public.apiBaseUrl) : config.public.apiBaseUrl

// Busca o status do ENOS e as notícias da API Go
const { data: statusData, refresh: refreshStatus } = await useFetch('/elnino/status', { baseURL })
const { data: newsData, refresh: refreshNews } = await useFetch('/elnino/news', { baseURL })

const selectedRegion = ref('sul')
const selectedCategory = ref('Todas')
const activeNewsModal = ref(null)
const isRefreshing = ref(false)

const newsCategories = ['Todas', 'Alertas', 'Agricultura', 'Hidrologia', 'Clima']

const regionNamesMap = {
  sul: { title: 'Região Sul (RS, SC, PR)', match: ['Sul', 'RS', 'SC', 'PR', 'Rio Grande do Sul', 'Santa Catarina', 'Paraná'] },
  sudeste: { title: 'Região Sudeste (SP, MG, RJ, ES)', match: ['Sudeste', 'SP', 'MG', 'RJ', 'ES', 'São Paulo', 'Minas Gerais', 'Rio de Janeiro'] },
  centro_oeste: { title: 'Região Centro-Oeste (MT, MS, GO, DF)', match: ['Centro-Oeste', 'MT', 'MS', 'GO', 'DF', 'Mato Grosso', 'Goiás'] },
  nordeste: { title: 'Região Nordeste (Semiárido)', match: ['Nordeste', 'Bahia', 'Ceará', 'Pernambuco', 'Semiárido'] },
  norte: { title: 'Região Norte (Amazônia Legal)', match: ['Norte', 'Amazônia', 'Amazonas', 'Pará', 'Rondônia'] },
  argentina_uruguai: { title: 'Bacia do Prata (Argentina & Uruguai)', match: ['Argentina', 'Uruguai', 'Sul', 'Brasil'] },
  peru_equador: { title: 'Costa Pacífica (Peru & Equador)', match: ['Peru', 'Equador', 'Costeiro', 'Clima', 'Brasil'] },
  norte_america_sul: { title: 'Norte da América do Sul', match: ['Norte', 'Brasil', 'Clima'] },
  chile: { title: 'Chile & Cordilheira dos Andes', match: ['Chile', 'Clima', 'Brasil'] },
  nino34: { title: 'Setor Niño 3.4 (Boletins Técnicos NOAA)', match: ['Clima', 'NOAA', 'Brasil', 'Alertas'] },
  nino3: { title: 'Setor Niño 3 (Pacífico Leste / NOAA)', match: ['Clima', 'NOAA', 'Brasil'] },
  nino4: { title: 'Setor Niño 4 (Pacífico Central / NOAA)', match: ['Clima', 'NOAA', 'Brasil'] },
  nino12: { title: 'Setor Niño 1+2 (Costa / NOAA)', match: ['Clima', 'NOAA', 'Brasil'] },
  brasil: { title: 'Cobertura Nacional (Brasil)', match: ['Brasil', 'Sul', 'Sudeste', 'Nordeste', 'Norte', 'Centro-Oeste'] }
}

const currentRegionHeader = computed(() => {
  return regionNamesMap[selectedRegion.value] || regionNamesMap.sul
})

const regionNewsList = computed(() => {
  const news = newsData.value || []
  const currentReg = regionNamesMap[selectedRegion.value]
  if (!currentReg) return news.slice(0, 10)

  // Filtra por região compatível ou termos no título/resumo
  const filtered = news.filter(item => {
    const r = (item.region || '').toLowerCase()
    const t = (item.title || '').toLowerCase()
    const s = (item.summary || '').toLowerCase()
    return currentReg.match.some(m => {
      const lower = m.toLowerCase()
      return r.includes(lower) || t.includes(lower) || s.includes(lower)
    })
  })

  // Se houver notícias específicas, retorna; senão traz as mais recentes gerais
  return filtered.length > 0 ? filtered : news.slice(0, 8)
})

const onRegionSelected = (id) => {
  if (regionNamesMap[id]) {
    selectedRegion.value = id
  }
}

const filteredNews = computed(() => {
  const news = newsData.value || []
  if (selectedCategory.value === 'Todas') {
    return news
  }
  return news.filter(n => n.category === selectedCategory.value)
})

const openNewsModal = (item) => {
  activeNewsModal.value = item
}

const formatTempAnomaly = (val) => {
  if (val === undefined || val === null) return '--'
  const num = Number(val)
  const sign = num > 0 ? '+' : ''
  return `${sign}${num.toFixed(2)}°C`
}

const getFaseColor = (status) => {
  if (status === 'El Niño') return 'text-red-700'
  if (status === 'La Niña') return 'text-cyan-700'
  return 'text-[#003366]'
}

const formatDate = (dateString) => {
  if (!dateString) return ''
  const isoStr = typeof dateString === 'string' ? dateString.replace(' ', 'T') : dateString
  const date = new Date(isoStr)
  if (isNaN(date.getTime())) return ''
  try {
    return new Intl.DateTimeFormat('pt-BR', {
      day: '2-digit', month: '2-digit', year: 'numeric'
    }).format(date)
  } catch (e) {
    return ''
  }
}

const refreshData = async () => {
  isRefreshing.value = true
  try {
    await $fetch('/elnino/sync', { method: 'POST', baseURL, headers: { Authorization: `Bearer ${token.value}` } })
    await refreshStatus()
    await refreshNews()
  } catch (e) {
    console.error('Erro ao sincronizar dados', e)
  } finally {
    isRefreshing.value = false
  }
}
</script>
