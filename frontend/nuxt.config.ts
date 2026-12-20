// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  app: {
    head: {
      title: 'O tornado',
      meta: [
        { name: 'description', content: 'O tornado' }
      ]
    }
  },
  // Build do app Android/iOS (Capacitor): SPA estática, sem servidor Node,
  // em pastas próprias para não brigar com o .nuxt do container de dev.
  // O site continua com SSR. Ver "npm run build:mobile".
  ssr: process.env.NUXT_MOBILE !== '1',
  ...(process.env.NUXT_MOBILE === '1' && {
    buildDir: '.nuxt-mobile',
    nitro: { output: { dir: '.output-mobile' } },
  }),
  srcDir: 'app/',
  serverDir: 'server/',
  devtools: { enabled: false },
  runtimeConfig: {
    apiBaseUrl: process.env.NUXT_API_BASE_URL || 'http://backend:8201/v1',
    public: {
      apiBaseUrl: process.env.NUXT_PUBLIC_API_BASE_URL || 'http://localhost:8201/v1',
      googleClientId: process.env.NUXT_PUBLIC_GOOGLE_CLIENT_ID || '',
      // Só o app usa: Client ID iOS do Google (o Android usa o Web acima).
      googleIosClientId: process.env.NUXT_PUBLIC_GOOGLE_IOS_CLIENT_ID || '',
      // Site key do Cloudflare Turnstile (captcha do login e cadastro por e-mail).
      turnstileSiteKey: process.env.NUXT_PUBLIC_TURNSTILE_SITE_KEY || '',
      // Origem das rotas do servidor Nuxt (server/api/*). Vazio = mesma
      // origem; o app não tem servidor e aponta para o site.
      siteUrl: process.env.NUXT_PUBLIC_SITE_URL || ''
    }
  },
  modules: [
    '@nuxtjs/tailwindcss',
    '@nuxtjs/i18n'
  ],
  i18n: {
    // Sem prefixo na URL: as rotas continuam iguais (o app Capacitor também).
    strategy: 'no_prefix',
    // Só para o módulo montar URLs absolutas (evita o aviso de baseUrl).
    baseUrl: process.env.NUXT_PUBLIC_SITE_URL || 'https://otornado.com',
    defaultLocale: 'pt-BR',
    // Os textos da ajuda têm <b> e <code> (exibidos com v-html).
    compilation: { strictMessage: false },
    locales: [
      { code: 'pt-BR', language: 'pt-BR', name: 'Português', file: 'pt-BR.js' },
      { code: 'en', language: 'en-US', name: 'English', file: 'en.js' },
      { code: 'es', language: 'es-ES', name: 'Español', file: 'es.js' }
    ],
    // Na primeira visita usa o idioma do navegador (Accept-Language no SSR,
    // navigator.languages no app) e guarda a escolha num cookie; a troca
    // manual no rodapé sobrescreve o cookie.
    detectBrowserLanguage: {
      useCookie: true,
      cookieKey: 'otornado_lang',
      cookieMaxAge: 365,
      redirectOn: 'all',
      alwaysRedirect: false,
      fallbackLocale: 'pt-BR'
    }
  },
  css: ['~/assets/css/main.css', '~/assets/css/a11y.css'],
  compatibilityDate: '2024-04-03',
  vite: {
    server: {
      allowedHosts: [
        'otornado.com',
        'otornado.test',
        'otornado.com.br'
      ]
    }
  }
})
