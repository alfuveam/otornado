<script setup>
useHead({ title: 'Resultados quantitativos | O tornado', meta: [{ name: 'robots', content: 'noindex, nofollow' }] })
const route = useRoute(), config = useRuntimeConfig()
const { token, isAdmin, fetchUser } = useAuth()
const ready = ref(false), busy = ref(false), error = ref(''), results = ref(null), version = ref('')
const source = ref('Fonte: dados da pesquisa. Elaboração própria.')
async function loadResults() {
 if (busy.value) return
 busy.value = true; error.value = ''
 try {
  const data = await $fetch(`${config.public.apiBaseUrl}/admin/survey/${encodeURIComponent(route.params.id)}/results`, { headers: { Authorization: `Bearer ${token.value}` }, query: version.value ? { version: version.value } : {} })
  results.value = data; version.value = data.version
 } catch { error.value = 'Não foi possível carregar os resultados. Verifique seu acesso e tente atualizar.' }
 finally { busy.value = false }
}
const percentage = value => Number(value).toLocaleString('pt-BR', { maximumFractionDigits: 1 })
const duration = seconds => `${percentage(seconds / 60)} min`
const subtitle = computed(() => results.value ? `${results.value.title} · versão ${results.value.version.slice(0, 12)} · coleta até ${new Date(results.value.generatedAt).toLocaleString('pt-BR', { timeZone: 'America/Sao_Paulo' })} (Brasília)` : '')
const prefix = computed(() => results.value ? `survey-${results.value.surveyId}-${results.value.version.slice(0, 12)}` : 'survey')
const participation = computed(() => results.value ? [{ label: 'Participações abertas', count: results.value.participants }, { label: 'Com consentimento', count: results.value.consented }, { label: 'Respostas enviadas', count: results.value.submitted }] : [])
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
  <header class="space-y-2"><NuxtLink to="/admin/questionarios" class="text-blue-700 text-sm">← Questionários</NuxtLink><p class="text-sm uppercase tracking-widest text-blue-700 font-semibold">O tornado · Pesquisa</p><h1 class="text-3xl font-bold text-[#003366]">Resultados quantitativos</h1><p class="text-gray-600">{{ results?.title || 'Indicadores e gráficos para análise da pesquisa.' }}</p></header>
  <p v-if="!ready" role="status">Verificando acesso…</p><p v-else-if="!isAdmin" role="alert">Esta página exige uma conta de administrador. <NuxtLink to="/auth/login" class="underline">Entrar</NuxtLink></p>
  <template v-else>
   <p v-if="error" role="alert" class="bg-red-50 text-red-800 p-4 rounded">{{ error }}</p>
   <section class="bg-white rounded-xl border p-5 flex flex-wrap items-end gap-4">
    <label v-if="results" class="flex-1 min-w-64">Versão do questionário<select v-model="version" :disabled="busy" class="block w-full border rounded p-2 mt-1" @change="loadResults"><option v-for="v in results.versions" :key="v.version" :value="v.version">{{ v.current ? 'Atual' : 'Anterior' }} · {{ v.version.slice(0, 12) }} · {{ v.submitted }} envios / {{ v.participants }} participações</option></select></label>
    <button :disabled="busy" class="bg-[#003366] text-white rounded px-4 py-2 disabled:opacity-50" @click="loadResults">{{ busy ? 'Carregando…' : 'Atualizar resultados' }}</button>
    <button v-if="results" :disabled="busy" class="border rounded px-4 py-2" @click="downloadData">Baixar dados agregados (JSON)</button>
   </section>
   <template v-if="results">
    <p class="text-sm bg-blue-50 border border-blue-100 rounded p-4">Cada participação corresponde a um navegador identificado, não necessariamente a uma pessoa distinta. Os gráficos de respostas incluem somente envios finais da versão selecionada; rascunhos ficam fora das distribuições.</p>
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
     <article class="bg-white rounded-xl border p-5"><p class="text-sm text-gray-600">Participações abertas</p><p class="text-3xl font-bold text-[#003366] mt-2">{{ results.participants }}</p></article>
     <article class="bg-white rounded-xl border p-5"><p class="text-sm text-gray-600">Respostas enviadas</p><p class="text-3xl font-bold text-[#003366] mt-2">{{ results.submitted }}</p></article>
     <article class="bg-white rounded-xl border p-5"><p class="text-sm text-gray-600">Conclusão entre consentidos</p><p class="text-3xl font-bold text-[#003366] mt-2">{{ results.consented ? `${percentage(results.completionPercent)}%` : '—' }}</p><p class="text-xs text-gray-500 mt-2">{{ results.submitted }} / {{ results.consented }} participações</p></article>
     <article class="bg-white rounded-xl border p-5"><p class="text-sm text-gray-600">Duração mediana até o envio</p><p class="text-2xl font-bold text-[#003366] mt-2">{{ results.durationSample ? duration(results.medianSeconds) : '—' }}</p><p class="text-xs text-gray-500 mt-2">Média: {{ results.durationSample ? duration(results.meanSeconds) : '—' }} · n = {{ results.durationSample }}. Inclui pausas.</p></article>
    </div>
    <section class="bg-white rounded-xl border p-5 space-y-2"><label class="block font-medium">Fonte exibida nas figuras<input v-model="source" maxlength="300" class="block w-full border rounded p-2 mt-1" /></label><p class="text-sm text-gray-600">Baixe cada gráfico em PNG de alta resolução (até 3.600 px de largura) ou SVG vetorial. As figuras têm fundo branco, valores, versão, data de extração e tamanho da amostra. A tabela abaixo de cada gráfico permite conferir os números.</p></section>
    <SurveyResultChart title="Participação no survey" :subtitle="subtitle" :rows="participation" :note="`Etapas cumulativas, não categorias exclusivas. Base: ${results.participants} participações abertas; ${results.consented} consentiram; ${results.submitted} enviaram.`" :source="source" :filename="`${prefix}-participacao`" />
    <SurveyResultChart v-if="monthly.length" title="Respostas enviadas por mês" :subtitle="subtitle" :rows="monthly" :note="`Base: ${results.submitted} envios finais. Datas no fuso America/Sao_Paulo. Meses sem envio não são exibidos.`" :source="source" :filename="`${prefix}-envios-por-mes`" />
    <p v-if="!results.submitted" role="status" class="border rounded-xl bg-yellow-50 p-5">Ainda não há respostas enviadas nesta versão. Os gráficos abaixo mostram as opções cadastradas, sem resultados simulados.</p>
    <SurveyResultChart v-for="(question, index) in results.questions" :key="`${results.version}-${question.id}`" :title="`${index + 1}. ${question.label}`" :subtitle="subtitle" :rows="question.type === 'choice' ? question.options : [{ label: 'Respondida', count: question.answered }, { label: 'Sem resposta', count: question.missing }]" :percent="question.type === 'choice'" :note="question.type === 'choice' ? `Base: ${results.submitted} envios finais; n = ${question.answered} respostas válidas; ${question.missing} ausentes; ${question.invalid} inválidas. Percentuais calculados sobre respostas válidas${question.answered ? '.' : ' (sem base para estimar a distribuição).'}` : `Pergunta aberta: apenas presença de resposta, sem análise de conteúdo. Base: ${results.submitted} envios finais; ${question.answered} respondidas; ${question.missing} ausentes.`" :source="source" :filename="`${prefix}-pergunta-${index + 1}`" />
    <p class="text-sm text-gray-600">Estatística descritiva. Versões não são combinadas. Fingerprints semelhantes não são excluídos automaticamente. A duração é o tempo entre consentimento e envio, incluindo pausas e retomadas; não representa atenção ativa.</p>
   </template>
  </template>
 </main>
</template>
