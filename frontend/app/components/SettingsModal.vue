<template>
  <div v-if="isOpen" class="fixed inset-0 bg-gray-900 bg-opacity-75 flex items-center justify-center z-50 p-4">
    <div class="bg-white p-6 rounded shadow-2xl border-t-4 border-[#003366] w-full max-w-md">
      <h2 class="text-xl font-bold text-[#003366] mb-5 flex items-center gap-2 uppercase tracking-wide text-sm">
        <svg class="w-5 h-5 text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"></path><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"></path></svg>
        {{ $t('settings.title') }}
      </h2>
      
      <div class="mb-4">
        <label class="block text-xs font-bold text-gray-700 mb-1 uppercase">{{ $t('settings.provider') }}</label>
        <select v-model="localProvider" class="w-full bg-gray-50 p-2.5 rounded-sm border border-gray-300 text-gray-800 outline-none focus:border-[#003366] focus:ring-1 focus:ring-[#003366]">
          <option v-for="p in AI_PROVIDERS" :key="p.id" :value="p.id">{{ p.label }}</option>
        </select>
        <p class="text-xs text-gray-500 mt-1">{{ $t('settings.providerHint') }}</p>
      </div>

      <div class="mb-6 space-y-3">
        <fieldset v-if="selected" :key="selected.id" class="border border-[#003366] bg-blue-50/40 rounded-sm p-3">
          <legend class="px-1 text-xs font-bold uppercase text-[#003366]">{{ selected.label }}</legend>

          <label :for="`ai-key-${selected.id}`" class="block text-xs font-bold text-gray-700 mb-1 uppercase">{{ $t('settings.apiKey') }}</label>
          <div class="relative">
            <input
              :id="`ai-key-${selected.id}`"
              v-model="localConfigs[selected.id].apiKey"
              :type="showKey ? 'text' : 'password'"
              autocomplete="off"
              spellcheck="false"
              :placeholder="$t('settings.apiKeyPlaceholder')"
              class="w-full bg-gray-50 p-2.5 pr-10 rounded-sm border border-gray-300 text-gray-800 outline-none focus:border-[#003366] focus:ring-1 focus:ring-[#003366]"
            />
            <button
              type="button"
              @click="showKey = !showKey"
              :aria-label="showKey ? $t('settings.hideKey') : $t('settings.showKey')"
              :title="showKey ? $t('settings.hideKey') : $t('settings.showKey')"
              :aria-pressed="showKey"
              class="absolute inset-y-0 right-0 px-3 flex items-center text-gray-500 hover:text-[#003366] focus:outline-none focus-visible:text-[#003366]"
            >
              <svg v-if="showKey" class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.543 7a10.025 10.025 0 01-4.132 5.411m0 0L21 21"></path></svg>
              <svg v-else class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"></path><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z"></path></svg>
            </button>
          </div>

          <label :for="`ai-model-${selected.id}`" class="block text-xs font-bold text-gray-700 mb-1 mt-3 uppercase">{{ $t('settings.model') }}</label>
          <input
            :id="`ai-model-${selected.id}`"
            v-model="localConfigs[selected.id].model"
            type="text"
            autocomplete="off"
            spellcheck="false"
            :placeholder="selected.defaultModel"
            class="w-full bg-gray-50 p-2.5 rounded-sm border border-gray-300 text-gray-800 font-mono text-sm outline-none focus:border-[#003366] focus:ring-1 focus:ring-[#003366]"
          />
          <i18n-t keypath="settings.modelHint" tag="p" class="text-xs text-gray-500 mt-1" scope="global"><template #model><code>{{ selected.defaultModel }}</code></template></i18n-t>
        </fieldset>

        <p class="text-xs text-gray-500 flex items-start gap-1">
          <svg class="w-4 h-4 flex-shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"></path></svg>
          {{ $t('settings.security') }}
        </p>
        <NuxtLink to="/ajuda#chave-ia" class="inline-block text-xs font-bold text-[#003366] hover:underline" @click="$emit('close')">
          {{ $t('settings.howToGetKey') }} &rarr;
        </NuxtLink>
      </div>

      <div class="flex justify-end gap-3 pt-4 border-t border-gray-200">
        <button @click="$emit('close')" class="px-4 py-2 text-gray-600 hover:text-gray-900 font-semibold text-sm">{{ $t('common.cancel') }}</button>
        <button @click="save" class="bg-[#003366] hover:bg-[#002244] text-white px-5 py-2 rounded-sm font-semibold text-sm shadow-sm transition-colors">{{ $t('settings.save') }}</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, computed } from 'vue'
import { AI_PROVIDERS } from '~/composables/useAiSettings'

const props = defineProps({
  isOpen: Boolean,
  provider: String,
  configs: Object
})

const emit = defineEmits(['close', 'save'])

// Cópia editável: nada é gravado até clicar em Salvar.
const copyConfigs = () => Object.fromEntries(AI_PROVIDERS.map(p => [p.id, {
  apiKey: props.configs?.[p.id]?.apiKey || '',
  model: props.configs?.[p.id]?.model || ''
}]))

const localProvider = ref(props.provider)
const localConfigs = ref(copyConfigs())
// A chave volta a ficar oculta ao reabrir o modal ou trocar de provedor.
const showKey = ref(false)
watch(localProvider, () => { showKey.value = false })

const selected = computed(() => AI_PROVIDERS.find(p => p.id === localProvider.value))

watch(() => props.isOpen, (newVal) => {
  if (newVal) {
    localProvider.value = props.provider
    localConfigs.value = copyConfigs()
    showKey.value = false
  }
})

const save = () => {
  const configs = Object.fromEntries(Object.entries(localConfigs.value).map(([id, c]) => [id, {
    apiKey: c.apiKey.trim(),
    model: c.model.trim()
  }]))
  emit('save', { provider: localProvider.value, configs })
  emit('close')
}
</script>
