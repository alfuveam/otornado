<template>
  <div ref="root" class="relative" @keydown="onKeydown">
    <button
      ref="trigger"
      type="button"
      class="bg-[#003366] text-white border border-blue-400/40 rounded px-2 py-1 text-xs flex items-center gap-1.5 focus:outline-none focus:ring-2 focus:ring-yellow-500"
      aria-haspopup="listbox"
      :aria-expanded="open"
      :aria-label="label"
      @click="toggle"
    >
      <span>{{ current?.name || locale }}</span>
      <svg class="w-3 h-3 transition-transform" :class="open ? 'rotate-180' : ''" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"></path></svg>
    </button>

    <ul
      v-if="open"
      ref="list"
      role="listbox"
      :aria-label="label"
      class="absolute right-0 z-50 min-w-full bg-white text-slate-800 rounded shadow-lg border border-gray-200 py-1 text-sm"
      :class="dropUp ? 'bottom-full mb-1' : 'top-full mt-1'"
    >
      <li
        v-for="(l, i) in locales"
        :key="l.code"
        role="option"
        :aria-selected="l.code === locale"
        class="px-3 py-1.5 cursor-pointer whitespace-nowrap flex items-center gap-2"
        :class="i === active ? 'bg-blue-50 text-[#003366]' : ''"
        @mouseenter="active = i"
        @click="choose(l.code)"
      >
        <svg class="w-3.5 h-3.5 shrink-0" :class="l.code === locale ? 'text-[#003366]' : 'invisible'" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="3" d="M5 13l4 4L19 7"></path></svg>
        <span :class="l.code === locale ? 'font-bold' : ''">{{ l.name }}</span>
      </li>
    </ul>
  </div>
</template>

<script setup>
// Seletor de idioma com lista própria (o <select> nativo abre fora da página).
// Abre para cima quando não há espaço abaixo do botão na tela.
defineProps({ label: { type: String, default: '' } })

const { locale, locales, setLocale } = useI18n()
const root = ref(null)
const trigger = ref(null)
const open = ref(false)
const dropUp = ref(false)
const active = ref(0)

const current = computed(() => locales.value.find(l => l.code === locale.value))

function toggle() {
  open.value ? close() : show()
}

function show() {
  const rect = trigger.value.getBoundingClientRect()
  // Altura estimada da lista: ~32 px por idioma + margens.
  const needed = locales.value.length * 32 + 16
  const below = window.innerHeight - rect.bottom
  dropUp.value = below < needed && rect.top > below
  active.value = Math.max(0, locales.value.findIndex(l => l.code === locale.value))
  open.value = true
}

function close() {
  open.value = false
}

async function choose(code) {
  close()
  trigger.value?.focus()
  if (code !== locale.value) await setLocale(code)
}

function onKeydown(e) {
  if (!open.value) {
    if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(e.key)) { e.preventDefault(); show() }
    return
  }
  const n = locales.value.length
  if (e.key === 'Escape') { e.preventDefault(); close(); trigger.value?.focus() }
  else if (e.key === 'ArrowDown') { e.preventDefault(); active.value = (active.value + 1) % n }
  else if (e.key === 'ArrowUp') { e.preventDefault(); active.value = (active.value - 1 + n) % n }
  else if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); choose(locales.value[active.value].code) }
  else if (e.key === 'Tab') close()
}

function onOutside(e) {
  if (open.value && root.value && !root.value.contains(e.target)) close()
}

onMounted(() => document.addEventListener('pointerdown', onOutside))
onBeforeUnmount(() => document.removeEventListener('pointerdown', onOutside))
</script>
