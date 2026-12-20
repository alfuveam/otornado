<template>
  <SkipLink />
  <Html :lang="head.htmlAttrs?.lang" :dir="head.htmlAttrs?.dir">
    <Head>
      <Title>{{ $t('app.name') }}</Title>
      <Meta name="description" :content="$t('app.description')" />
    </Head>
    <NuxtLayout>
      <NuxtPage />
    </NuxtLayout>
  </Html>
</template>

<script setup>
// <html lang> acompanha o idioma escolhido. Sem tags hreflang/og:locale: todos
// os idiomas usam a mesma URL (estratégia no_prefix).
const head = useLocaleHead({ seo: false })
</script>
