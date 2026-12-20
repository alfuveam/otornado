<script setup>
// "Pular para o conteúdo": primeiro item do Tab, invisível até receber foco (estilo em assets/css/a11y.css).
// Leva o foco para #main, para o primeiro <main> ou, se a página não tiver, para o primeiro <h1>.
const props = defineProps({ lang: { type: String, default: 'pt' } });

const labels = {
  pt: 'Pular para o conteúdo',
  en: 'Skip to content',
  es: 'Saltar al contenido',
};

const nuxtApp = useNuxtApp();
const label = computed(() => {
  const code = String(nuxtApp.$i18n?.locale?.value ?? props.lang).slice(0, 2).toLowerCase();
  return labels[code] ?? labels.pt;
});

function skip(event) {
  const target =
    document.getElementById('main') ?? document.querySelector('main') ?? document.querySelector('h1');
  if (!(target instanceof HTMLElement)) return;
  event.preventDefault();
  if (!target.hasAttribute('tabindex')) target.setAttribute('tabindex', '-1');
  target.focus();
  target.scrollIntoView({ block: 'start' });
}
</script>

<template>
  <a class="skip-link" href="#main" @click="skip">{{ label }}</a>
</template>
