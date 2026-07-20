<template>
  <div>
    <!-- Floating Button -->
    <button
      v-if="showButton"
      class="fixed z-50 bg-[#003366] text-white rounded-full p-2 shadow-lg hover:bg-blue-800 transition-transform transform hover:scale-110"
      :style="{ top: buttonPosition.y + 'px', left: buttonPosition.x + 'px' }"
      @click="openModal"
      title="Melhorar com IA"
    >
      <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z"></path></svg>
    </button>

    <!-- Modal -->
    <div v-if="isModalOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-black bg-opacity-50">
      <div class="bg-white rounded-lg shadow-xl w-full max-w-lg mx-4 flex flex-col max-h-[90vh]">
        <div class="flex justify-between items-center p-4 border-b">
          <h3 class="text-lg font-bold text-[#003366]">Melhorar Seleção com IA</h3>
          <button @click="closeModal" class="text-gray-500 hover:text-gray-700">
            <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path></svg>
          </button>
        </div>
        
        <div class="p-4 flex-1 overflow-y-auto">
          <div class="mb-4">
            <label class="block text-sm font-medium text-gray-700 mb-1">Conteúdo Selecionado</label>
            <div class="p-3 bg-gray-50 border rounded text-sm text-gray-600 max-h-32 overflow-y-auto">
              {{ selectedText }}
            </div>
          </div>
          
          <div class="mb-4">
            <label class="block text-sm font-medium text-gray-700 mb-1">O que deseja fazer?</label>
            <input v-model="prompt" type="text" class="w-full border rounded p-2 text-sm" placeholder="Ex: Corrigir gramática, resumir, traduzir..." @keyup.enter="improveContent" />
          </div>
          
          <div v-if="improvedText" class="mt-4">
            <label class="block text-sm font-medium text-gray-700 mb-1">Resultado</label>
            <div class="p-3 bg-blue-50 border border-blue-200 rounded text-sm text-gray-800 relative whitespace-pre-wrap">
               {{ improvedText }}
               <button @click="copyToClipboard" class="absolute top-2 right-2 text-blue-600 hover:text-blue-800 text-xs font-bold bg-white px-2 py-1 rounded shadow-sm">
                 Copiar
               </button>
            </div>
          </div>
        </div>
        
        <div class="p-4 border-t bg-gray-50 flex justify-end gap-2 rounded-b-lg">
          <button @click="closeModal" class="px-4 py-2 text-gray-600 hover:text-gray-800 font-medium text-sm">Cancelar</button>
          <button @click="improveContent" :disabled="isGenerating || !prompt" class="px-4 py-2 bg-[#003366] text-white rounded font-bold text-sm hover:bg-blue-800 disabled:opacity-50 flex items-center gap-2">
            <span v-if="isGenerating" class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
            Processar
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

const showButton = ref(false)
const buttonPosition = ref({ x: 0, y: 0 })
const isModalOpen = ref(false)
const selectedText = ref('')
const improvedText = ref('')
const prompt = ref('')
const isGenerating = ref(false)

const config = useRuntimeConfig()
const baseURL = import.meta.server ? (config.apiBaseUrl || config.public.apiBaseUrl) : config.public.apiBaseUrl

let debounceTimer = null

const handleSelection = () => {
  if (isModalOpen.value) return;

  clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    const selection = window.getSelection()
    if (!selection) return;
    
    const text = selection.toString().trim()
    
    if (text.length > 0) {
      try {
        const range = selection.getRangeAt(0)
        const rect = range.getBoundingClientRect()
        
        // Ignore if rectangle has no size
        if (rect.width === 0 && rect.height === 0) return;
        
        // Position button above the selection
        let newY = rect.top - 45;
        let newX = rect.left + (rect.width / 2) - 20;

        // Ensure button is within viewport
        if (newY < 0) {
          newY = rect.bottom + 10;
        }

        buttonPosition.value = {
          x: newX,
          y: newY
        }
        
        selectedText.value = text
        showButton.value = true
      } catch (e) {
        showButton.value = false
      }
    } else {
      showButton.value = false
    }
  }, 150)
}

onMounted(() => {
  document.addEventListener('selectionchange', handleSelection)
  document.addEventListener('mouseup', handleSelection)
  document.addEventListener('keyup', handleSelection)
})

onUnmounted(() => {
  document.removeEventListener('selectionchange', handleSelection)
  document.removeEventListener('mouseup', handleSelection)
  document.removeEventListener('keyup', handleSelection)
  clearTimeout(debounceTimer)
})

const openModal = () => {
  isModalOpen.value = true
  showButton.value = false
  improvedText.value = ''
  prompt.value = ''
}

const closeModal = () => {
  isModalOpen.value = false
  improvedText.value = ''
  window.getSelection()?.removeAllRanges()
}

const improveContent = async () => {
  if (!prompt.value || !selectedText.value) return;
  
  isGenerating.value = true
  improvedText.value = ''
  
  try {
    const provider = localStorage.getItem('ai_provider') || 'gemini'
    const apiKey = localStorage.getItem('ai_api_key') || ''
    
    if (!apiKey) {
      improvedText.value = 'Chave de API (API Key) não configurada. Verifique as configurações.'
      isGenerating.value = false
      return
    }

    const response = await $fetch('/improve', {
      baseURL: baseURL,
      method: 'POST',
      body: {
        text: selectedText.value,
        prompt: prompt.value,
        provider: provider,
        apiKey: apiKey
      }
    })
    
    improvedText.value = response.result || response.improvedText
  } catch (error) {
    console.error('Error improving text:', error)
    improvedText.value = 'Ocorreu um erro ao melhorar o texto.'
  } finally {
    isGenerating.value = false
  }
}

const copyToClipboard = () => {
  navigator.clipboard.writeText(improvedText.value)
}
</script>
