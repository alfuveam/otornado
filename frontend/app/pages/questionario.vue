<script setup>
useHead({ title: 'Questionário de pesquisa | O tornado', meta: [{ name: 'robots', content: 'noindex, nofollow' }, { name: 'referrer', content: 'no-referrer' }] })
const api = useRuntimeConfig().public.apiBaseUrl
const code = ref(''), state = ref(null), busy = ref(false), error = ref(''), accepted = ref(false), index = ref(0), value = ref('')
const localStatus = ref(''), localEnabled = ref(true), recovery = ref(null)
const identityWarning = ref('')
let browserToken, browserScope, sessionId, timer, last = 0
async function digest(text) {
 const hash = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(text))
 return Array.from(new Uint8Array(hash), byte => byte.toString(16).padStart(2, '0')).join('')
}
async function identifyBrowser() {
 const scope = await digest(code.value.trim())
 if (browserToken && browserScope === scope) return
 browserScope = scope
 const key = `otornado:survey-browser:v1:${scope}`
 browserToken = null
 try { browserToken = localStorage.getItem(key) } catch {}
 if (!/^[a-f0-9]{64}$/.test(browserToken || '')) {
  browserToken = Array.from(crypto.getRandomValues(new Uint8Array(32)), byte => byte.toString(16).padStart(2, '0')).join('')
  try { localStorage.setItem(key, browserToken) } catch { identityWarning.value = 'Este navegador bloqueou o armazenamento. Sua participação só poderá ser retomada nesta visita. Baixe suas respostas antes de sair.' }
 }
}
async function browserFingerprint() {
 return digest(JSON.stringify({ version: 1, userAgent: navigator.userAgent, language: navigator.language,
  timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
  screen: [screen.width, screen.height, screen.colorDepth], hardwareConcurrency: navigator.hardwareConcurrency || null }))
}
const storageKey = () => `otornado:survey:v1:${state.value.participantId}:${state.value.version}`
function snapshot() {
 const answers = { ...state.value.answers }
 if (!finished.value && question.value && !recovery.value) answers[question.value.id] = value.value
 return { schemaVersion: 1, participantId: state.value.participantId, version: state.value.version,
  definition: state.value.definition, answers, submittedAt: state.value.submittedAt,
  savedAt: new Date().toISOString(), questionId: question.value?.id,
  pending: !finished.value && !!question.value && value.value !== (state.value.answers[question.value.id] || '') }
}
function persistLocal() {
 if (!state.value?.consentedAt || !localEnabled.value || recovery.value) return
 try {
  const copy = snapshot()
  localStorage.setItem(storageKey(), JSON.stringify(copy))
  localStatus.value = copy.pending ? 'Rascunho salvo neste navegador. Há alterações pendentes de envio ao servidor.' : 'Cópia salva neste navegador e respostas confirmadas no servidor.'
 } catch { localStatus.value = 'O navegador não permitiu salvar a cópia local. O salvamento no servidor continua disponível.' }
}
function readLocal() {
 if (!state.value.consentedAt || finished.value) return
 try {
  const copy = JSON.parse(localStorage.getItem(storageKey()) || 'null')
  if (copy?.schemaVersion !== 1 || copy.participantId !== state.value.participantId || copy.version !== state.value.version || !copy.pending) return
  const q = state.value.definition.questions.find(q => q.id === copy.questionId)
  const answer = copy.answers?.[q?.id]
  if (!q || typeof answer !== 'string' || answer.length > 4000 || (q.type === 'choice' && answer !== '' && !q.options.includes(answer))) return
  if (answer !== (state.value.answers[q.id] || '')) recovery.value = { questionId: q.id, answer }
 } catch { localStatus.value = 'Não foi possível recuperar a cópia local. As respostas do servidor foram carregadas.' }
}
function restoreLocal() {
 index.value = state.value.definition.questions.findIndex(q => q.id === recovery.value.questionId)
 value.value = recovery.value.answer; recovery.value = null
 persistLocal(); last = performance.now(); run(() => track('question_view'))
}
function discardLocal() { recovery.value = null; loadValue(); persistLocal(); last = performance.now(); run(() => track('question_view')) }
function removeLocal() {
 try { localStorage.removeItem(storageKey()); localEnabled.value = false; localStatus.value = 'Cópia das respostas removida. O identificador do navegador foi mantido para retomar a participação. O salvamento local das respostas está desativado nesta visita.' }
 catch { localStatus.value = 'Não foi possível remover a cópia local neste navegador.' }
}
function downloadResult() {
 const url = URL.createObjectURL(new Blob([JSON.stringify(snapshot(), null, 2)], { type: 'application/json' }))
 const link = document.createElement('a'); link.href = url; link.download = `questionario-${state.value.participantId}.json`; link.click()
 setTimeout(() => URL.revokeObjectURL(url), 1000)
}
const question = computed(() => state.value?.definition.questions[index.value])
const finished = computed(() => !!state.value?.submittedAt)
const canTrack = () => state.value?.consentedAt && !finished.value && !recovery.value
function loadValue() { value.value = state.value?.answers[question.value?.id] || '' }
async function action(action, extra = {}) {
  sessionId ||= crypto.randomUUID()
  await identifyBrowser()
  const body = { action, browserToken, sessionId, eventId: crypto.randomUUID(), ...extra }
  // Retry an uncertain response with the SAME event ID to avoid duplicate writes.
  const send = () => $fetch(`${api}/survey/action`, { method: 'POST', headers: { Authorization: `Bearer ${code.value.trim()}` }, body })
  try { return await send() } catch (e) { if (!e.response || e.response.status >= 500) return await send(); throw e }
}
async function run(fn) {
 if (busy.value) return
 busy.value = true; error.value = ''
 try { await fn() } catch (e) { error.value = typeof e.data === 'string' ? e.data : (e.data?.message || 'Não foi possível salvar. Verifique a conexão e tente novamente.') }
 finally { busy.value = false }
}
async function enter() { await run(async () => { state.value = await action('open'); loadValue(); readLocal(); persistLocal(); last = performance.now(); if (canTrack()) await track('question_view') }) }
async function consent() { await run(async () => { state.value = await action('consent', { accepted: accepted.value, fingerprint: await browserFingerprint() }); persistLocal(); last = performance.now(); await track('question_view') }) }
async function save() {
 persistLocal()
 if (value.value !== (state.value.answers[question.value.id] || '')) state.value = await action('answer', { questionId: question.value.id, value: value.value })
 persistLocal()
}
async function move(delta) { await run(async () => { await save(); await track('heartbeat'); index.value += delta; loadValue(); await track('question_view') }) }
async function submit() { await run(async () => { await save(); await track('heartbeat'); state.value = await action('submit'); persistLocal() }) }
async function track(kind) {
 if (!canTrack()) return
 const now = performance.now(), elapsedMs = Math.round(now - last); last = now
 await action(kind, { questionId: question.value.id, elapsedMs: Math.min(86400000, elapsedMs) })
}
function visibility() {
 if (busy.value || !canTrack()) return
 run(async () => { await save(); await track(document.hidden ? 'hidden' : 'visible') })
}
function leaving(event) { if (canTrack()) { event.preventDefault(); event.returnValue = '' } }
onMounted(() => {
 const sharedId = new URLSearchParams(window.location.hash.slice(1)).get('id')
 if (sharedId && /^[a-f0-9]{48}$/.test(sharedId)) code.value = sharedId

 document.addEventListener('visibilitychange', visibility)
 window.addEventListener('beforeunload', leaving)
 timer = setInterval(() => { if (!document.hidden && canTrack() && !busy.value) run(async () => { await save(); await track('heartbeat') }) }, 15000)
})
onBeforeUnmount(() => { clearInterval(timer); document.removeEventListener('visibilitychange', visibility); window.removeEventListener('beforeunload', leaving) })
</script>

<template>
 <section class="max-w-2xl mx-auto bg-white rounded-xl border border-gray-200 p-6 sm:p-10 shadow-sm space-y-6 text-gray-800">
  <div><p class="text-sm font-bold uppercase tracking-widest text-blue-700">O tornado · Pesquisa</p><h1 class="text-3xl font-bold text-[#003366] mt-2">{{ state?.definition.title || 'Questionário de pesquisa' }}</h1></div>
  <p v-if="identityWarning" role="status" class="bg-yellow-50 text-yellow-900 rounded p-3">{{ identityWarning }}</p>
  <p v-if="error" role="alert" class="bg-red-50 text-red-800 border border-red-200 rounded p-3">{{ error }}</p>
  <form v-if="!state" class="space-y-4" @submit.prevent="enter">
   <p>Digite o ID do survey fornecido pelo pesquisador. Todos usam o mesmo ID, mas cada navegador mantém sua própria participação. Para retomar suas respostas, use o mesmo navegador e perfil.</p>
   <label for="invite" class="block font-medium">ID de acesso</label><input id="invite" v-model="code" required maxlength="48" autocomplete="off" spellcheck="false" class="w-full border rounded p-3 font-mono" />
   <p class="text-sm text-gray-600">Ao acessar, salvamos um identificador aleatório neste navegador e registramos a abertura da sua participação. Após seu consentimento, registramos respostas, alterações, navegação, visibilidade da página e tempos de interação para a pesquisa.</p>
   <button :disabled="busy" class="bg-[#003366] text-white rounded px-5 py-3 disabled:opacity-50">{{ busy ? 'Verificando…' : 'Acessar questionário' }}</button>
  </form>
  <div v-else-if="finished" role="status" class="space-y-3"><h2 class="text-xl font-bold text-green-800">Respostas enviadas. Obrigado por participar!</h2><p>O envio foi registrado em {{ new Date(state.submittedAt).toLocaleString('pt-BR') }}.</p><p class="text-sm">Protocolo: {{ state.participantId }}</p></div>
  <form v-else-if="!state.consentedAt" class="space-y-5" @submit.prevent="consent">
   <h2 class="text-xl font-bold">Consentimento para participação</h2><p class="whitespace-pre-wrap">{{ state.definition.consent }}</p>
   <p class="text-sm text-gray-600">O registro inclui versões das respostas, datas, sessões, perguntas visualizadas e períodos de atividade. Com seu consentimento, também registramos um fingerprint pseudônimo calculado a partir do tipo de navegador, idioma, fuso horário, características da tela e quantidade de processadores lógicos, para analisar possíveis participações repetidas. Evite informar dados pessoais nos campos abertos. A participação é voluntária; você pode interromper o preenchimento.</p>
   <p class="text-sm text-gray-600">Uma cópia das respostas também será salva neste navegador. Em dispositivos compartilhados, você pode removê-la ao terminar. O ID de acesso não será armazenado.</p>
   <label class="flex items-start gap-3"><input v-model="accepted" type="checkbox" required class="mt-1" /><span>Li as informações e concordo em participar e com o registro descrito.</span></label>
   <button :disabled="busy || !accepted" class="bg-[#003366] text-white rounded px-5 py-3 disabled:opacity-50">Iniciar participação</button>
  </form>
  <div v-else-if="recovery" class="space-y-4 bg-blue-50 rounded p-4">
   <h2 class="font-bold">Há uma resposta não sincronizada neste navegador</h2>
   <p>Você pode recuperar o rascunho local para revisar e enviar, ou continuar com as respostas confirmadas no servidor.</p>
   <div class="flex flex-wrap gap-3"><button :disabled="busy" class="bg-[#003366] text-white rounded px-4 py-2" @click="restoreLocal">Recuperar rascunho</button><button :disabled="busy" class="border rounded px-4 py-2" @click="discardLocal">Usar respostas do servidor</button></div>
  </div>
  <form v-else class="space-y-6" @submit.prevent="index < state.definition.questions.length - 1 ? move(1) : submit()">
   <div><p class="text-sm text-gray-600">Pergunta {{ index + 1 }} de {{ state.definition.questions.length }}</p><progress :value="index + 1" :max="state.definition.questions.length" class="w-full mt-2" /></div>
   <fieldset :disabled="busy"><legend class="text-xl font-semibold mb-4">{{ question.label }} <span class="text-sm font-normal">{{ question.required ? '(obrigatória)' : '(opcional)' }}</span></legend>
    <textarea v-if="question.type === 'text'" v-model="value" :required="question.required" maxlength="4000" rows="5" class="w-full border rounded p-3" :aria-label="question.label" @input="persistLocal" />
    <div v-else class="space-y-3"><label v-for="option in question.options" :key="option" class="flex gap-3 p-3 border rounded cursor-pointer"><input v-model="value" type="radio" :value="option" :required="question.required" name="answer" @change="run(save)" /><span>{{ option }}</span></label><button v-if="!question.required && value" type="button" class="text-sm underline" @click="value = ''; run(save)">Limpar resposta</button></div>
   </fieldset>
   <p class="text-xs text-gray-500" aria-live="polite">{{ busy ? 'Salvando…' : 'Salvamento automático a cada 15 segundos e ao navegar. Mantenha seu ID para retomar.' }}</p>
   <div class="flex justify-between gap-3"><button type="button" :disabled="busy || index === 0" class="border rounded px-4 py-3 disabled:opacity-40" @click="move(-1)">Anterior</button><button :disabled="busy" class="bg-[#003366] text-white rounded px-5 py-3 disabled:opacity-50">{{ index === state.definition.questions.length - 1 ? 'Enviar respostas' : 'Salvar e continuar' }}</button></div>
  </form>
  <aside v-if="state?.consentedAt && !recovery" class="border-t pt-4 space-y-3 text-sm">
   <p aria-live="polite">{{ localStatus }}</p>
   <p class="text-gray-600">A cópia fica neste navegador e pode ser apagada ao limpar os dados do site. Use o mesmo navegador e perfil para retomar. Limpar os dados do site remove também o identificador da participação. Em dispositivo compartilhado, remova a cópia ao terminar.</p>
   <div class="flex flex-wrap gap-4"><button type="button" :disabled="busy" class="text-blue-700 underline" @click="downloadResult">{{ finished ? 'Baixar minhas respostas (JSON)' : 'Baixar rascunho (JSON)' }}</button><button v-if="localEnabled" type="button" :disabled="busy" class="text-red-700 underline" @click="removeLocal">Remover cópia deste navegador</button><button v-else type="button" class="text-blue-700 underline" @click="localEnabled = true; persistLocal()">Ativar cópia neste navegador</button></div>
  </aside>
 </section>
</template>
