<script setup>
const { t, locale } = useI18n()
useHead({ title: () => `${t('adminSurvey.pageTitle')} | O tornado`, meta: [{ name: 'robots', content: 'noindex, nofollow' }] })
const { token, isAdmin, fetchUser } = useAuth()
const config = useRuntimeConfig()
const base = config.public.apiBaseUrl
const copiedSurvey = ref(''), manualLink = ref(null)
const ready = ref(false), busy = ref(false), error = ref(''), notice = ref('')
const templates = ref([]), invites = ref([]), editing = ref(''), startDate = ref(''), endDate = ref(''), deleting = ref('')
const blank = () => ({ title: '', consent: '', questions: [{ id: crypto.randomUUID(), label: '', type: 'choice', required: true, options: [1, 2, 3, 4, 5].map(n => t(`adminSurvey.likert${n}`)) }] })
const form = ref({ title: '', consent: '', questions: [] })
const request = (path, options = {}) => $fetch(`${base}/admin/survey${path}`, { ...options, headers: { Authorization: `Bearer ${token.value}` } })
async function run(fn) { if (busy.value) return; busy.value = true; error.value = ''; notice.value = ''; try { await fn() } catch (e) { error.value = typeof e.data === 'string' ? e.data : t('adminSurvey.opError') } finally { busy.value = false } }
async function refresh() { [templates.value, invites.value] = await Promise.all([request('/templates'), request('/access')]) }
function reset() { editing.value = ''; form.value = blank() }
function edit(tpl) { editing.value = tpl.id; form.value = JSON.parse(tpl.definition); notice.value = ''; window.scrollTo({ top: 0, behavior: 'smooth' }) }
async function save() { await run(async () => { const row = await request(`/templates${editing.value ? '/' + editing.value : ''}`, { method: editing.value ? 'PUT' : 'POST', body: form.value }); editing.value = row.id; await refresh(); notice.value = t('adminSurvey.saved') }) }
async function remove(id) { await run(async () => { await request(`/templates/${id}`, { method: 'DELETE' }); deleting.value = ''; if (editing.value === id) reset(); await refresh(); notice.value = t('adminSurvey.deleted') }) }
async function generate(tpl) { if (!startDate.value || !endDate.value || endDate.value < startDate.value) { error.value = t('adminSurvey.invalidRange'); return } await run(async () => { await request('/invites', { method: 'POST', body: { startDate: startDate.value, endDate: endDate.value, templateId: tpl.id } }); await refresh(); notice.value = t('adminSurvey.published') }) }
async function copySurveyLink(survey) {
 const link = new URL('/questionario', config.public.siteUrl || window.location.origin)
 link.hash = new URLSearchParams({ id: survey.code }).toString()
 copiedSurvey.value = ''; manualLink.value = null
 try {
  await navigator.clipboard.writeText(link.href)
  copiedSurvey.value = survey.id
 } catch {
  manualLink.value = { id: survey.id, url: link.href }
 }
}
function download(data, name) { const url = URL.createObjectURL(new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' })); const a = document.createElement('a'); a.href = url; a.download = name; a.click(); setTimeout(() => URL.revokeObjectURL(url), 1000) }
async function exportData() { await run(async () => download(await request('/export'), 'questionarios-pesquisa.json')) }
async function revoke(id) { await run(async () => { await request(`/invites/${id}/revoke`, { method: 'POST' }); await refresh() }) }
const displayDate = value => new Date(value).toLocaleDateString(locale.value, { timeZone: 'America/Sao_Paulo' })
const dateInput = date => new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Sao_Paulo', year: 'numeric', month: '2-digit', day: '2-digit' }).format(date)
onMounted(async () => { startDate.value = dateInput(new Date()); endDate.value = dateInput(new Date(Date.now() + 29 * 86400000)); await fetchUser(); ready.value = true; if (isAdmin.value) { reset(); await run(refresh) } })
</script>

<template>
 <div class="max-w-5xl mx-auto space-y-6 text-gray-800">
  <header class="flex flex-wrap justify-between gap-4"><div><NuxtLink to="/admin" class="text-blue-700 text-sm">← {{ $t('admin.title') }}</NuxtLink><h1 class="text-3xl font-bold text-[#003366] mt-2">{{ $t('adminSurvey.title') }}</h1><p class="mt-2 text-gray-600">{{ $t('adminSurvey.subtitle') }}</p></div><NuxtLink to="/questionario" class="text-blue-700 underline">{{ $t('adminSurvey.participantPage') }} ↗</NuxtLink></header>
  <p v-if="!ready">{{ $t('adminSurvey.loading') }}</p><p v-else-if="!isAdmin" role="alert">{{ $t('adminSurvey.adminOnly') }} <NuxtLink to="/auth/login" class="underline">{{ $t('nav.login') }}</NuxtLink></p>
  <template v-else>
   <p v-if="error" role="alert" class="bg-red-50 text-red-800 p-4 rounded">{{ error }}</p><p v-if="notice" role="status" class="bg-blue-50 text-blue-900 p-4 rounded">{{ notice }}</p>
   <form class="bg-white border rounded-xl p-6 space-y-5" @submit.prevent="save">
    <div class="flex justify-between"><h2 class="text-xl font-bold">{{ editing ? $t('adminSurvey.editTitle') : $t('adminSurvey.newTitle') }}</h2><button type="button" :disabled="busy" class="text-blue-700 underline" @click="reset">{{ $t('adminSurvey.createNew') }}</button></div>
    <fieldset :disabled="busy" class="space-y-5">
     <label class="block">{{ $t('adminSurvey.fieldTitle') }}<input v-model="form.title" required maxlength="200" class="block w-full border rounded p-2 mt-1" /></label>
     <label class="block">{{ $t('adminSurvey.fieldConsent') }}<textarea v-model="form.consent" required maxlength="10000" rows="5" class="block w-full border rounded p-2 mt-1" :placeholder="$t('adminSurvey.consentPlaceholder')" /></label>
     <article v-for="(q, i) in form.questions" :key="q.id" class="bg-gray-50 rounded border p-4 space-y-3">
      <div class="flex gap-3 items-center"><h3 class="font-bold flex-1">{{ $t('adminSurvey.question', { n: i + 1 }) }}</h3><button type="button" :disabled="i === 0" class="disabled:opacity-30" :aria-label="$t('adminSurvey.moveUp')" @click="[form.questions[i-1], form.questions[i]] = [form.questions[i], form.questions[i-1]]">↑</button><button type="button" :disabled="i === form.questions.length-1" class="disabled:opacity-30" :aria-label="$t('adminSurvey.moveDown')" @click="[form.questions[i+1], form.questions[i]] = [form.questions[i], form.questions[i+1]]">↓</button><button type="button" :disabled="form.questions.length === 1" class="text-red-700 disabled:opacity-30" @click="form.questions.splice(i, 1)">{{ $t('adminSurvey.remove') }}</button></div>
      <label class="block">{{ $t('adminSurvey.statement') }}<input v-model="q.label" required maxlength="2000" class="block w-full border rounded p-2 mt-1" /></label>
      <div class="flex gap-4 flex-wrap"><label>{{ $t('adminSurvey.type') }} <select v-model="q.type" class="border rounded p-2"><option value="choice">{{ $t('adminSurvey.typeChoice') }}</option><option value="text">{{ $t('adminSurvey.typeText') }}</option></select></label><label class="flex items-center gap-2"><input v-model="q.required" type="checkbox" />{{ $t('adminSurvey.requiredLabel') }}</label></div>
      <label v-if="q.type === 'choice'" class="block">{{ $t('adminSurvey.options') }}<textarea :value="q.options.join('\n')" required rows="5" class="block w-full border rounded p-2 mt-1" @input="q.options = $event.target.value.split('\n')" /></label>
     </article>
     <button type="button" :disabled="form.questions.length >= 100" class="text-blue-700 font-medium" @click="form.questions.push(blank().questions[0])">+ {{ $t('adminSurvey.addQuestion') }}</button>
    </fieldset>
    <button :disabled="busy" class="bg-[#003366] text-white px-5 py-3 rounded disabled:opacity-50">{{ $t('adminSurvey.save') }}</button>
   </form>
   <section class="bg-white border rounded-xl p-6 space-y-4">
    <h2 class="text-xl font-bold">{{ $t('adminSurvey.listTitle') }}</h2><p class="text-sm text-gray-600">{{ $t('adminSurvey.listIntro') }}</p>
    <div class="flex flex-wrap gap-4"><label>{{ $t('adminSurvey.startDate') }}<input v-model="startDate" type="date" required class="border rounded p-2 ml-2" /></label><label>{{ $t('adminSurvey.endDate') }}<input v-model="endDate" type="date" :min="startDate" required class="border rounded p-2 ml-2" /></label></div>
    <p class="text-sm text-gray-600">{{ $t('adminSurvey.rangeHint') }}</p>
    <p v-if="!templates.length" class="text-gray-500">{{ $t('adminSurvey.empty') }}</p>
    <article v-for="tpl in templates" :key="tpl.id" class="border-t pt-4 space-y-3"><div class="flex flex-wrap justify-between gap-3"><div><h3 class="font-semibold">{{ JSON.parse(tpl.definition).title }}</h3><p class="text-sm text-gray-500">{{ $t('adminSurvey.questionCount', JSON.parse(tpl.definition).questions.length) }}</p></div><div class="flex gap-4"><button :disabled="busy" class="text-blue-700" @click="edit(tpl)">{{ $t('common.edit') }}</button><button :disabled="busy" class="text-blue-700" @click="generate(tpl)">{{ $t('adminSurvey.publishPeriod') }}</button><button :disabled="busy" class="text-red-700" @click="deleting = tpl.id">{{ $t('common.delete') }}</button></div></div><div v-if="deleting === tpl.id" class="bg-red-50 p-3 rounded">{{ $t('adminSurvey.confirmDelete') }} <button :disabled="busy" class="font-bold underline mx-2" @click="remove(tpl.id)">{{ $t('adminSurvey.confirmDeleteBtn') }}</button><button @click="deleting = ''">{{ $t('common.cancel') }}</button></div></article>
   </section>
   <section v-if="invites.length" class="bg-blue-50 border rounded-xl p-6 space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3"><h2 class="text-xl font-bold">{{ $t('adminSurvey.publishedTitle') }}</h2><div class="flex flex-wrap gap-4"><button :disabled="busy" class="text-blue-700" @click="run(refresh)">{{ $t('adminSurvey.refresh') }}</button><button :disabled="busy" class="text-blue-700 font-bold" @click="exportData">{{ $t('adminSurvey.export') }}</button></div></div>
    <p>{{ $t('adminSurvey.publishedIntro') }}</p>
    <article v-for="survey in invites" :key="survey.id" class="border-t pt-3 space-y-2">
     <div class="flex flex-wrap justify-between gap-3"><h3 class="font-semibold">{{ JSON.parse(survey.definition).title }}</h3><button v-if="templates.some(tpl => tpl.id === survey.templateId)" type="button" :disabled="busy" class="text-blue-700 font-medium" @click="edit(templates.find(tpl => tpl.id === survey.templateId))">{{ $t('adminSurvey.editSurvey') }}</button></div>
     <NuxtLink :to="`/admin/resultados/${survey.id}`" class="inline-block text-blue-700 font-semibold underline">{{ $t('adminSurvey.viewResults') }}</NuxtLink>
     <code class="block text-sm break-all select-all">{{ survey.code }}</code>
     <button type="button" class="bg-[#003366] text-white rounded px-4 py-2" @click="copySurveyLink(survey)">{{ copiedSurvey === survey.id ? $t('adminSurvey.linkCopied') : $t('adminSurvey.copyLink') }}</button>
     <span v-if="copiedSurvey === survey.id" role="status" class="text-sm text-green-800 ml-2">{{ $t('adminSurvey.readyToShare') }}</span>
     <label v-if="manualLink?.id === survey.id" class="block text-sm">{{ $t('adminSurvey.copyManual') }}
      <input :value="manualLink.url" readonly class="block w-full border rounded p-2 mt-1" @focus="$event.target.select()" @click="$event.target.select()" />
     </label>
     <p>{{ $t('adminSurvey.period', { start: displayDate(survey.startsAt), end: displayDate(new Date(survey.expiresAt).getTime() - 1) }) }} · {{ survey.revoked ? $t('adminSurvey.revoked') : $t('adminSurvey.publishedStatus') }}</p>
     <button v-if="!survey.revoked" :disabled="busy" class="text-red-700" @click="revoke(survey.id)">{{ $t('adminSurvey.revoke') }}</button>
    </article>
   </section>
  </template>
 </div>
</template>
