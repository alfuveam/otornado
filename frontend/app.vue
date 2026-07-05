<template>
  <div class="min-h-screen p-8 flex flex-col">
    <!-- Header with IFSC logo text (mockup style) and API Key -->
    <header class="flex justify-between items-center mb-8 pb-4 border-b border-surface-dark">
      <div>
        <h1 class="text-3xl font-bold text-green-600">METODOLOGIA</h1>
      </div>
      <div class="flex items-center gap-4">
        <select v-model="provider" class="bg-surface-dark p-2 rounded border border-gray-700 outline-none focus:border-primary-blue text-sm">
          <option value="gemini">Google Gemini</option>
          <option value="openai">OpenAI (ChatGPT)</option>
          <option value="anthropic">Anthropic (Claude)</option>
        </select>
        <input 
          v-model="apiKey"
          type="password"
          placeholder="Insira sua API Key"
          class="bg-surface-dark p-2 rounded border border-gray-700 outline-none focus:border-primary-blue text-sm w-64"
        />
        <button @click="generateReport" :disabled="loading" class="bg-primary-blue hover:bg-blue-600 text-white px-4 py-2 rounded font-medium disabled:opacity-50">
          {{ loading ? 'Gerando...' : 'Gerar Relatório' }}
        </button>
      </div>
    </header>

    <div class="grid grid-cols-1 md:grid-cols-2 gap-8 flex-1">
      <!-- Coluna Esquerda: Editor -->
      <div class="bg-surface-dark rounded-xl p-6 shadow-lg border border-gray-800 flex flex-col">
        <h2 class="text-xl font-semibold mb-4 text-gray-200">Editor</h2>
        
        <!-- Mock do Toolbar WYSIWYG -->
        <div class="flex items-center gap-4 bg-[#1e2128] p-2 rounded-t-lg border-b border-gray-700 text-gray-400">
          <span class="font-bold text-white cursor-pointer px-2">B</span>
          <span class="italic cursor-pointer px-2">I</span>
          <span class="underline cursor-pointer px-2">U</span>
          <span class="line-through cursor-pointer px-2">S</span>
          <div class="h-4 w-px bg-gray-600"></div>
          <span class="cursor-pointer">Imagem</span>
        </div>
        
        <!-- Área de texto do editor simulada -->
        <textarea 
          v-model="editorText"
          class="flex-1 bg-[#1e2128] p-4 w-full outline-none text-gray-300 resize-none h-64 border-l border-r border-gray-700"
          placeholder="Escreva seu relatório aqui..."
        ></textarea>

        <!-- Simulação de imagem inserida no editor -->
        <div class="bg-[#1e2128] border-l border-r border-b border-gray-700 rounded-b-lg p-4">
           <div class="w-full h-48 bg-gray-600 rounded flex items-center justify-center text-gray-400">
             (Área para carregar Imagem)
           </div>
        </div>
      </div>

      <!-- Coluna Direita: Resultado -->
      <div class="bg-surface-dark rounded-xl p-6 shadow-lg border border-gray-800">
         <h2 class="text-xl font-semibold mb-4 text-gray-200">Resultado</h2>

         <div class="space-y-6 mt-4">
           <!-- Título -->
           <div class="flex gap-2">
             <input readonly v-model="resultTitle" placeholder="Título gerado pela IA" class="flex-1 bg-[#1e2128] p-3 rounded-lg border border-gray-700 text-gray-300 outline-none" />
             <button @click="copyText(resultTitle)" class="bg-primary-blue hover:bg-blue-600 text-white px-4 rounded-lg font-medium transition-colors">Copiar</button>
           </div>
           
           <!-- Descrição -->
           <div class="flex gap-2">
             <textarea readonly v-model="resultDescription" placeholder="Descrição meteorológica" class="flex-1 bg-[#1e2128] p-3 rounded-lg border border-gray-700 text-gray-300 outline-none resize-none h-24"></textarea>
             <button @click="copyText(resultDescription)" class="bg-primary-blue hover:bg-blue-600 text-white px-4 rounded-lg font-medium transition-colors">Copiar</button>
           </div>

           <!-- Publicação -->
           <div class="flex gap-2">
             <textarea readonly v-model="resultPublish" placeholder="Texto pronto para publicação" class="flex-1 bg-[#1e2128] p-3 rounded-lg border border-gray-700 text-gray-300 outline-none resize-none h-48"></textarea>
             <button @click="copyText(resultPublish)" class="bg-primary-blue hover:bg-blue-600 text-white px-4 rounded-lg font-medium transition-colors">Copiar</button>
           </div>
         </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const provider = ref('gemini')
const apiKey = ref('')
const editorText = ref('Pagina 4:\nO tornado pode...')
const loading = ref(false)

const resultTitle = ref('')
const resultDescription = ref('')
const resultPublish = ref('')

const generateReport = async () => {
  if (!apiKey.value) {
    alert("Por favor, insira a API Key do provedor selecionado.")
    return
  }
  
  loading.value = true
  try {
    const res = await fetch('http://localhost:8100/api/generate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        provider: provider.value,
        apiKey: apiKey.value,
        text: editorText.value,
        image: '' // Aqui iria a imagem em base64 extraída do editor real
      })
    })
    
    if (res.ok) {
      const data = await res.json()
      resultTitle.value = data.title
      resultDescription.value = data.description
      resultPublish.value = data.publishText
    } else {
      alert("Erro ao gerar relatório.")
    }
  } catch (err) {
    alert("Erro de conexão com o backend: " + err.message)
  } finally {
    loading.value = false
  }
}

const copyText = (text) => {
  if (!text) return
  navigator.clipboard.writeText(text)
  alert('Texto copiado para a área de transferência!')
}
</script>
