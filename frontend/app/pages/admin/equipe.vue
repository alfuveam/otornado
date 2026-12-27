<template>
  <AdminPage :title="$t('staff.nav.team')" :subtitle="$t('staff.team.intro')" :areas="['staff']" @ready="load">
    <p v-if="feedback" role="status" class="bg-blue-50 text-blue-900 p-4 rounded">{{ feedback }}</p>

    <section v-if="can('staff', 'write')" class="bg-white border border-gray-200 rounded p-5 space-y-3">
      <h3 class="font-bold text-lg">{{ $t('staff.team.give') }}</h3>
      <label class="block text-sm">{{ $t('admin.userSearch') }}
        <input v-model="search" type="search" class="block w-full border border-gray-300 rounded p-2 mt-1 bg-white text-gray-900">
      </label>
      <ul v-if="search.trim().length > 1" class="divide-y divide-gray-100">
        <li v-for="u in found" :key="u.id" class="py-2 flex flex-wrap justify-between items-center gap-3 text-sm">
          <span class="break-all"><strong>{{ u.name || $t('admin.noName') }}</strong> <span class="text-gray-600">{{ u.email }}</span></span>
          <button type="button" class="text-blue-700 underline font-medium" @click="edit(u)">{{ $t('staff.team.choose') }}</button>
        </li>
        <li v-if="!found.length" class="py-2 text-sm text-gray-600">{{ $t('admin.noUsers') }}</li>
      </ul>
    </section>

    <form v-if="target" ref="editor" tabindex="-1" class="bg-white border border-[#003366] rounded p-5 space-y-4" @submit.prevent="save">
      <h3 class="font-bold text-lg">{{ $t('staff.team.accessOf', { name: target.name }) }}</h3>
      <div class="grid sm:grid-cols-2 lg:grid-cols-3 gap-3" role="group" :aria-label="$t('staff.team.accessOf', { name: target.name })">
        <label v-for="key in ABILITIES" :key="key" class="flex items-start gap-3 p-4 border border-gray-200 rounded cursor-pointer has-[:disabled]:opacity-50">
          <input v-model="chosen" type="checkbox" :value="key" :disabled="leads(key) && !isOwner" class="mt-1 w-5 h-5 shrink-0">
          <span class="text-sm"><strong class="block">{{ $t(`staff.abilities.${key}.name`) }}</strong><span class="text-gray-600">{{ $t(`staff.abilities.${key}.can`) }}</span></span>
        </label>
      </div>
      <div class="flex gap-3">
        <button class="bg-[#003366] text-white px-4 py-2 rounded font-bold text-sm disabled:opacity-50" :disabled="saving">{{ $t('staff.team.save') }}</button>
        <button type="button" class="px-4 py-2 text-sm font-bold text-gray-700" @click="target = null">{{ $t('common.cancel') }}</button>
      </div>
    </form>

    <ul v-if="team" class="space-y-3">
      <li v-for="m in team" :key="m.id" class="bg-white border border-gray-200 rounded p-5 flex flex-wrap items-center gap-4">
        <div class="flex-1 min-w-[220px] text-sm space-y-1 break-words">
          <strong class="text-base">{{ m.name }}</strong> <span class="text-gray-600">{{ m.email }}</span>
          <p class="text-[#003366] font-medium">{{ abilityNames(m.abilities) }}</p>
          <p class="text-gray-600">{{ $t('staff.team.since', { date: new Date(m.since).toLocaleDateString(locale) }) }}</p>
        </div>
        <div class="flex flex-wrap gap-4 text-sm">
          <template v-if="can('staff', 'write') && m.id !== user?.id && (isOwner || !m.abilities.some(leads))">
            <button type="button" class="text-blue-700 underline" @click="edit(m)">{{ $t('staff.team.change') }}</button>
            <button type="button" class="text-red-700 underline" @click="revoke(m)">{{ $t('staff.team.revoke') }}</button>
          </template>
          <NuxtLink class="text-blue-700 underline" :to="historyOf(m)">{{ $t('staff.team.history', { n: m.changes }) }}</NuxtLink>
        </div>
      </li>
    </ul>
  </AdminPage>
</template>

<script setup>
const { t, locale } = useI18n()
const { api, user, can, isOwner, errorOf, abilityNames } = useStaff()
const team = ref(null), users = ref([]), target = ref(null), editor = ref(null)
const search = ref(''), chosen = ref([]), feedback = ref(''), saving = ref(false)
const leads = ability => ability === 'owner' || ability === 'admin'
const historyOf = m => ({ path: '/admin/historico', query: { actor: m.id } })
const found = computed(() => {
  const q = search.value.trim().toLowerCase()
  return users.value.filter(u => u.id !== user.value?.id && `${u.name} ${u.email}`.toLowerCase().includes(q)).slice(0, 10)
})
const load = async () => {
  try {
    [team.value, users.value] = await Promise.all([api('/team').then(r => r.items), api('/users')])
  } catch (e) { feedback.value = errorOf(e) }
}
const edit = async (p) => { target.value = p; chosen.value = [...p.abilities]; await nextTick(); editor.value?.focus() }
const set = async (p, abilities) => {
  saving.value = true
  feedback.value = ''
  try {
    await api(`/team/${p.id}`, { method: 'PUT', body: { abilities } })
    target.value = null
    search.value = ''
    feedback.value = t(abilities.length ? 'staff.team.saved' : 'staff.team.revoked', { name: p.name })
    await load()
    return true
  } catch (e) { feedback.value = errorOf(e) } finally { saving.value = false }
  return false
}
const save = () => chosen.value.length ? set(target.value, chosen.value) : revoke(target.value)
// Depois de tirar o acesso, oferece ir às alterações da pessoa para desfazê-las.
const revoke = async (p) => {
  if (!window.confirm(t('staff.team.confirmRevoke', { name: p.name }))) return
  const changes = team.value?.find(m => m.id === p.id)?.changes
  if (await set(p, []) && changes && window.confirm(t('staff.team.review', { name: p.name, n: changes }))) await navigateTo(historyOf(p))
}
</script>
