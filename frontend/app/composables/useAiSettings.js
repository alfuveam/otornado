import { computed } from 'vue'
import { useLocalStorage } from '@vueuse/core'

// Provedores suportados pelo backend (/improve e /generate).
// `defaultModel` só é exibido como sugestão: com o campo vazio o backend usa o padrão dele.
export const AI_PROVIDERS = [
  { id: 'gemini', label: 'Google Gemini', short: 'Gemini', defaultModel: 'gemini-3.5-flash' },
  { id: 'openai', label: 'OpenAI (ChatGPT)', short: 'OpenAI', defaultModel: 'gpt-4o' },
  { id: 'anthropic', label: 'Anthropic (Claude)', short: 'Claude', defaultModel: 'claude-sonnet-5-5' }
]

const emptyConfigs = () => Object.fromEntries(AI_PROVIDERS.map(p => [p.id, { apiKey: '', model: '' }]))

// Chave antiga: uma única API key, sem saber de qual provedor era.
const LEGACY_KEY = 'tornado-apikey'

const readLegacyConfigs = () => {
  const configs = emptyConfigs()
  if (typeof window === 'undefined') return configs
  try {
    const legacyKey = localStorage.getItem(LEGACY_KEY)
    const legacyProvider = localStorage.getItem('tornado-provider') || 'gemini'
    if (legacyKey && configs[legacyProvider]) configs[legacyProvider].apiKey = legacyKey
  } catch {}
  return configs
}

/**
 * Configuração de IA guardada só no navegador: cada provedor tem a sua
 * chave e o seu modelo, e trocar o provedor ativo não apaga os outros.
 */
export function useAiSettings () {
  const provider = useLocalStorage('tornado-provider', 'gemini')
  // Na primeira vez, reaproveita a chave antiga no provedor que estava ativo.
  const configs = useLocalStorage('tornado-ai-configs', readLegacyConfigs, { mergeDefaults: true })

  const active = computed(() => configs.value[provider.value] || { apiKey: '', model: '' })
  const apiKey = computed(() => active.value.apiKey || '')
  const model = computed(() => (active.value.model || '').trim())
  const providerLabel = computed(() => AI_PROVIDERS.find(p => p.id === provider.value)?.short || provider.value)

  // Corpo comum das requisições de IA.
  const requestAuth = () => ({ provider: provider.value, apiKey: apiKey.value, model: model.value })

  const save = ({ provider: newProvider, configs: newConfigs }) => {
    configs.value = { ...emptyConfigs(), ...newConfigs }
    provider.value = newProvider
  }

  return { provider, configs, apiKey, model, providerLabel, requestAuth, save }
}
