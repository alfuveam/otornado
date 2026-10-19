// Widget do Cloudflare Turnstile (captcha) desenhado dentro de `el`. O token
// vai junto do login/cadastro e o backend confere com a Cloudflare.
// Chame no setup da página: monta e desmonta junto com ela.
export const useTurnstile = (el, onError) => {
  const config = useRuntimeConfig()
  const token = ref('')
  let widgetId = null

  // O token só vale uma vez: qualquer tentativa no backend o consome.
  const reset = () => {
    token.value = ''
    if (widgetId !== null) window.turnstile?.reset(widgetId)
  }

  const render = () => {
    if (!el.value) return
    widgetId = window.turnstile.render(el.value, {
      sitekey: config.public.turnstileSiteKey,
      language: 'pt-br',
      callback: (t) => { token.value = t },
      'expired-callback': () => { token.value = '' },
      'error-callback': () => {
        token.value = ''
        onError('Não foi possível carregar a verificação de segurança. Recarregue a página.')
      }
    })
  }

  onMounted(() => {
    if (!config.public.turnstileSiteKey) {
      onError('Acesso por e-mail indisponível no momento.')
      return
    }
    if (window.turnstile) return render()
    const script = document.createElement('script')
    script.src = 'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit'
    script.async = true
    script.defer = true
    script.onload = render
    document.head.appendChild(script)
  })

  onBeforeUnmount(() => {
    if (widgetId !== null) window.turnstile?.remove(widgetId)
  })

  return { token, reset }
}
