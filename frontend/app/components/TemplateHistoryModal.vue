<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4" @click.self="$emit('close')">
    <div class="bg-white rounded-lg shadow-xl w-full max-w-4xl flex flex-col max-h-[90vh]">
      <div class="flex justify-between items-center p-4 border-b gap-3">
        <div class="min-w-0">
          <h3 class="text-lg font-bold text-[#003366]">{{ $t('history.title') }}</h3>
          <p class="text-xs text-gray-500 truncate">{{ templateTitle }}</p>
        </div>
        <button @click="$emit('close')" class="text-gray-500 hover:text-gray-700 shrink-0" :aria-label="$t('common.close')">
          <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path></svg>
        </button>
      </div>

      <div class="flex-1 min-h-0 flex flex-col md:flex-row">
        <!-- Lista de versões -->
        <div class="md:w-72 shrink-0 border-b md:border-b-0 md:border-r overflow-y-auto max-h-60 md:max-h-none">
          <div v-if="loading" class="flex justify-center py-8"><div class="animate-spin h-6 w-6 border-4 border-[#003366] border-t-transparent rounded-full"></div></div>
          <div v-else-if="error" class="p-4 text-sm text-red-700">{{ error }}</div>
          <button
            v-for="v in versions" :key="v.id" type="button" @click="selectVersion(v)"
            :class="['w-full text-left px-4 py-3 border-b text-sm hover:bg-blue-50', selected?.version === v.version ? 'bg-blue-50 border-l-4 border-l-[#003366]' : '']"
          >
            <div class="flex items-center gap-2">
              <span class="font-bold text-[#003366]">v{{ v.version }}</span>
              <span v-if="v.isCurrent" class="px-1.5 py-0.5 bg-green-100 text-green-800 rounded text-[10px] font-bold">{{ $t('history.current') }}</span>
            </div>
            <div class="text-xs text-gray-500">{{ formatDate(v.createdAt) }}<span v-if="v.createdBy"> · {{ v.createdBy }}</span></div>
            <div v-if="v.note" class="text-xs text-gray-700 mt-1 line-clamp-2">{{ v.note }}</div>
            <div class="text-[11px] text-gray-400 mt-0.5">{{ $t('common.pages', v.pageCount) }} · {{ $t('common.skills', v.skillCount) }}</div>
          </button>
        </div>

        <!-- Pré-visualização -->
        <div class="flex-1 min-w-0 overflow-y-auto p-4 bg-gray-50">
          <p v-if="!selected" class="text-sm text-gray-500 text-center py-12">{{ $t('history.selectVersion') }}</p>
          <div v-else-if="previewLoading" class="flex justify-center py-12"><div class="animate-spin h-6 w-6 border-4 border-[#003366] border-t-transparent rounded-full"></div></div>
          <div v-else-if="preview" class="space-y-4">
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div class="min-w-0">
                <h4 class="font-bold text-[#003366] text-lg">{{ preview.title }}</h4>
                <p class="text-sm text-gray-600 whitespace-pre-line">{{ preview.description || $t('history.noDescription') }}</p>
              </div>
              <button
                v-if="!selected.isCurrent" type="button" @click="restore" :disabled="restoring"
                class="bg-[#003366] hover:bg-[#002244] disabled:opacity-60 text-white px-3 py-2 rounded font-bold text-xs uppercase shrink-0"
              >{{ restoring ? $t('history.restoring') : $t('history.restore', { version: selected.version }) }}</button>
            </div>
            <div v-if="preview.skills?.length" class="flex flex-wrap gap-1">
              <span v-for="(sk, i) in preview.skills" :key="i" class="px-2 py-0.5 bg-violet-100 text-violet-800 rounded text-[11px] font-bold border border-violet-200" :title="sk.promptText">⚡ {{ sk.name || `Skill #${i + 1}` }}</span>
            </div>
            <section v-for="(page, i) in preview.pages" :key="i" class="bg-white border border-gray-200 rounded shadow-sm">
              <div class="px-3 py-2 border-b text-xs font-bold text-gray-600 uppercase">
                {{ [page.sectionTitle, page.subSectionTitle, page.title].filter(Boolean).join(' › ') || $t('common.pageN', { n: i + 1 }) }}
              </div>
              <div class="report-html-content p-4 text-sm text-gray-900 overflow-x-auto" v-html="sanitizeHtml(page.content)"></div>
            </section>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  isOpen: Boolean,
  templateId: { type: String, default: '' },
  templateTitle: { type: String, default: '' },
})
const emit = defineEmits(['close', 'restored'])

const config = useRuntimeConfig()
const { t, locale } = useI18n()
const { token } = useAuth()
const apiBase = config.public.apiBaseUrl
const authHeaders = () => ({ Authorization: `Bearer ${token.value}` })

const versions = ref([])
const loading = ref(false)
const error = ref('')
const selected = ref(null)
const preview = ref(null)
const previewLoading = ref(false)
const restoring = ref(false)

const formatDate = (value) => new Date(value).toLocaleString(locale.value, { dateStyle: 'short', timeStyle: 'short' })

const load = async () => {
  loading.value = true
  error.value = ''
  selected.value = null
  preview.value = null
  try {
    versions.value = await $fetch(`${apiBase}/templates/${props.templateId}/versions`, { headers: authHeaders() })
    if (versions.value.length) await selectVersion(versions.value[0])
  } catch (err) {
    error.value = err?.data?.error || t('history.errLoad')
  } finally {
    loading.value = false
  }
}

const selectVersion = async (v) => {
  selected.value = v
  previewLoading.value = true
  try {
    preview.value = await $fetch(`${apiBase}/templates/${props.templateId}/versions/${v.version}`, { headers: authHeaders() })
  } catch (err) {
    preview.value = null
    alert(err?.data?.error || t('history.errVersion'))
  } finally {
    previewLoading.value = false
  }
}

const restore = async () => {
  const v = selected.value
  if (!v || !confirm(t('history.confirmRestore', { version: v.version }))) return
  restoring.value = true
  try {
    const template = await $fetch(`${apiBase}/templates/${props.templateId}/versions/${v.version}/restore`, { method: 'POST', headers: authHeaders() })
    emit('restored', template)
    await load()
  } catch (err) {
    alert(err?.data?.error || t('history.errRestore'))
  } finally {
    restoring.value = false
  }
}

watch(() => [props.isOpen, props.templateId], ([open, id]) => { if (open && id) load() }, { immediate: true })
</script>
