<template>
  <div class="max-w-6xl mx-auto space-y-6 text-gray-800">
    <header class="space-y-4">
      <div>
        <h2 class="text-2xl font-bold text-[#003366] uppercase tracking-wide">{{ title }}</h2>
        <p v-if="subtitle" class="text-sm text-gray-600 mt-1">{{ subtitle }}</p>
        <p v-if="user?.abilities?.length" class="text-sm text-gray-600 mt-1">{{ $t('staff.yours', { list: abilityNames(user.abilities) }) }}</p>
      </div>
      <nav v-if="links.length" class="flex flex-wrap gap-2" :aria-label="$t('admin.title')">
        <NuxtLink
          v-for="link in links" :key="link.to" :to="link.to" :aria-current="route.path === link.to ? 'page' : undefined"
          :class="[route.path === link.to ? 'bg-[#003366] text-white' : 'bg-white text-[#003366] hover:bg-gray-100', 'border border-[#003366] px-4 py-2 rounded font-medium text-sm']"
        >{{ link.label }}</NuxtLink>
      </nav>
    </header>
    <p v-if="!ready" role="status">{{ $t('results.checkingAccess') }}</p>
    <p v-else-if="!allowed" role="alert" class="bg-white border border-gray-200 rounded p-6">
      {{ $t('staff.denied') }} <NuxtLink to="/dashboard" class="text-blue-700 underline">{{ $t('nav.dashboard') }}</NuxtLink>
    </p>
    <slot v-else />
  </div>
</template>

<script setup>
// Moldura da administração: links que a pessoa pode abrir e aviso quando a página não é dela.
const props = defineProps({
  title: { type: String, required: true },
  subtitle: { type: String, default: '' },
  areas: { type: Array, required: true } // basta ler uma delas
})
const emit = defineEmits(['ready'])
const route = useRoute()
const { t } = useI18n()
const { user, can, fetchUser, abilityNames } = useStaff()
const ready = ref(false)
const allowed = computed(() => props.areas.some(area => can(area)))
const links = computed(() => [
  { to: '/admin', label: t('staff.nav.moderation'), show: can('users') || can('reports') },
  { to: '/admin/questionarios', label: t('staff.nav.surveys'), show: can('surveys') },
  { to: '/admin/equipe', label: t('staff.nav.team'), show: can('staff') },
  { to: '/admin/historico', label: t('staff.nav.history'), show: can('staff') }
].filter(link => link.show))
useHead({ title: () => `${props.title} | O tornado`, meta: [{ name: 'robots', content: 'noindex, nofollow' }] })
onMounted(async () => {
  await fetchUser()
  ready.value = true
  if (allowed.value) emit('ready')
})
</script>
