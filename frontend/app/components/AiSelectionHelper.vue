<template>
  <div>
    <!-- Floating Button -->
    <button
      v-if="showButton"
      class="fixed z-50 bg-[#003366] text-white rounded-full p-2 shadow-lg hover:bg-blue-800 transition-transform transform hover:scale-110"
      :style="{ top: buttonPosition.y + 'px', left: buttonPosition.x + 'px' }"
      @click="openModal"
      :title="$t('aiHelper.button')"
    >
      <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z"></path></svg>
    </button>

    <!-- Modal -->
    <div v-if="isModalOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-black bg-opacity-50">
      <div class="bg-white rounded-lg shadow-xl w-full max-w-lg mx-4 flex flex-col max-h-[90vh]">
        <div class="flex justify-between items-center p-4 border-b">
          <div class="flex items-center gap-2">
            <h3 class="text-lg font-bold text-[#003366]">{{ $t('aiHelper.title') }}</h3>
            <span v-if="currentProvider" class="bg-gray-100 text-gray-600 text-xs px-2 py-0.5 rounded border border-gray-200 uppercase font-bold tracking-wider">{{ currentProvider }}</span>
          </div>
          <button @click="closeModal" class="text-gray-500 hover:text-gray-700" :aria-label="$t('common.close')">
            <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path></svg>
          </button>
        </div>
        
        <div class="p-4 flex-1 overflow-y-auto">
          <!-- Skills Selection (se houver skills no modelo/boletim) -->
          <div v-if="skills && skills.length > 0" class="mb-4 bg-violet-50 border border-violet-200 rounded p-3">
            <div class="flex justify-between items-center mb-2">
              <label class="text-xs font-bold text-violet-900 uppercase tracking-wider flex items-center gap-1">
                <svg class="w-4 h-4 text-violet-700" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9.663 17h4.673M12 3v1m6.364 1.636l-.707.707M21 12h-1M4 12H3m3.343-5.657l-.707-.707m2.828 9.9a5 5 0 117.072 0l-.548.547A3.374 3.374 0 0014 18.469V19a2 2 0 11-4 0v-.531c0-.895-.356-1.754-.988-2.386l-.548-.547z"></path></svg>
                {{ $t('aiHelper.skills') }}
              </label>
              <div class="flex gap-2 text-[11px] font-bold">
                <button type="button" @click="selectAllSkills" class="text-violet-700 hover:underline">{{ $t('aiHelper.all') }}</button>
                <span class="text-violet-300">|</span>
                <button type="button" @click="clearSkills" class="text-gray-500 hover:underline">{{ $t('aiHelper.none') }}</button>
              </div>
            </div>
            
            <div class="flex flex-wrap gap-1.5">
              <button
                v-for="(s, idx) in skills"
                :key="idx"
                type="button"
                @click="toggleSkill(idx)"
                :class="[
                  'px-2.5 py-1 rounded text-xs font-bold border transition-colors flex items-center gap-1.5 cursor-pointer',
                  selectedSkillIds.includes(idx) 
                    ? 'bg-violet-600 text-white border-violet-700 shadow-sm' 
                    : 'bg-white text-gray-700 border-gray-300 hover:bg-gray-50'
                ]"
                :title="s.promptText"
              >
                <span>{{ s.name || `Skill #${idx + 1}` }}</span>
                <span v-if="selectedSkillIds.includes(idx)" class="text-violet-200 text-[10px]">✓</span>
              </button>
            </div>
            <p v-if="selectedSkillIds.length > 0" class="text-[11px] text-violet-700 mt-2 font-medium">
              {{ $t('aiHelper.activeSkills', selectedSkillIds.length) }}
            </p>
          </div>

          <div class="mb-4">
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('aiHelper.selected') }}</label>
            <div class="p-3 bg-gray-50 border rounded text-sm text-gray-600 max-h-32 overflow-y-auto">
              {{ selectedText }}
            </div>
          </div>
          
          <div class="mb-4">
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('aiHelper.whatToDo') }}</label>
            <input v-model="prompt" type="text" class="w-full border rounded p-2 text-sm text-gray-900 bg-white" :placeholder="$t('aiHelper.promptPlaceholder')" @keyup.enter="improveContent" />
          </div>
          
          <div v-if="improvedText" class="mt-4 flex flex-col">
            <div class="flex justify-between items-end mb-1">
              <label class="block text-sm font-medium text-gray-700">{{ $t('aiHelper.result') }}</label>
              <div class="flex gap-2">
                <button @click="improveContent" :disabled="isGenerating" class="text-indigo-600 hover:text-indigo-800 text-xs font-bold px-2 py-1 bg-gray-100 rounded border border-gray-200 shadow-sm disabled:opacity-50" :title="$t('aiHelper.regenerateTitle')">
                  ↻ {{ $t('aiHelper.regenerate') }}
                </button>
                <button @click="replaceText" class="text-green-700 hover:text-green-900 text-xs font-bold px-2 py-1 bg-gray-100 rounded border border-gray-200 shadow-sm">
                  {{ $t('aiHelper.replace') }}
                </button>
                <button @click="copyToClipboard" class="text-blue-700 hover:text-blue-900 text-xs font-bold px-2 py-1 bg-gray-100 rounded border border-gray-200 shadow-sm">
                  {{ $t('common.copy') }}
                </button>
              </div>
            </div>
            <div class="p-3 bg-blue-50 border border-blue-200 rounded text-sm text-gray-800 whitespace-pre-wrap max-h-48 overflow-y-auto">
               {{ improvedText }}
            </div>
          </div>
        </div>
        
        <div class="p-4 border-t bg-gray-50 flex justify-end gap-2 rounded-b-lg">
          <button @click="closeModal" class="px-4 py-2 text-gray-600 hover:text-gray-800 font-medium text-sm">{{ $t('common.cancel') }}</button>
          <button @click="improveContent" :disabled="isGenerating || !prompt" class="px-4 py-2 bg-[#003366] text-white rounded font-bold text-sm hover:bg-blue-800 disabled:opacity-50 flex items-center gap-2">
            <span v-if="isGenerating" class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
            {{ $t('aiHelper.process') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

const { token } = useAuth()

const props = defineProps({
  skills: {
    type: Array,
    default: () => []
  },
  // Idioma do documento (pt-BR, en, es): a IA responde nele.
  language: {
    type: String,
    default: ''
  }
})

const { t } = useI18n()
const showButton = ref(false)
const buttonPosition = ref({ x: 0, y: 0 })
const isModalOpen = ref(false)
const selectedText = ref('')
const improvedText = ref('')
const prompt = ref('')
const isGenerating = ref(false)
const savedRange = ref(null)
const currentProvider = ref('')
const { apiKey: aiApiKey, model: aiModel, providerLabel: aiProviderLabel, requestAuth: aiRequestAuth } = useAiSettings()
const selectedSkillIds = ref([])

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
        savedRange.value = range.cloneRange()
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

const toggleSkill = (index) => {
  const pos = selectedSkillIds.value.indexOf(index)
  if (pos > -1) {
    selectedSkillIds.value.splice(pos, 1)
  } else {
    selectedSkillIds.value.push(index)
  }
}

const selectAllSkills = () => {
  if (props.skills) {
    selectedSkillIds.value = props.skills.map((_, idx) => idx)
  }
}

const clearSkills = () => {
  selectedSkillIds.value = []
}

const openModal = () => {
  isModalOpen.value = true
  showButton.value = false
  improvedText.value = ''
  prompt.value = ''
  
  // Por padrão, selecionar todas as skills do modelo
  if (props.skills && props.skills.length > 0) {
    selectedSkillIds.value = props.skills.map((_, idx) => idx)
  } else {
    selectedSkillIds.value = []
  }
  
  currentProvider.value = aiModel.value ? `${aiProviderLabel.value} · ${aiModel.value}` : aiProviderLabel.value
}

const closeModal = () => {
  isModalOpen.value = false
  improvedText.value = ''
  savedRange.value = null
  window.getSelection()?.removeAllRanges()
}

const improveContent = async () => {
  if (!prompt.value || !selectedText.value) return;
  
  isGenerating.value = true
  improvedText.value = ''
  
  try {
    if (!aiApiKey.value) {
      improvedText.value = t('ai.noKey')
      isGenerating.value = false
      return
    }

    // Combina os prompts das skills ativas
    let activeSkillsPrompt = ''
    if (props.skills && selectedSkillIds.value.length > 0) {
      const activeSkills = props.skills.filter((_, idx) => selectedSkillIds.value.includes(idx))
      activeSkillsPrompt = activeSkills
        .map(s => `[Skill: ${s.name || 'Personalizada'}]\n${s.promptText || ''}`)
        .join('\n\n')
    }

    const response = await $fetch('/improve', {
      baseURL: baseURL,
      method: 'POST',
      headers: { Authorization: `Bearer ${token.value}` },
      body: {
        text: selectedText.value,
        prompt: prompt.value,
        systemPrompt: activeSkillsPrompt,
        language: props.language || undefined,
        ...aiRequestAuth()
      }
    })
    
    improvedText.value = response.result || response.improvedText
  } catch (error) {
    console.error('Error improving text:', error)
    improvedText.value = t('aiHelper.error')
  } finally {
    isGenerating.value = false
  }
}

const copyToClipboard = () => {
  navigator.clipboard.writeText(improvedText.value)
}

const replaceText = () => {
  if (savedRange.value && improvedText.value) {
    const sel = window.getSelection()
    sel.removeAllRanges()
    sel.addRange(savedRange.value)
    document.execCommand('insertText', false, improvedText.value)
    closeModal()
  }
}
</script>

