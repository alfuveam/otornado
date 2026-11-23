<script setup>
const { t, locale } = useI18n()
useHead({ title: () => `${t('results.title')} | O tornado`, meta: [{ name: 'robots', content: 'noindex, nofollow' }] })
const route = useRoute(), config = useRuntimeConfig()
const { token, isAdmin, fetchUser } = useAuth()
const ready = ref(false), busy = ref(false), error = ref(''), results = ref(null), version = ref('')
const source = ref(t('results.defaultSource'))
async function loadResults() {
 if (busy.value) return
 busy.value = true; error.value = ''
 try {
  const data = await $fetch(`${config.public.apiBaseUrl}/admin/survey/${encodeURIComponent(route.params.id)}/results`, { headers: { Authorization: `Bearer ${token.value}` }, query: version.value ? { version: version.value } : {} })
  results.value = data; version.value = data.version
 } catch { error.value = t('results.loadError') }
 finally { busy.value = false }
}
const percentage = value => Number(value).toLocaleString(locale.value, { maximumFractionDigits: 1 })
const duration = seconds => `${percentage(seconds / 60)} min`
const subtitle = computed(() => results.value ? t('results.subtitle', { title: results.value.title, version: results.value.version.slice(0, 12), date: new Date(results.value.generatedAt).toLocaleString(locale.value, { timeZone: 'America/Sao_Paulo' }) }) : '')
const prefix = computed(() => results.value ? `survey-${results.value.surveyId}-${results.value.version.slice(0, 12)}` : 'survey')
const participation = computed(() => results.value ? [{ label: t('results.opened'), count: results.value.participants }, { label: t('results.consented'), count: results.value.consented }, { label: t('results.submitted'), count: results.value.submitted }] : [])
const monthly = computed(() => {
 const months = new Map()
 for (const day of results.value?.daily || []) { const month = day.date.slice(0, 7); months.set(month, (months.get(month) || 0) + day.count) }
 return [...months].map(([month, count]) => ({ label: `${month.slice(5)}/${month.slice(0, 4)}`, count }))
})
function downloadData() {
 const blob = new Blob([JSON.stringify(results.value, null, 2)], { type: 'application/json' }), url = URL.createObjectURL(blob)
 const link = document.createElement('a'); link.href = url; link.download = `${prefix.value}-resultados.json`; link.click(); setTimeout(() => URL.revokeObjectURL(url), 1000)
}
onMounted(async () => { await fetchUser(); ready.value = true; if (isAdmin.value) await loadResults() })
</script>

<template>
 <main class="max-w-6xl mx-auto space-y-6 text-gray-800">
  <header class="space-y-2"><NuxtLink to="/admin/questionarios" class="text-blue-700 text-sm">← {{ $t('results.back') }}</NuxtLink><p class="text-sm uppercase tracking-widest text-blue-700 font-semibold">O tornado · {{ $t('survey.kicker') }}</p><h1 class="text-3xl font-bold text-[#003366]">{{ $t('results.title') }}</h1><p class="text-gray-600">{{ results?.title || $t('results.intro') }}</p></header>
  <p v-if="!ready" role="status">{{ $t('results.checkingAccess') }}</p><p v-else-if="!isAdmin" role="alert">{{ $t('adminSurvey.adminOnly') }} <NuxtLink to="/auth/login" class="underline">{{ $t('nav.login') }}</NuxtLink></p>
  <template v-else>
   <p v-if="error" role="alert" class="bg-red-50 text-red-800 p-4 rounded">{{ error }}</p>
   <section class="bg-white rounded-xl border p-5 flex flex-wrap items-end gap-4">
    <label v-if="results" class="flex-1 min-w-64">{{ $t('results.version') }}<select v-model="version" :disabled="busy" class="block w-full border rounded p-2 mt-1" @change="loadResults"><option v-for="v in results.versions" :key="v.version" :value="v.version">{{ v.current ? $t('results.current') : $t('results.previous') }} · {{ v.version.slice(0, 12) }} · {{ $t('results.versionStats', { submitted: v.submitted, participants: v.participants }) }}</option></select></label>
    <button :disabled="busy" class="bg-[#003366] text-white rounded px-4 py-2 disabled:opacity-50" @click="loadResults">{{ busy ? $t('adminSurvey.loading') : $t('results.refresh') }}</button>
    <button v-if="results" :disabled="busy" class="border rounded px-4 py-2" @click="downloadData">{{ $t('results.download') }}</button>
   </section>
   <template v-if="results">
    <p class="text-sm bg-blue-50 border border-blue-100 rounded p-4">{{ $t('results.notice') }}</p>
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
     <article class="bg-white rounded-xl border p-5"><p class="text-sm text-gray-600">{{ $t('results.opened') }}</p><p class="text-3xl font-bold text-[#003366] mt-2">{{ results.participants }}</p></article>
     <article class="bg-white rounded-xl border p-5"><p class="text-sm text-gray-600">{{ $t('results.submitted') }}</p><p class="text-3xl font-bold text-[#003366] mt-2">{{ results.submitted }}</p></article>
     <article class="bg-white rounded-xl border p-5"><p class="text-sm text-gray-600">{{ $t('results.completion') }}</p><p class="text-3xl font-bold text-[#003366] mt-2">{{ results.consented ? `${percentage(results.completionPercent)}%` : '—' }}</p><p class="text-xs text-gray-500 mt-2">{{ $t('results.completionDetail', { submitted: results.submitted, consented: results.consented }) }}</p></article>
     <article class="bg-white rounded-xl border p-5"><p class="text-sm text-gray-600">{{ $t('results.median') }}</p><p class="text-2xl font-bold text-[#003366] mt-2">{{ results.durationSample ? duration(results.medianSeconds) : '—' }}</p><p class="text-xs text-gray-500 mt-2">{{ $t('results.meanDetail', { mean: results.durationSample ? duration(results.meanSeconds) : '—', n: results.durationSample }) }}</p></article>
    </div>
    <section class="bg-white rounded-xl border p-5 space-y-2"><label class="block font-medium">{{ $t('results.sourceLabel') }}<input v-model="source" maxlength="300" class="block w-full border rounded p-2 mt-1" /></label><p class="text-sm text-gray-600">{{ $t('results.sourceHint') }}</p></section>
    <SurveyResultChart :title="$t('results.chartParticipation')" :subtitle="subtitle" :rows="participation" :note="$t('results.noteParticipation', { participants: results.participants, consented: results.consented, submitted: results.submitted })" :source="source" :filename="`${prefix}-participacao`" />
    <SurveyResultChart v-if="monthly.length" :title="$t('results.chartMonthly')" :subtitle="subtitle" :rows="monthly" :note="$t('results.noteMonthly', { submitted: results.submitted })" :source="source" :filename="`${prefix}-envios-por-mes`" />
    <p v-if="!results.submitted" role="status" class="border rounded-xl bg-yellow-50 p-5">{{ $t('results.noSubmissions') }}</p>
    <SurveyResultChart v-for="(question, index) in results.questions" :key="`${results.version}-${question.id}`" :title="`${index + 1}. ${question.label}`" :subtitle="subtitle" :rows="question.type === 'choice' ? question.options : [{ label: $t('results.answered'), count: question.answered }, { label: $t('results.unanswered'), count: question.missing }]" :percent="question.type === 'choice'" :note="question.type === 'choice' ? $t(question.answered ? 'results.noteChoice' : 'results.noteChoiceEmpty', { submitted: results.submitted, answered: question.answered, missing: question.missing, invalid: question.invalid }) : $t('results.noteText', { submitted: results.submitted, answered: question.answered, missing: question.missing })" :source="source" :filename="`${prefix}-pergunta-${index + 1}`" />
    <p class="text-sm text-gray-600">{{ $t('results.footer') }}</p>
   </template>
  </template>
 </main>
</template>
