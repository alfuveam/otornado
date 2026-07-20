<template>
  <div class="h-screen flex flex-col bg-gray-100 overflow-hidden">
    <!-- Header -->
    <header class="bg-[#003366] text-white px-4 py-3 flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 shrink-0">
      <div class="flex items-center gap-2 sm:gap-4 flex-wrap w-full sm:w-auto">
        <NuxtLink to="/dashboard" class="text-gray-300 hover:text-white flex items-center gap-1 font-bold text-sm shrink-0">
          &larr; Voltar
        </NuxtLink>
        <div class="h-6 w-px bg-blue-800 hidden sm:block"></div>
        <input 
          v-model="report.title" 
          placeholder="Título do Boletim" 
          class="bg-transparent border-none text-base sm:text-lg font-bold placeholder-gray-400 focus:outline-none focus:ring-1 focus:ring-blue-500 px-2 w-full sm:w-80 md:w-96"
        />
        <div class="flex items-center gap-2 mt-2 sm:mt-0 w-full sm:w-auto justify-end">
          <span v-if="saving" class="text-xs text-blue-300 animate-pulse">Salvando...</span>
          <span v-else class="text-xs text-blue-300">Salvo (Auto-save)</span>
        </div>
      </div>
      <div class="flex items-center gap-2 sm:gap-3 w-full sm:w-auto justify-end">
        <button @click="generatePDF" :disabled="compiling" class="bg-green-600 hover:bg-green-700 text-white px-3 sm:px-4 py-2 rounded text-xs sm:text-sm font-bold uppercase transition-colors shadow-sm flex items-center gap-2 w-full sm:w-auto justify-center">
          <svg v-if="compiling" class="animate-spin h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
          <svg v-else class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"></path>
          </svg>
          <span class="hidden sm:inline">{{ compiling ? 'Compilando...' : 'Compilar PDF' }}</span>
          <span class="sm:hidden">PDF</span>
        </button>
        <button @click="forceSave" class="bg-blue-600 hover:bg-blue-700 px-3 sm:px-4 py-2 rounded text-xs sm:text-sm font-bold uppercase w-full sm:w-auto justify-center">
          Salvar
        </button>
      </div>
    </header>

    <div v-if="pending" class="flex-1 flex items-center justify-center">
      <div class="animate-spin h-8 w-8 border-4 border-[#003366] border-t-transparent rounded-full"></div>
    </div>

    <!-- Main Workspace -->
    <div v-else class="flex-1 flex flex-col md:flex-row overflow-y-auto md:overflow-hidden">
      
      <!-- Left Sidebar (Pages) -->
      <aside class="w-full md:w-64 bg-white border-b md:border-b-0 md:border-r border-gray-200 flex flex-col shrink-0 min-h-[150px] md:min-h-0">
        <div class="p-3 border-b border-gray-200 flex justify-between items-center bg-gray-50">
          <h3 class="font-bold text-gray-700 text-sm uppercase">Páginas</h3>
          <button @click="addPage" class="text-[#003366] hover:bg-gray-200 p-1 rounded" title="Nova Página">
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4"></path></svg>
          </button>
        </div>
        <div class="flex-1 overflow-y-auto p-2 space-y-1">
          <div 
            v-for="(page, index) in report.pages" 
            :key="index"
            @click="selectPage(index)"
            :class="['p-2 rounded cursor-pointer border transition-colors flex justify-between items-center group', selectedPageIndex === index ? 'bg-blue-50 border-blue-200' : 'bg-white border-transparent hover:bg-gray-100']"
          >
            <input 
              v-model="page.title" 
              class="bg-transparent border-none text-sm font-medium focus:outline-none w-full mr-2 truncate text-gray-700"
              @click.stop
            />
            <button @click.stop="removePage(index)" class="text-red-400 hover:text-red-600 opacity-0 group-hover:opacity-100 p-1" title="Excluir">
              &times;
            </button>
          </div>
        </div>
      </aside>

      <!-- Middle (Editor) -->
      <main class="flex-1 flex flex-col min-w-0 md:min-w-[400px] border-b md:border-b-0 md:border-r border-gray-200 bg-white shadow-inner relative min-h-[500px] md:min-h-0">
        <div v-if="report.pages.length === 0" class="flex-1 flex items-center justify-center text-gray-400">
          Crie uma página na barra lateral para começar a editar.
        </div>
        <div v-else class="flex-1 flex flex-col h-full overflow-hidden">
          <div class="bg-gray-50 px-4 py-2 border-b border-gray-200 flex justify-between items-center shrink-0">
            <h2 class="text-sm font-bold text-gray-600 uppercase">{{ report.pages[selectedPageIndex].title || 'Sem Título' }}</h2>
            <button @click="generateIA" :disabled="loadingIA" class="bg-[#B30000] hover:bg-red-800 text-white px-3 py-1.5 rounded-sm text-xs font-bold disabled:opacity-50 transition-colors shadow flex items-center gap-2 uppercase">
              <svg v-if="loadingIA" class="animate-spin h-3 w-3" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
              {{ loadingIA ? 'Processando IA...' : 'Gerar Oficial (IA)' }}
            </button>
          </div>
          <!-- The editor component. We pass the v-model for the current page -->
          <RichEditor v-model="report.pages[selectedPageIndex].content" class="flex-1 h-full" />
        </div>
      </main>

      <!-- Right (PDF Preview) -->
      <aside class="w-full md:w-[400px] lg:flex-1 bg-gray-50 flex flex-col min-h-[500px] md:min-h-0">
        <div class="p-3 border-b border-gray-200 bg-gray-100 flex justify-between items-center shrink-0">
          <h3 class="font-bold text-gray-700 text-sm uppercase">Pré-visualização do Documento</h3>
          
          <div class="flex items-center gap-2">
            <input type="checkbox" id="isPublic" v-model="report.isPublic" class="w-4 h-4 text-[#003366] rounded border-gray-300">
            <label for="isPublic" class="text-xs font-bold text-gray-700 uppercase">Tornar Público</label>
          </div>
        </div>
        
        <div class="flex-1 p-4 overflow-hidden flex flex-col relative">
          <!-- O PDF Blob Viewer -->
          <iframe 
            v-if="pdfDataUrl" 
            :src="pdfDataUrl" 
            class="w-full h-full border border-gray-300 shadow-lg rounded bg-white"
            title="PDF Preview"
          ></iframe>
          <div v-else class="flex-1 flex flex-col items-center justify-center text-gray-400 bg-white border border-dashed border-gray-300 rounded m-4">
            <svg class="w-16 h-16 mb-4 text-gray-300" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"></path></svg>
            <p class="font-medium text-sm">Nenhum PDF compilado ainda.</p>
            <p class="text-xs mt-1">Clique em "Compilar PDF" para visualizar o documento oficial.</p>
          </div>
        </div>
      </aside>
    </div>

    <ClientOnly>
      <AiSelectionHelper />
    </ClientOnly>
  </div>
</template>

<script setup>
import { ref, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useLocalStorage, watchDebounced } from '@vueuse/core'
import RichEditor from '~/components/RichEditor.vue'

definePageMeta({
  middleware: [
    function () {
      const { isAuthenticated } = useAuth()
      if (!isAuthenticated.value) return navigateTo('/')
    }
  ],
  layout: false // Hide default navbar/footer for Overleaf style
})

const route = useRoute()
const router = useRouter()
const config = useRuntimeConfig()
const { token } = useAuth()
const apiBase = config.public.apiBaseUrl

const reportId = route.params.id
const isNew = reportId === 'new'

const pending = ref(false)
const saving = ref(false)
const compiling = ref(false)
const pdfDataUrl = ref(null)

const selectedPageIndex = ref(0)
const loadingIA = ref(false)

const report = ref({
  id: null,
  title: 'Boletim Sem Título',
  description: '',
  publishText: '',
  isPublic: false,
  pages: [
    { title: 'Introdução', content: '<p>Comece a escrever...</p>', pageOrder: 0 }
  ]
})

// IA config
const apiProvider = useLocalStorage('tornado-provider', 'gemini')
const apiKey = useLocalStorage('tornado-apikey', '')

const html2pdfReady = ref(false)

// Inject html2pdf script
onMounted(() => {
  if (window.html2pdf) {
    html2pdfReady.value = true
  } else {
    const script = document.createElement('script')
    script.src = 'https://cdnjs.cloudflare.com/ajax/libs/html2pdf.js/0.10.1/html2pdf.bundle.min.js'
    script.onload = () => {
      console.log('[PDF] html2pdf loaded successfully')
      html2pdfReady.value = true
    }
    script.onerror = (e) => {
      console.error('[PDF] Failed to load html2pdf from CDN', e)
    }
    document.head.appendChild(script)
  }
  
  if (!isNew) {
    fetchReport()
  }
})

// Auto-gerar o PDF inicial quando o relatório terminar de carregar e a biblioteca estiver pronta
watch([html2pdfReady, pending], ([isReady, isPending]) => {
  if (isReady && !isPending && !isNew && report.value.id && !pdfDataUrl.value) {
    setTimeout(() => {
      generatePDF()
    }, 500)
  }
})

const fetchReport = async () => {
  pending.value = true
  try {
    // We get the reports from /reports/me and find this one.
    // In a real app we'd have GET /reports/:id, but we can just filter it.
    const allReports = await $fetch(`${apiBase}/reports/me`, {
      headers: { Authorization: `Bearer ${token.value}` }
    })
    const found = allReports.find(r => r.id === reportId)
    if (found) {
      report.value = found
      if (!report.value.pages || report.value.pages.length === 0) {
        report.value.pages = [{ title: 'Página 1', content: report.value.publishText || '', pageOrder: 0 }]
      }
    } else {
      alert("Relatório não encontrado")
      router.push('/dashboard')
    }
  } catch (e) {
    alert("Erro ao carregar")
  } finally {
    pending.value = false
  }
}

// Auto-save: Watch for deep changes in report and debounce 3 seconds
watchDebounced(report, async (newVal, oldVal) => {
  // If it's new and has no ID, don't auto-save until manual first save.
  // Actually, we can auto-create it immediately on first auto-save.
  if (pending.value) return // Don't save while loading
  await forceSave()
}, { debounce: 3001, deep: true })

const forceSave = async () => {
  saving.value = true
  try {
    const url = report.value.id ? `${apiBase}/reports/${report.value.id}` : `${apiBase}/reports`
    const method = report.value.id ? 'PUT' : 'POST'
    
    // Ensure pageOrder is set correctly
    report.value.pages.forEach((p, idx) => p.pageOrder = idx)
    
    const res = await $fetch(url, {
      method,
      headers: { Authorization: `Bearer ${token.value}` },
      body: report.value
    })
    
    if (!report.value.id && res.id) {
      report.value.id = res.id
      // Update URL without reloading page
      window.history.replaceState({}, '', `/editor/${res.id}`)
    }

    // Sync pages from response so we have the server-generated UUIDs
    if (res.pages && res.pages.length > 0) {
      // Preserve current editing content but update IDs
      for (let i = 0; i < res.pages.length && i < report.value.pages.length; i++) {
        report.value.pages[i].id = res.pages[i].id
        report.value.pages[i].reportId = res.pages[i].reportId
      }
    }
  } catch (e) {
    console.error("Auto-save failed", e)
  } finally {
    saving.value = false
  }
}

const addPage = () => {
  report.value.pages.push({
    title: `Página ${report.value.pages.length + 1}`,
    content: '<p></p>',
    pageOrder: report.value.pages.length
  })
  selectedPageIndex.value = report.value.pages.length - 1
}

const removePage = (index) => {
  if (report.value.pages.length <= 1) {
    alert("O relatório precisa ter pelo menos uma página.")
    return
  }
  if (confirm("Excluir esta página?")) {
    report.value.pages.splice(index, 1)
    if (selectedPageIndex.value >= report.value.pages.length) {
      selectedPageIndex.value = report.value.pages.length - 1
    }
  }
}

const selectPage = (index) => {
  selectedPageIndex.value = index
}

const generatePDF = async () => {
  console.log('[PDF] generatePDF called')
  
  if (!window.html2pdf) {
    alert("A biblioteca de PDF ainda não carregou. Tente novamente em alguns segundos.")
    return
  }
  compiling.value = true
  
  try {
    // Build HTML in memory
    const container = document.createElement('div')
    container.className = 'pdf-compiled-container'
    container.style.width = '210mm'  // A4 width
    container.style.fontFamily = 'serif'

    for (let i = 0; i < report.value.pages.length; i++) {
      const page = report.value.pages[i]
      console.log(`[PDF] Page ${i}: title="${page.title}", content length=${(page.content || '').length}`)
      
      const pageDiv = document.createElement('div')
      pageDiv.className = 'pdf-page-div'
      pageDiv.style.padding = '20mm'
      // No minHeight: forcing exactly 297mm plus a page break overflows the
      // sheet by a rounding hair and yields a blank page after each one.
      // Break only BETWEEN pages, never after the last.
      if (i < report.value.pages.length - 1) {
        pageDiv.style.pageBreakAfter = 'always'
      }

      const content = document.createElement('div')
      content.style.fontSize = '12pt'
      content.style.lineHeight = '1.5'
      content.innerHTML = page.content || ''

      pageDiv.appendChild(content)
      container.appendChild(pageDiv)
    }

    // Fix: attach container off-screen temporarily so html2canvas can load images properly
    container.style.position = 'absolute'
    container.style.top = '0'
    container.style.left = '0'
    container.style.zIndex = '-9999'
    // Do not use opacity 0, as html2canvas might not load it or might capture it empty.
    document.body.appendChild(container)

    // Processar imagens para evitar problemas de CORS no html2canvas
    const images = container.querySelectorAll('img')
    images.forEach(img => {
      if (img.src && img.src.startsWith('http') && !img.src.includes('/api/proxy') && !img.src.includes(window.location.origin)) {
        img.crossOrigin = 'anonymous'
        img.src = '/api/proxy?url=' + encodeURIComponent(img.src)
      }
    })

    // Limpar imagens vazias ou inválidas antes do html2canvas para evitar travamentos
    images.forEach(img => {
      if (!img.getAttribute('src') || img.getAttribute('src').trim() === '') {
        img.parentNode.removeChild(img) // Remove a imagem quebrada
      }
    })

    // Recoletar imagens válidas
    const validImages = container.querySelectorAll('img')

    // Aguardar o carregamento com limite de tempo (timeout de 3 segundos)
    await Promise.all(Array.from(validImages).map(img => {
      if (img.complete) return Promise.resolve()
      return new Promise(resolve => {
        const timeout = setTimeout(resolve, 3001)
        img.onload = () => { clearTimeout(timeout); resolve() }
        img.onerror = () => { clearTimeout(timeout); resolve() }
      })
    }))

    // REMOVE from body and clear styles BEFORE handing to html2pdf
    document.body.removeChild(container)
    container.style.position = ''
    container.style.top = ''
    container.style.left = ''
    container.style.zIndex = ''

    const opt = {
      margin:       0,
      filename:     `${report.value.title || 'boletim'}.pdf`,
      image:        { type: 'jpeg', quality: 0.98 },
      html2canvas:  {
        scale: 2,
        useCORS: true
      },
      jsPDF:        { unit: 'mm', format: 'a4', orientation: 'portrait' }
    };
    
    console.log('[PDF] Calling html2pdf...')
    const pdfBlob = await window.html2pdf().set(opt).from(container).output('blob')
    console.log('[PDF] PDF generated, blob size:', pdfBlob.size)
    
    // Revoke old URL if it exists
    if (pdfDataUrl.value && pdfDataUrl.value.startsWith('blob:')) {
      URL.revokeObjectURL(pdfDataUrl.value)
    }
    
    const blobUrl = URL.createObjectURL(pdfBlob)
    pdfDataUrl.value = blobUrl
    console.log('[PDF] Done!')
    
  } catch (err) {
    alert("Erro ao compilar o PDF: " + err.message)
    console.error('[PDF] Error:', err)
  } finally {
    compiling.value = false
  }
}

const generateIA = async () => {
  if (!apiKey.value) {
    alert("Por favor, configure sua API Key de IA nas Configurações do painel.")
    return
  }
  
  loadingIA.value = true
  try {
    const currentPageContent = report.value.pages[selectedPageIndex.value].content
    
    // Envia o conteúdo atual para a IA revisar ou gerar oficial
    const res = await $fetch(`${apiBase}/generate`, {
      method: 'POST',
      headers: { Authorization: `Bearer ${token.value}` },
      body: {
        provider: apiProvider.value,
        apiKey: apiKey.value,
        text: currentPageContent, 
        image: '' 
      }
    })
    
    // Substitui o texto pelo gerado
    report.value.pages[selectedPageIndex.value].content = res.publishText
    
    // Atualiza o título do relatório e a descrição caso a IA tenha retornado algo útil
    if (res.title && report.value.title === 'Boletim Sem Título') {
       report.value.title = res.title
    }
    
  } catch (err) {
    alert("Erro na IA: " + err.message)
  } finally {
    loadingIA.value = false
  }
}
</script>

<style>
.pdf-compiled-container {
  background: #ffffff !important;
}
.pdf-page-div {
  background: #ffffff !important;
}
.pdf-compiled-container h1,
.pdf-compiled-container h2,
.pdf-compiled-container h3,
.pdf-compiled-container p,
.pdf-compiled-container span,
.pdf-compiled-container div,
.pdf-compiled-container li,
.pdf-compiled-container strong,
.pdf-compiled-container em {
  color: #000000 !important;
  background-color: transparent !important;
}

.pdf-compiled-container img,
.pdf-page-div img {
  max-width: 100% !important;
  max-height: 250mm !important;
  object-fit: contain !important;
}
</style>
