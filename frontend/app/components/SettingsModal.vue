<template>
  <div v-if="isOpen" class="fixed inset-0 bg-gray-900 bg-opacity-75 flex items-center justify-center z-50 p-4">
    <div class="bg-white p-6 rounded shadow-2xl border-t-4 border-[#003366] w-full max-w-md">
      <h2 class="text-xl font-bold text-[#003366] mb-5 flex items-center gap-2 uppercase tracking-wide text-sm">
        <svg class="w-5 h-5 text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"></path><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"></path></svg>
        Configurações do Sistema
      </h2>
      
      <div class="mb-4">
        <label class="block text-xs font-bold text-gray-700 mb-1 uppercase">Provedor de Inteligência</label>
        <select v-model="localProvider" class="w-full bg-gray-50 p-2.5 rounded-sm border border-gray-300 text-gray-800 outline-none focus:border-[#003366] focus:ring-1 focus:ring-[#003366]">
          <option value="gemini">Google Gemini</option>
          <option value="openai">OpenAI (ChatGPT)</option>
          <option value="anthropic">Anthropic (Claude)</option>
        </select>
      </div>

      <div class="mb-6">
        <label class="block text-xs font-bold text-gray-700 mb-1 uppercase">Chave de Acesso (API Key)</label>
        <input 
          v-model="localApiKey" 
          type="password" 
          placeholder="Insira sua chave criptografada..."
          class="w-full bg-gray-50 p-2.5 rounded-sm border border-gray-300 text-gray-800 outline-none focus:border-[#003366] focus:ring-1 focus:ring-[#003366]"
        />
        <p class="text-xs text-gray-500 mt-2 flex items-start gap-1">
          <svg class="w-4 h-4 flex-shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"></path></svg>
          Segurança: A chave é armazenada unicamente no cache local do seu navegador.
        </p>
      </div>

      <div class="flex justify-end gap-3 pt-4 border-t border-gray-200">
        <button @click="$emit('close')" class="px-4 py-2 text-gray-600 hover:text-gray-900 font-semibold text-sm">Cancelar</button>
        <button @click="save" class="bg-[#003366] hover:bg-[#002244] text-white px-5 py-2 rounded-sm font-semibold text-sm shadow-sm transition-colors">Salvar Configuração</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  isOpen: Boolean,
  provider: String,
  apiKey: String
})

const emit = defineEmits(['close', 'save'])

const localProvider = ref(props.provider)
const localApiKey = ref(props.apiKey)

watch(() => props.isOpen, (newVal) => {
  if (newVal) {
    localProvider.value = props.provider
    localApiKey.value = props.apiKey
  }
})

const save = () => {
  emit('save', { provider: localProvider.value, apiKey: localApiKey.value })
  emit('close')
}
</script>
