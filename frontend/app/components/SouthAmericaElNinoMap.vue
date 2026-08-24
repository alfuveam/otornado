<template>
  <div class="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden flex flex-col">
    <!-- Header Institucional com Seletor de Camadas -->
    <div class="bg-gray-50 p-4 flex flex-col sm:flex-row justify-between items-start sm:items-center gap-3 border-b border-gray-200">
      <div>
        <div class="flex items-center gap-2">
          <span class="inline-block w-2.5 h-2.5 rounded-full bg-red-600"></span>
          <h3 class="font-bold text-sm sm:text-base uppercase tracking-wide text-[#003366]">Mapa de Monitoramento: América do Sul & ENOS</h3>
        </div>
        <p class="text-xs text-gray-500 mt-0.5">Selecione uma camada e clique nas regiões do Brasil ou setores oceânicos.</p>
      </div>

      <!-- Seletor de Camada (Layer) Institucional -->
      <div class="flex flex-wrap gap-1 bg-gray-200/80 p-1 rounded border border-gray-300 w-full sm:w-auto">
        <button 
          v-for="layer in layers" 
          :key="layer.id"
          @click="activeLayer = layer.id"
          :class="[
            'px-2.5 py-1 text-xs font-bold rounded transition-colors flex items-center gap-1.5 uppercase',
            activeLayer === layer.id 
              ? 'bg-[#003366] text-white shadow-sm' 
              : 'text-gray-700 hover:text-black hover:bg-gray-300'
          ]"
        >
          <span>{{ layer.icon }}</span>
          <span>{{ layer.label }}</span>
        </button>
      </div>
    </div>

    <!-- Container Cartográfico do Mapa SVG -->
    <div class="relative bg-[#f1f5f9] p-4 min-h-[460px] flex items-center justify-center overflow-hidden select-none border-b border-gray-200">
      
      <!-- SVG Vetorial Cartográfico -->
      <svg 
        viewBox="0 0 900 680" 
        class="w-full h-auto max-h-[540px]"
        xmlns="http://www.w3.org/2000/svg"
      >
        <defs>
          <!-- Textura de Oceano Sóbrio -->
          <pattern id="oceanGrid" width="40" height="40" patternUnits="userSpaceOnUse">
            <path d="M 40 0 L 0 0 0 40" fill="none" stroke="#cbd5e1" stroke-width="0.5" opacity="0.4" />
          </pattern>

          <!-- Piscina de Calor Pacífico -->
          <radialGradient id="pacificPool" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stop-color="#f87171" stop-opacity="0.35" />
            <stop offset="70%" stop-color="#fbbf24" stop-opacity="0.15" />
            <stop offset="100%" stop-color="#f1f5f9" stop-opacity="0" />
          </radialGradient>
        </defs>

        <!-- Fundo Oceânico -->
        <rect width="900" height="680" fill="#f1f5f9" />
        <rect width="900" height="680" fill="url(#oceanGrid)" />

        <!-- Rótulo do Oceano Pacífico e Atlântico -->
        <text x="180" y="90" fill="#94a3b8" font-size="12" font-weight="bold" letter-spacing="3" text-anchor="middle">OCEANO PACÍFICO EQUATORIAL</text>
        <text x="800" y="380" fill="#94a3b8" font-size="12" font-weight="bold" letter-spacing="3" text-anchor="middle">OCEANO ATLÂNTICO</text>

        <!-- Grade de Paralelos e Meridianos Técnicos -->
        <g stroke="#cbd5e1" stroke-width="1" stroke-dasharray="3,3">
          <!-- Linha do Equador 0° -->
          <line x1="40" y1="165" x2="860" y2="165" />
          <text x="50" y="160" fill="#64748b" font-size="10" font-weight="bold">Equador 0°</text>

          <!-- Trópico de Capricórnio 23.5°S -->
          <line x1="40" y1="440" x2="860" y2="440" />
          <text x="50" y="435" fill="#64748b" font-size="10" font-weight="bold">Trópico de Capricórnio 23.5°S</text>

          <!-- Meridianos -->
          <line x1="200" y1="50" x2="200" y2="640" />
          <text x="205" y="650" fill="#64748b" font-size="9">110°W</text>
          <line x1="420" y1="50" x2="420" y2="640" />
          <text x="425" y="650" fill="#64748b" font-size="9">70°W</text>
          <line x1="680" y1="50" x2="680" y2="640" />
          <text x="685" y="650" fill="#64748b" font-size="9">40°W</text>
        </g>

        <!-- ÁREA DO PACÍFICO - BÓIAS NOAA ENOS -->
        <!-- Piscina Térmica -->
        <ellipse cx="240" cy="175" rx="190" ry="70" fill="url(#pacificPool)" pointer-events="none" />

        <!-- Setor Niño 4 -->
        <g 
          class="cursor-pointer transition-all group"
          @mouseenter="hoverItem($event, regionsData.nino4)"
          @mouseleave="clearHover"
          @click="selectRegion('nino4')"
        >
          <rect x="35" y="130" width="100" height="90" rx="3" 
            :fill="selectedId === 'nino4' ? '#fef08a' : '#ffffff'" 
            :stroke="selectedId === 'nino4' ? '#ca8a04' : '#94a3b8'" 
            stroke-width="1.5" stroke-dasharray="3,2" 
            class="hover:fill-sky-50"
          />
          <text x="85" y="170" fill="#003366" font-size="11" font-weight="bold" text-anchor="middle">Niño 4</text>
          <text x="85" y="185" fill="#475569" font-size="9" text-anchor="middle">{{ nino4Label }}</text>
        </g>

        <!-- Setor Niño 3.4 (Principal) -->
        <g 
          class="cursor-pointer transition-all group"
          @mouseenter="hoverItem($event, regionsData.nino34)"
          @mouseleave="clearHover"
          @click="selectRegion('nino34')"
        >
          <rect x="140" y="125" width="115" height="100" rx="3" 
            :fill="selectedId === 'nino34' ? '#fee2e2' : '#ffffff'" 
            :stroke="selectedId === 'nino34' ? '#dc2626' : '#dc2626'" 
            stroke-width="2" 
            class="hover:fill-red-50"
          />
          <text x="197" y="165" fill="#991b1b" font-size="12" font-weight="bold" text-anchor="middle">Niño 3.4 [Ref. Oficial]</text>
          <text x="197" y="182" fill="#b91c1c" font-size="10" font-weight="bold" text-anchor="middle">{{ nino34Label }}</text>
          <circle cx="197" cy="140" r="3.5" fill="#dc2626" />
        </g>

        <!-- Setor Niño 3 -->
        <g 
          class="cursor-pointer transition-all group"
          @mouseenter="hoverItem($event, regionsData.nino3)"
          @mouseleave="clearHover"
          @click="selectRegion('nino3')"
        >
          <rect x="260" y="130" width="95" height="90" rx="3" 
            :fill="selectedId === 'nino3' ? '#fef08a' : '#ffffff'" 
            :stroke="selectedId === 'nino3' ? '#ca8a04' : '#94a3b8'" 
            stroke-width="1.5" stroke-dasharray="3,2" 
            class="hover:fill-sky-50"
          />
          <text x="307" y="170" fill="#003366" font-size="11" font-weight="bold" text-anchor="middle">Niño 3</text>
          <text x="307" y="185" fill="#475569" font-size="9" text-anchor="middle">{{ nino3Label }}</text>
        </g>

        <!-- Setor Niño 1+2 (Costa do Peru/Equador - 100% no Oceano Pacífico) -->
        <g 
          class="cursor-pointer transition-all group"
          @mouseenter="hoverItem($event, regionsData.nino12)"
          @mouseleave="clearHover"
          @click="selectRegion('nino12')"
        >
          <rect x="360" y="145" width="65" height="75" rx="3" 
            :fill="selectedId === 'nino12' ? '#ffedd5' : '#ffffff'" 
            :stroke="selectedId === 'nino12' ? '#ea580c' : '#ea580c'" 
            stroke-width="1.5" 
            class="hover:fill-orange-50"
          />
          <text x="392" y="180" fill="#9a3412" font-size="10" font-weight="bold" text-anchor="middle">Niño 1+2</text>
          <text x="392" y="195" fill="#c2410c" font-size="8.5" text-anchor="middle">{{ nino12Label }}</text>
        </g>

        <!-- CONTINENTE SUL-AMERICANO: PAÍSES VIZINHOS -->
        <!-- Colômbia / Venezuela / Guianas -->
        <path 
          d="M 435,120 L 490,100 L 560,95 L 610,115 L 610,145 L 560,170 L 490,165 L 438,145 Z" 
          fill="#e2e8f0" stroke="#94a3b8" stroke-width="1.2"
          class="hover:fill-slate-300 cursor-pointer transition-colors"
          @mouseenter="hoverItem($event, regionsData.norte_america_sul)"
          @mouseleave="clearHover"
          @click="selectRegion('norte_america_sul')"
        />
        <text x="520" y="135" fill="#475569" font-size="10" font-weight="bold" text-anchor="middle" pointer-events="none">Colômbia / Venezuela</text>

        <!-- Peru & Equador (Costa Oeste a partir de X=435) -->
        <path 
          d="M 438,145 L 485,165 L 480,240 L 450,300 L 435,265 L 432,190 Z" 
          fill="#e2e8f0" stroke="#94a3b8" stroke-width="1.2"
          class="hover:fill-slate-300 cursor-pointer transition-colors"
          @mouseenter="hoverItem($event, regionsData.peru_equador)"
          @mouseleave="clearHover"
          @click="selectRegion('peru_equador')"
        />
        <text x="455" y="225" fill="#475569" font-size="10" font-weight="bold" text-anchor="middle" pointer-events="none">Peru</text>

        <!-- Bolívia & Paraguai -->
        <path 
          d="M 480,240 L 540,240 L 560,340 L 520,380 L 475,340 L 480,240 Z" 
          fill="#e2e8f0" stroke="#94a3b8" stroke-width="1.2"
          class="hover:fill-slate-300 cursor-pointer transition-colors"
          @mouseenter="hoverItem($event, regionsData.bolivia_paraguai)"
          @mouseleave="clearHover"
          @click="selectRegion('bolivia_paraguai')"
        />
        <text x="515" y="295" fill="#475569" font-size="10" font-weight="bold" text-anchor="middle" pointer-events="none">Bolívia / Paraguai</text>

        <!-- Chile -->
        <path 
          d="M 450,300 L 475,340 L 465,490 L 450,600 L 440,600 L 438,450 L 445,330 Z" 
          fill="#e2e8f0" stroke="#94a3b8" stroke-width="1.2"
          class="hover:fill-slate-300 cursor-pointer transition-colors"
          @mouseenter="hoverItem($event, regionsData.chile)"
          @mouseleave="clearHover"
          @click="selectRegion('chile')"
        />
        <text x="445" y="460" fill="#475569" font-size="9" text-anchor="middle" pointer-events="none" transform="rotate(-80 445 460)">Chile</text>

        <!-- Argentina & Uruguai -->
        <path 
          d="M 475,340 L 520,380 L 540,430 L 545,465 L 515,580 L 450,600 L 465,490 Z" 
          :fill="getArgentinaFill()" 
          stroke="#64748b" stroke-width="1.2"
          class="hover:opacity-90 cursor-pointer transition-all"
          @mouseenter="hoverItem($event, regionsData.argentina_uruguai)"
          @mouseleave="clearHover"
          @click="selectRegion('argentina_uruguai')"
        />
        <text x="495" y="460" fill="#1e293b" font-size="11" font-weight="bold" text-anchor="middle" pointer-events="none">Argentina / Uruguai</text>

        <!-- ============================================== -->
        <!-- BRASIL - DIVIDIDO EM 5 GRANDES REGIÕES OFICIAIS -->
        <!-- ============================================== -->

        <!-- 1. REGIÃO NORTE DO BRASIL -->
        <path 
          d="M 490,165 L 560,170 L 610,145 L 650,175 L 640,240 L 590,260 L 540,240 L 480,240 L 485,165 Z" 
          :fill="getRegionFill('norte')"
          :stroke="selectedId === 'norte' ? '#003366' : '#475569'" 
          :stroke-width="selectedId === 'norte' ? '3' : '1.5'"
          class="cursor-pointer transition-all hover:brightness-105"
          @mouseenter="hoverItem($event, regionsData.norte)"
          @mouseleave="clearHover"
          @click="selectRegion('norte')"
        />
        <text x="560" y="210" fill="#0f172a" font-size="13" font-weight="bold" text-anchor="middle" pointer-events="none">NORTE</text>
        <text x="560" y="226" fill="#7c2d12" font-size="9.5" font-weight="bold" text-anchor="middle" pointer-events="none">{{ getRegionTag('norte') }}</text>

        <!-- 2. REGIÃO NORDESTE DO BRASIL -->
        <path 
          d="M 650,175 L 750,210 L 765,260 L 710,310 L 670,290 L 640,240 Z" 
          :fill="getRegionFill('nordeste')"
          :stroke="selectedId === 'nordeste' ? '#003366' : '#475569'" 
          :stroke-width="selectedId === 'nordeste' ? '3' : '1.5'"
          class="cursor-pointer transition-all hover:brightness-105"
          @mouseenter="hoverItem($event, regionsData.nordeste)"
          @mouseleave="clearHover"
          @click="selectRegion('nordeste')"
        />
        <text x="705" y="245" fill="#0f172a" font-size="13" font-weight="bold" text-anchor="middle" pointer-events="none">NORDESTE</text>
        <text x="705" y="261" fill="#7c2d12" font-size="9.5" font-weight="bold" text-anchor="middle" pointer-events="none">{{ getRegionTag('nordeste') }}</text>

        <!-- 3. REGIÃO CENTRO-OESTE DO BRASIL -->
        <path 
          d="M 540,240 L 590,260 L 635,265 L 645,350 L 590,370 L 560,340 Z" 
          :fill="getRegionFill('centro_oeste')"
          :stroke="selectedId === 'centro_oeste' ? '#003366' : '#475569'" 
          :stroke-width="selectedId === 'centro_oeste' ? '3' : '1.5'"
          class="cursor-pointer transition-all hover:brightness-105"
          @mouseenter="hoverItem($event, regionsData.centro_oeste)"
          @mouseleave="clearHover"
          @click="selectRegion('centro_oeste')"
        />
        <text x="590" y="310" fill="#0f172a" font-size="12" font-weight="bold" text-anchor="middle" pointer-events="none">CENTRO-OESTE</text>
        <text x="590" y="326" fill="#854d0e" font-size="9.5" font-weight="bold" text-anchor="middle" pointer-events="none">{{ getRegionTag('centro_oeste') }}</text>

        <!-- 4. REGIÃO SUDESTE DO BRASIL -->
        <path 
          d="M 635,265 L 670,290 L 710,310 L 690,370 L 630,395 L 610,380 L 590,370 L 645,350 Z" 
          :fill="getRegionFill('sudeste')"
          :stroke="selectedId === 'sudeste' ? '#003366' : '#475569'" 
          :stroke-width="selectedId === 'sudeste' ? '3' : '1.5'"
          class="cursor-pointer transition-all hover:brightness-105"
          @mouseenter="hoverItem($event, regionsData.sudeste)"
          @mouseleave="clearHover"
          @click="selectRegion('sudeste')"
        />
        <text x="655" y="340" fill="#0f172a" font-size="12" font-weight="bold" text-anchor="middle" pointer-events="none">SUDESTE</text>
        <text x="655" y="356" fill="#854d0e" font-size="9.5" font-weight="bold" text-anchor="middle" pointer-events="none">{{ getRegionTag('sudeste') }}</text>

        <!-- 5. REGIÃO SUL DO BRASIL -->
        <path 
          d="M 560,340 L 590,370 L 610,380 L 630,395 L 590,460 L 545,465 L 540,430 L 520,380 Z" 
          :fill="getRegionFill('sul')"
          :stroke="selectedId === 'sul' ? '#003366' : '#0369a1'" 
          :stroke-width="selectedId === 'sul' ? '3.5' : '2'"
          class="cursor-pointer transition-all hover:brightness-105"
          @mouseenter="hoverItem($event, regionsData.sul)"
          @mouseleave="clearHover"
          @click="selectRegion('sul')"
        />
        <text x="575" y="415" fill="#0c4a6e" font-size="13" font-weight="bold" text-anchor="middle" pointer-events="none">SUL</text>
        <text x="575" y="431" fill="#0369a1" font-size="9.5" font-weight="bold" text-anchor="middle" pointer-events="none">{{ getRegionTag('sul') }}</text>

        <!-- Ícones de Alerta Técnicos -->
        <g pointer-events="none">
          <!-- Alerta Sul (Tempestades / Inundações) -->
          <g transform="translate(575, 442)">
            <circle cx="0" cy="0" r="7.5" fill="#dc2626" stroke="#ffffff" stroke-width="1.5" />
            <text x="0" y="3" fill="#ffffff" font-size="8" font-weight="bold" text-anchor="middle">⚡</text>
          </g>

          <!-- Alerta Seca Nordeste & Amazônia -->
          <g transform="translate(710, 220)">
            <circle cx="0" cy="0" r="6.5" fill="#ea580c" stroke="#ffffff" stroke-width="1" />
            <text x="0" y="2.5" fill="#ffffff" font-size="7.5" text-anchor="middle">☀️</text>
          </g>
          <g transform="translate(530, 190)">
            <circle cx="0" cy="0" r="6.5" fill="#ea580c" stroke="#ffffff" stroke-width="1" />
            <text x="0" y="2.5" fill="#ffffff" font-size="7.5" text-anchor="middle">☀️</text>
          </g>

          <!-- Calor Sudeste / Centro-Oeste -->
          <g transform="translate(620, 310)">
            <circle cx="0" cy="0" r="6.5" fill="#e11d48" stroke="#ffffff" stroke-width="1" />
            <text x="0" y="2.5" fill="#ffffff" font-size="7.5" text-anchor="middle">🌡️</text>
          </g>
        </g>
      </svg>

      <!-- Tooltip Flutuante Interativo e Clicável -->
      <div 
        v-if="hoveredInfo" 
        class="absolute z-20 bg-white text-gray-900 border-2 border-[#003366] p-3 rounded-lg shadow-xl max-w-xs transition-all duration-100 text-left cursor-pointer group hover:shadow-2xl"
        :style="{ left: tooltipPos.x + 'px', top: tooltipPos.y + 'px' }"
        @mouseenter="cancelClear"
        @mouseleave="clearHover"
        @click.stop="selectRegion(hoveredInfo.id)"
      >
        <div class="flex items-center justify-between gap-2 border-b border-gray-200 pb-1.5 mb-1.5">
          <span class="font-bold text-xs text-[#003366] uppercase">{{ hoveredInfo.title }}</span>
          <span class="text-[10px] px-1.5 py-0.5 rounded font-bold uppercase" :class="hoveredInfo.badgeClass">
            {{ hoveredInfo.badge }}
          </span>
        </div>
        <p class="text-xs text-gray-700 leading-snug">{{ hoveredInfo.shortDesc }}</p>
        <div class="mt-2.5 text-[10px] text-gray-600 flex justify-between items-center font-medium border-t border-gray-100 pt-2">
          <span class="font-semibold">{{ hoveredInfo.stat1 }}</span>
          <button 
            @click.stop="selectRegion(hoveredInfo.id)"
            class="bg-[#003366] hover:bg-[#002244] text-white px-2 py-1 rounded font-bold uppercase text-[10px] flex items-center gap-1 transition-colors shadow-sm"
          >
            <span>Ver Detalhes</span>
            <span>&rarr;</span>
          </button>
        </div>
      </div>

      <!-- Barra de Legenda Inferior -->
      <div class="absolute bottom-2 left-2 right-2 bg-white/95 backdrop-blur border border-gray-200 rounded p-2 flex flex-wrap justify-between items-center text-xs text-gray-700 gap-2 shadow-sm">
        <div class="flex items-center gap-2">
          <span class="font-bold text-[#003366] uppercase text-[11px]">Camada:</span>
          <span class="font-semibold">{{ currentLayerLabel }}</span>
        </div>
        <div class="flex items-center gap-3 text-[11px]">
          <template v-if="activeLayer === 'rain'">
            <span class="flex items-center gap-1"><span class="w-3 h-3 rounded bg-[#bae6fd] border border-blue-400 inline-block"></span> Chuva Acima (+100%)</span>
            <span class="flex items-center gap-1"><span class="w-3 h-3 rounded bg-[#fed7aa] border border-orange-400 inline-block"></span> Seca / Déficit (-60%)</span>
            <span class="flex items-center gap-1"><span class="w-3 h-3 rounded bg-[#fef08a] border border-yellow-400 inline-block"></span> Irregular</span>
          </template>
          <template v-else-if="activeLayer === 'temp'">
            <span class="flex items-center gap-1"><span class="w-3 h-3 rounded bg-[#fecaca] border border-red-400 inline-block"></span> Muito Acima da Média Climatológica</span>
            <span class="flex items-center gap-1"><span class="w-3 h-3 rounded bg-[#fed7aa] border border-orange-400 inline-block"></span> Acima da Média Climatológica</span>
          </template>
          <template v-else>
            <span class="flex items-center gap-1"><span class="w-3 h-3 rounded bg-[#fecaca] border border-red-500 inline-block"></span> Alto Risco (Tempestades)</span>
            <span class="flex items-center gap-1"><span class="w-3 h-3 rounded bg-[#fef08a] border border-yellow-500 inline-block"></span> Moderado</span>
          </template>
        </div>
      </div>
    </div>

    <!-- Rodapé de Proveniência Científica dos Dados do Mapa -->
    <div class="bg-gray-50 px-4 py-2.5 border-t border-gray-200 flex flex-wrap justify-between items-center text-[11px] text-gray-600 gap-2">
      <div class="flex items-center gap-1.5 flex-wrap">
        <span class="font-bold text-[#003366] uppercase">Origem dos Dados Cartográficos & Climáticos:</span>
        <span>Prognóstico Sazonal: <a href="https://www.cptec.inpe.br/" target="_blank" rel="noopener noreferrer" class="font-semibold underline text-[#003366] hover:text-blue-800">CPTEC/INPE</a> e <a href="https://portal.inmet.gov.br/" target="_blank" rel="noopener noreferrer" class="font-semibold underline text-[#003366] hover:text-blue-800">INMET (1991-2020)</a></span>
        <span>•</span>
        <span>Rede de Bóias: <a href="https://www.cpc.ncep.noaa.gov/data/indices/" target="_blank" rel="noopener noreferrer" class="font-semibold underline text-[#003366] hover:text-blue-800">NOAA CPC / TAO-TRITON</a></span>
      </div>
      <div class="text-gray-500 font-medium">
        Climatologia OISST v2.1
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'

const props = defineProps({
  modelValue: {
    type: String,
    default: 'sul'
  },
  currentIndices: {
    type: Object,
    default: () => ({})
  }
})

const emit = defineEmits(['update:modelValue', 'select-region'])

const selectedId = computed({
  get: () => props.modelValue,
  set: (val) => {
    emit('update:modelValue', val)
    emit('select-region', val)
  }
})

const formatAnomaly = (val, suffix = '') => {
  if (val === undefined || val === null) return '--'
  const sign = val > 0 ? '+' : ''
  return `${sign}${Number(val).toFixed(2)}°C${suffix ? ' ' + suffix : ''}`
}

const nino4Label = computed(() => formatAnomaly(props.currentIndices?.nino4, '(Oeste)'))
const nino34Label = computed(() => formatAnomaly(props.currentIndices?.nino34))
const nino3Label = computed(() => formatAnomaly(props.currentIndices?.nino3, '(Leste)'))
const nino12Label = computed(() => formatAnomaly(props.currentIndices?.nino12))

const activeLayer = ref('rain') // 'rain', 'temp', 'severe'
const hoveredInfo = ref(null)
const tooltipPos = ref({ x: 0, y: 0 })

const layers = [
  { id: 'rain', label: 'Anomalia de Chuva', icon: '🌧️' },
  { id: 'temp', label: 'Anomalia Térmica', icon: '🌡️' },
  { id: 'severe', label: 'Risco de Tempo Severo', icon: '⚡' }
]

const currentLayerLabel = computed(() => {
  return layers.find(l => l.id === activeLayer.value)?.label || ''
})

// Dados técnicos das regiões (combinando diagnósticos sinóticos e dados de bóias em tempo real)
const regionsData = computed(() => ({
  sul: {
    id: 'sul',
    title: 'Região Sul (RS, SC, PR)',
    badge: 'Alerta Crítico',
    badgeClass: 'bg-red-100 text-red-800 border border-red-300',
    shortDesc: 'Chuvas torrenciais persistentes, bloqueio de frentes frias, alto risco de enchentes, granizo e tornados.',
    stat1: 'Precipitação: Acima da Média'
  },
  sudeste: {
    id: 'sudeste',
    title: 'Região Sudeste (SP, MG, RJ, ES)',
    badge: 'Ondas de Calor',
    badgeClass: 'bg-amber-100 text-amber-800 border border-amber-300',
    shortDesc: 'Aumento nas temperaturas médias, ondas de calor e chuvas convectivas irregulares.',
    stat1: 'Padrão: Veranicos & Calor'
  },
  centro_oeste: {
    id: 'centro_oeste',
    title: 'Região Centro-Oeste (MT, MS, GO, DF)',
    badge: 'Calor & Seca Sazonal',
    badgeClass: 'bg-yellow-100 text-yellow-800 border border-yellow-300',
    shortDesc: 'Altas temperaturas, secas atípicas em áreas agrícolas e atraso no início do período úmido.',
    stat1: 'Padrão: Calor Intenso'
  },
  nordeste: {
    id: 'nordeste',
    title: 'Região Nordeste (Semiárido)',
    badge: 'Déficit Hídrico Severo',
    badgeClass: 'bg-orange-100 text-orange-800 border border-orange-300',
    shortDesc: 'Subsidência atmosférica inibe chuvas. Queda drástica no nível de reservatórios do semiárido.',
    stat1: 'Precipitação: Abaixo da Média'
  },
  norte: {
    id: 'norte',
    title: 'Região Norte (Amazônia Legal)',
    badge: 'Seca Severa & Queimadas',
    badgeClass: 'bg-orange-100 text-orange-800 border border-orange-300',
    shortDesc: 'Redução significativa da vazão dos rios amazônicos, elevação do risco de fogo e estresse florestal.',
    stat1: 'Precipitação: Déficit Histórico'
  },
  argentina_uruguai: {
    id: 'argentina_uruguai',
    title: 'Argentina & Uruguai (Bacia do Prata)',
    badge: 'Chuvas Volumosas',
    badgeClass: 'bg-blue-100 text-blue-800 border border-blue-300',
    shortDesc: 'Frentes estacionárias provocam inundações na Bacia do Rio da Prata e Pampa Úmido.',
    stat1: 'Impacto: Cheias Fluviais'
  },
  peru_equador: {
    id: 'peru_equador',
    title: 'Peru & Equador (Costa Pacífica)',
    badge: 'Aquecimento Costeiro',
    badgeClass: 'bg-red-100 text-red-800 border border-red-300',
    shortDesc: 'Aquecimento costeiro anômalo, chuvas intensas no litoral norte.',
    stat1: `SST Costeira: ${nino12Label.value}`
  },
  norte_america_sul: {
    id: 'norte_america_sul',
    title: 'Norte da América do Sul',
    badge: 'Estiagem Tropical',
    badgeClass: 'bg-orange-100 text-orange-800 border border-orange-300',
    shortDesc: 'Redução da pluviosidade tropical no norte da Colômbia e Venezuela.',
    stat1: 'Padrão: Estiagem'
  },
  chile: {
    id: 'chile',
    title: 'Chile',
    badge: 'Inverno Chuvoso',
    badgeClass: 'bg-blue-100 text-blue-800 border border-blue-300',
    shortDesc: 'Passagem frequente de frentes no centro do país e nevascas nos Andes.',
    stat1: 'Precipitação: Acima da Média'
  },
  nino34: {
    id: 'nino34',
    title: 'Bóia NOAA: Setor Niño 3.4',
    badge: 'Índice Oficial ENOS',
    badgeClass: 'bg-red-100 text-red-800 border border-red-300',
    shortDesc: 'Região de referência internacional da NOAA para determinação da fase ENOS.',
    stat1: `Anomalia Medida: ${nino34Label.value}`
  },
  nino3: {
    id: 'nino3',
    title: 'Bóia NOAA: Setor Niño 3',
    badge: 'Pacífico Leste',
    badgeClass: 'bg-orange-100 text-orange-800 border border-orange-300',
    shortDesc: 'Monitora o acoplamento oceano-atmosfera no Pacífico Leste.',
    stat1: `Anomalia Medida: ${nino3Label.value}`
  },
  nino4: {
    id: 'nino4',
    title: 'Bóia NOAA: Setor Niño 4',
    badge: 'Pacífico Central',
    badgeClass: 'bg-sky-100 text-sky-800 border border-sky-300',
    shortDesc: 'Monitora o setor oeste e a piscina quente do Pacífico.',
    stat1: `Anomalia Medida: ${nino4Label.value}`
  },
  nino12: {
    id: 'nino12',
    title: 'Bóia NOAA: Setor Niño 1+2',
    badge: 'El Niño Costeiro',
    badgeClass: 'bg-amber-100 text-amber-800 border border-amber-300',
    shortDesc: 'Mede anomalias térmicas diretas na costa do Peru e Equador.',
    stat1: `Anomalia Medida: ${nino12Label.value}`
  }
}))

// Cores Sóbrias por Camada
const getRegionFill = (region) => {
  if (selectedId.value === region) {
    return '#fef08a' // Amarelo suave de seleção
  }

  if (activeLayer.value === 'rain') {
    if (region === 'sul') return '#bae6fd' // Azul suave chuva
    if (region === 'norte' || region === 'nordeste') return '#fed7aa' // Laranja suave seca
    if (region === 'sudeste' || region === 'centro_oeste') return '#fef9c3' // Amarelo suave
  } else if (activeLayer.value === 'temp') {
    if (region === 'centro_oeste' || region === 'sudeste') return '#fecaca' // Vermelho suave calor
    if (region === 'norte' || region === 'nordeste') return '#fed7aa'
    if (region === 'sul') return '#fef08a'
  } else if (activeLayer.value === 'severe') {
    if (region === 'sul') return '#fecaca' // Vermelho suave risco
    if (region === 'sudeste' || region === 'centro_oeste') return '#fef08a'
    return '#e2e8f0'
  }

  return '#e2e8f0'
}

const getArgentinaFill = () => {
  if (selectedId.value === 'argentina_uruguai') return '#fef08a'
  if (activeLayer.value === 'rain') return '#bae6fd'
  if (activeLayer.value === 'severe') return '#fee2e2'
  return '#e2e8f0'
}

const getRegionTag = (region) => {
  if (activeLayer.value === 'rain') {
    if (region === 'sul') return 'Chuva Acima'
    if (region === 'norte' || region === 'nordeste') return 'Déficit Hídrico'
    return 'Irregular'
  } else if (activeLayer.value === 'temp') {
    if (region === 'centro_oeste' || region === 'sudeste') return 'Calor Intenso'
    return 'Acima da Média'
  } else {
    if (region === 'sul') return 'Tempestades ⚡'
    return 'Moderado'
  }
}

let clearTimer = null

const hoverItem = (event, data) => {
  if (!data) return
  if (clearTimer) {
    clearTimeout(clearTimer)
    clearTimer = null
  }
  hoveredInfo.value = data
  const parentRect = event.currentTarget.closest('.relative').getBoundingClientRect()
  tooltipPos.value = {
    x: Math.min(Math.max(10, event.clientX - parentRect.left + 15), parentRect.width - 270),
    y: Math.min(Math.max(10, event.clientY - parentRect.top - 30), parentRect.height - 120)
  }
}

const cancelClear = () => {
  if (clearTimer) {
    clearTimeout(clearTimer)
    clearTimer = null
  }
}

const clearHover = () => {
  if (clearTimer) clearTimeout(clearTimer)
  clearTimer = setTimeout(() => {
    hoveredInfo.value = null
  }, 150)
}

const selectRegion = (id) => {
  selectedId.value = id
  // Scroll suave se estiver em mobile/tablet
  if (typeof window !== 'undefined' && window.innerWidth < 1024) {
    const el = document.getElementById('diagnostic-panel')
    if (el) {
      el.scrollIntoView({ behavior: 'smooth', block: 'start' })
    }
  }
}
</script>
