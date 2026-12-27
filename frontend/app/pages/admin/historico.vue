<template>
  <AdminPage :title="$t('staff.nav.history')" :subtitle="$t('staff.history.intro')" :areas="['staff']" @ready="start">
    <form class="flex flex-wrap items-end gap-3 text-sm bg-white border border-gray-200 rounded p-4" @submit.prevent="search">
      <label>{{ $t('staff.history.person') }}<select v-model="actor" class="block border border-gray-300 rounded p-2 mt-1 bg-white text-gray-900"><option value="">{{ $t('staff.history.everyone') }}</option><option v-for="p in people" :key="p.id" :value="p.id">{{ p.name }}</option></select></label>
      <label>{{ $t('staff.history.from') }}<input v-model="from" type="date" :max="to || undefined" class="block border border-gray-300 rounded p-2 mt-1 bg-white text-gray-900"></label>
      <label>{{ $t('staff.history.to') }}<input v-model="to" type="date" :min="from || undefined" class="block border border-gray-300 rounded p-2 mt-1 bg-white text-gray-900"></label>
      <button class="bg-[#003366] text-white px-4 py-2 rounded font-bold">{{ $t('staff.history.filter') }}</button>
    </form>

    <div v-if="writes && data?.items.length" class="flex flex-wrap items-center gap-3 text-sm">
      <button type="button" class="bg-[#003366] text-white px-4 py-2 rounded font-bold disabled:opacity-50" :disabled="!selected.length || running" @click="undoIds(selected)">{{ $t('staff.history.undoSelected', { n: selected.length }) }}</button>
      <button v-if="shown.actor" type="button" class="border border-red-700 text-red-700 bg-white px-4 py-2 rounded font-bold disabled:opacity-50" :disabled="running" @click="undoAll">{{ $t('staff.history.undoAll', { name: nameOf(shown.actor) }) }}</button>
      <span v-else class="text-gray-600">{{ $t('staff.history.pickPerson') }}</span>
      <label v-if="undoable.length" class="flex items-center gap-2"><input type="checkbox" class="w-5 h-5" :checked="allSelected" @change="toggleAll"> {{ $t('staff.history.selectPage') }}</label>
    </div>
    <div aria-live="polite">
      <p v-if="running">{{ $t('staff.history.running') }}</p>
      <p v-else-if="feedback" class="bg-blue-50 text-blue-900 p-4 rounded">{{ feedback }}</p>
      <ul v-if="failed.length" class="mt-3 text-sm text-red-800 space-y-1"><li v-for="f in failed" :key="f.id">{{ f.name }}: {{ codeText(f.code) }}</li></ul>
    </div>

    <p v-if="data && !data.items.length" class="text-gray-600">{{ $t('staff.history.empty') }}</p>
    <ul v-else-if="data" class="space-y-3">
      <li v-for="c in data.items" :key="c.id" class="bg-white border border-gray-200 rounded p-5 flex flex-wrap items-start gap-4 text-sm">
        <input v-if="writes && open(c)" v-model="selected" type="checkbox" :value="c.id" class="w-5 h-5 mt-0.5" :aria-label="$t('staff.history.select', { name: title(c) })">
        <div class="flex-1 min-w-[200px] space-y-1 break-words">
          <strong class="text-base">{{ title(c) }}</strong>
          <p class="text-gray-600">{{ c.actor_name }} · {{ time(c.created_at) }}</p>
          <details><summary class="cursor-pointer text-blue-700">{{ $t('staff.history.values') }}</summary>
            <dl class="mt-2 space-y-2"><div v-for="field in fieldsOf(c)" :key="field"><dt class="text-gray-600">{{ $t(`staff.fields.${field}`) }}</dt>
              <dd><del class="text-gray-500">{{ text(field, c.before[field]) }}</del> → <ins class="no-underline font-bold">{{ text(field, c.after[field]) }}</ins></dd></div></dl>
          </details>
        </div>
        <button v-if="writes && open(c)" type="button" class="text-blue-700 underline font-medium disabled:opacity-50" :disabled="running" @click="undoIds([c.id])">{{ $t('staff.history.undo') }}</button>
        <span v-else-if="c.undone_at" class="text-gray-600">{{ $t('staff.history.undoneBy', { name: c.undone_by_name || '—', date: time(c.undone_at) }) }}</span>
        <span v-else-if="!c.can_undo" class="text-gray-600">{{ $t('staff.history.final') }}</span>
      </li>
    </ul>
    <div v-if="data && data.total > data.limit" class="flex items-center justify-end gap-3 text-sm">
      <button type="button" class="border rounded px-3 py-2 bg-white disabled:opacity-50" :disabled="page <= 1" @click="go(page - 1)">{{ $t('staff.history.previous') }}</button>
      <span>{{ page }} / {{ Math.ceil(data.total / data.limit) }}</span>
      <button type="button" class="border rounded px-3 py-2 bg-white disabled:opacity-50" :disabled="page * data.limit >= data.total" @click="go(page + 1)">{{ $t('staff.history.next') }}</button>
    </div>
  </AdminPage>
</template>

<script setup>
const ACTIONS = ['access.set', 'user.block', 'user.unblock', 'report.block', 'report.unblock', 'survey.create', 'survey.update', 'survey.delete', 'survey.publish', 'survey.revoke', 'undo', 'redo']
const { t, locale } = useI18n()
const { api, can, codeText, errorOf, abilityNames } = useStaff()
const route = useRoute()
const actor = ref(String(route.query.actor || '')), from = ref(''), to = ref(''), page = ref(1)
const data = ref(null), team = ref([]), selected = ref([]), running = ref(false), feedback = ref(''), failed = ref([])
// Os filtros da lista na tela: "desfazer tudo" vale para o que foi listado, não para um campo mudado depois.
const shown = ref({})
const filters = () => {
  const out = {}
  if (actor.value) out.actor = actor.value
  if (from.value) out.from = new Date(`${from.value}T00:00:00`).toISOString()
  if (to.value) { const end = new Date(`${to.value}T00:00:00`); end.setDate(end.getDate() + 1); out.to = end.toISOString() }
  return out
}
const load = async () => {
  try { data.value = await api('/history', { query: { ...shown.value, page: page.value } }); selected.value = [] } catch (e) { feedback.value = errorOf(e) }
}
const search = () => { shown.value = filters(); page.value = 1; feedback.value = ''; failed.value = []; return load() }
const go = (p) => { page.value = p; return load() }
const start = async () => { await search(); try { team.value = (await api('/team')).items } catch { /* o filtro segue com os nomes da lista */ } }
// Quem saiu da equipe continua no filtro: vem dos nomes da lista.
const people = computed(() => {
  const all = new Map(team.value.map(p => [p.id, p.name]))
  for (const c of data.value?.items || []) if (c.actor_id) all.set(c.actor_id, c.actor_name)
  if (actor.value && !all.has(actor.value)) all.set(actor.value, actor.value.slice(0, 8))
  return [...all].map(([id, name]) => ({ id, name })).sort((a, b) => a.name.localeCompare(b.name))
})
const nameOf = id => people.value.find(p => p.id === id)?.name || ''
const writes = computed(() => can('staff', 'write'))
const open = c => c.can_undo && !c.undone_at
const undoable = computed(() => (data.value?.items || []).filter(open))
const allSelected = computed(() => undoable.value.length > 0 && selected.value.length === undoable.value.length)
const toggleAll = () => { selected.value = allSelected.value ? [] : undoable.value.map(c => c.id) }
const time = v => new Date(v).toLocaleString(locale.value, { dateStyle: 'short', timeStyle: 'short' })
const title = c => [ACTIONS.includes(c.action) ? t(`staff.actions.${c.action.replace('.', '_')}`) : c.action, c.label].filter(Boolean).join(' · ')
const fieldsOf = c => Object.keys(c.after).filter(f => f !== 'version').sort()
const text = (field, v) => {
  if (v === null || v === undefined || v === '') return '—'
  if (typeof v === 'boolean') return t(v ? 'common.yes' : 'common.no')
  if (field === 'abilities') return abilityNames(v) || '—'
  if (field === 'definition') return `${v.title} (${t('adminSurvey.questionCount', v.questions?.length || 0)}): ${(v.questions || []).map(q => q.label).join('; ')}`.slice(0, 600)
  if (field === 'expires_at') return time(new Date(v).getTime() - 1)
  return field === 'starts_at' ? time(v) : String(v)
}
const run = async (body) => {
  running.value = true
  feedback.value = ''
  const names = new Map((data.value?.items || []).map(c => [c.id, title(c)]))
  const errors = new Map()
  let undone = 0, message = ''
  try {
    // O servidor desfaz até 300 por vez e avisa se sobrou.
    for (let more = true; more;) {
      const r = await api('/history/undo', { method: 'POST', body })
      undone += r.undone
      for (const f of r.failed) errors.set(f.id, { ...f, name: names.get(f.id) || `#${f.id}` })
      more = r.more && r.undone > 0
    }
  } catch (e) { message = errorOf(e) } finally { running.value = false }
  failed.value = [...errors.values()]
  await load()
  feedback.value = [undone || !message ? t('staff.history.result', { undone, failed: errors.size }) : '', message].filter(Boolean).join(' ')
}
const undoIds = ids => window.confirm(t('staff.history.confirm', { n: ids.length })) && run({ ids: [...ids] })
const undoAll = () => window.confirm(t('staff.history.confirmAll', { name: nameOf(shown.value.actor) })) && run({ ...shown.value })
</script>
