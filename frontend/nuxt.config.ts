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
  srcDir: 'app/',
  serverDir: 'server/',
  devtools: { enabled: false },
  runtimeConfig: {
    apiBaseUrl: process.env.NUXT_API_BASE_URL || 'http://backend:8101/api',
    public: {
      apiBaseUrl: process.env.NUXT_PUBLIC_API_BASE_URL || 'http://localhost:8101/api',
      googleClientId: process.env.NUXT_PUBLIC_GOOGLE_CLIENT_ID || ''
    }
  },
  modules: [
    '@nuxtjs/tailwindcss'
  ],
  css: ['~/assets/css/main.css'],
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
