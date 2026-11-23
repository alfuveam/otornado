// Recursos que mudam quando o site roda dentro do app Android/iOS (Capacitor).
// Os plugins nativos são importados sob demanda: no site eles nem carregam.
export const useNativeApp = () => {
  const config = useRuntimeConfig()
  const { $i18n } = useNuxtApp()

  // window.Capacitor só existe no app (a ponte nativa injeta). No SSR é false.
  const isNative = import.meta.client && !!window.Capacitor?.isNativePlatform?.()

  // Login com a tela nativa de contas do sistema: o botão web do Google (GIS)
  // não funciona dentro de WebView. Devolve o ID token, ou null se cancelado.
  const getGoogleIdToken = async () => {
    const { SocialLogin } = await import('@capgo/capacitor-social-login')
    await SocialLogin.initialize({
      google: {
        webClientId: config.public.googleClientId,
        iOSClientId: config.public.googleIosClientId || undefined,
        // aud = Client ID Web também no iPhone; o backend aceita os dois.
        iOSServerClientId: config.public.googleClientId,
        mode: 'online'
      }
    })
    try {
      const res = await SocialLogin.login({ provider: 'google', options: {} })
      return res.result?.idToken || null
    } catch (e) {
      if (/cancel/i.test(String(e?.message || e)) || e?.code === 'USER_CANCELLED') return null
      throw e
    }
  }

  // O WebView do Android não exibe PDF nem baixa blob: grava o arquivo no
  // cache do app e abre o menu de compartilhar (salvar, Drive, leitor de PDF…).
  const sharePdf = async (blob, fileName) => {
    const [{ Filesystem, Directory }, { Share }] = await Promise.all([
      import('@capacitor/filesystem'),
      import('@capacitor/share')
    ])
    const data = await new Promise((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => resolve(String(reader.result).split(',')[1])
      reader.onerror = () => reject(reader.error)
      reader.readAsDataURL(blob)
    })
    const { uri } = await Filesystem.writeFile({ path: fileName, data, directory: Directory.Cache })
    await Share.share({ title: fileName, url: uri, dialogTitle: $i18n.t('native.sharePdf') })
  }

  // window.print() não faz nada em WebView: abre a página no navegador do
  // sistema (o Capacitor manda links externos para ele), onde imprimir funciona.
  const openInBrowser = (path) => {
    window.open(`${config.public.siteUrl}${path}`, '_blank')
  }

  return { isNative, getGoogleIdToken, sharePdf, openInBrowser }
}
