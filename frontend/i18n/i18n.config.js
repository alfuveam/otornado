// Opções do vue-i18n. As mensagens ficam em i18n/locales/*.js.
export default defineI18nConfig(() => ({
  legacy: false,
  fallbackLocale: 'pt-BR',
  // Alguns textos (ajuda) trazem <b> e <code> e são exibidos com v-html.
  warnHtmlMessage: false,
  strictMessage: false,
  missingWarn: false,
  fallbackWarn: false,
}))
