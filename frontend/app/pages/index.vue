<template>
  <div>
    <div class="mb-8 border-b border-gray-200 pb-4">
      <h2 class="text-2xl font-bold text-[#003366] uppercase tracking-wide">Boletins Públicos Recentes - O tornado</h2>
      <p class="text-gray-600 mt-1">Acompanhe as últimas análises e alertas meteorológicos oficiais do O tornado.</p>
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
        <div class="relative w-full bg-gray-200 cursor-pointer overflow-hidden group border-b border-gray-300 flex justify-center items-start" style="height: 420px;" @click="openFullPdfTab(report)" title="Clique para abrir o PDF completo">
          <template v-if="report.pages && report.pages[0]">
            <svg viewBox="0 0 794 1123" class="w-[96%] h-auto pointer-events-none origin-top transition-transform duration-500 group-hover:scale-105 shadow-2xl mt-4">
              <foreignObject width="794" height="1123">
                <div class="pdf-page-div" style="width: 210mm; height: 297mm; background: white; padding: 20mm; overflow: hidden;">
                   <div v-html="report.pages[0].content" style="font-family: serif; color: #000;"></div>
                </div>
              </foreignObject>
            </svg>
            <!-- Gradient overlay for a smooth fade at the bottom -->
            <div class="absolute bottom-0 left-0 w-full h-24 bg-gradient-to-t from-gray-200 to-transparent pointer-events-none"></div>
          </template>
          <div v-else class="flex items-center justify-center h-full text-gray-400 text-sm">Sem preview</div>
        </div>
        <div class="bg-gray-50 px-4 py-3 border-t border-gray-200 flex justify-between items-center text-xs text-gray-500">
          <span>Autor: {{ report.createdBy?.name || 'Desconhecido' }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'

const config = useRuntimeConfig()
const baseURL = import.meta.server ? (config.apiBaseUrl || config.public.apiBaseUrl) : config.public.apiBaseUrl

const { data: reports, pending, error } = await useFetch('/reports/public', { baseURL })

const generatingPDF = ref(false)

onMounted(() => {
  if (typeof window !== 'undefined' && !window.html2pdf) {
    const script = document.createElement('script')
    script.src = 'https://cdnjs.cloudflare.com/ajax/libs/html2pdf.js/0.10.1/html2pdf.bundle.min.js'
    document.head.appendChild(script)
  }
})

const openFullPdfTab = async (report) => {
  if (!window.html2pdf) {
    alert("A biblioteca de PDF ainda não carregou. Tente novamente em alguns segundos.")
    return
  }
  
  if (!report.pages || report.pages.length === 0) {
    alert("Este boletim não possui páginas estruturadas para gerar PDF.")
    return
  }

  const newTab = window.open('', '_blank')
  if (!newTab) {
    alert("Por favor, permita pop-ups para abrir o PDF.")
    return
  }
  
  newTab.document.write(`
    <html>
      <body style="display:flex; justify-content:center; align-items:center; height:100vh; font-family:sans-serif; background:#f3f4f6; margin:0;">
        <h2 style="color:#003366;">Gerando PDF... Aguarde.</h2>
      </body>
    </html>
  `)

  generatingPDF.value = true
  try {
    const container = document.createElement('div')
    container.className = 'pdf-compiled-container'
    container.style.width = '210mm'
    container.style.fontFamily = 'serif'

    for (let i = 0; i < report.pages.length; i++) {
      const page = report.pages[i]
      const pageDiv = document.createElement('div')
      pageDiv.className = 'pdf-page-div'
      pageDiv.style.padding = '20mm'
      if (i < report.pages.length - 1) {
        pageDiv.style.pageBreakAfter = 'always'
      }
      const content = document.createElement('div')
      content.innerHTML = page.content || ''
      pageDiv.appendChild(content)
      container.appendChild(pageDiv)
    }

    // Anexar temporariamente o container fora da tela para carregar as imagens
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
      margin: 0,
      filename: `${report.title || 'boletim'}.pdf`,
      image: { type: 'jpeg', quality: 0.98 },
      html2canvas: { scale: 2, useCORS: true },
      pagebreak: { mode: 'css' },
      jsPDF: { unit: 'mm', format: 'a4', orientation: 'portrait' }
    }

    const pdfBlob = await window.html2pdf().set(opt).from(container).output('blob')
    
    const blobUrl = URL.createObjectURL(pdfBlob)
    
    newTab.location.href = blobUrl
  } catch (err) {
    console.error('[PDF] Error:', err)
    newTab.document.body.innerHTML = '<h2 style="color:red; text-align:center;">Erro ao gerar PDF.</h2>'
  } finally {
    generatingPDF.value = false
  }
}

const formatDate = (dateString) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return new Intl.DateTimeFormat('pt-BR', {
    timeZone: 'America/Sao_Paulo',
    day: '2-digit', month: '2-digit', year: 'numeric',
    hour: '2-digit', minute: '2-digit'
  }).format(date)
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
