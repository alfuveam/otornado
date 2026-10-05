import type { CapacitorConfig } from '@capacitor/cli'

// App Android/iOS: empacota o build estático do Nuxt (npm run build:mobile).
// Dentro do app a origem é https://localhost (Android) / capacitor://localhost
// (iOS): o backend precisa dessas duas em CORS_ALLOWED_ORIGINS.
const config: CapacitorConfig = {
  appId: 'com.otornado.app',
  appName: 'O tornado',
  webDir: '.output-mobile/public',
  plugins: {
    // O token de login fica no cookie auth_token (useCookie). O WKWebView do
    // iOS não guarda cookie na origem capacitor://; isto leva document.cookie
    // para o armazenamento nativo.
    CapacitorCookies: { enabled: true },
    // Só o Google entra no APK/IPA.
    SocialLogin: {
      providers: { google: true, facebook: false, apple: false, twitter: false },
    },
  },
}

export default config
