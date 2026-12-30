import { createHash } from 'node:crypto'
import type { H3Event } from 'h3'

// Páginas de texto fixo: o Markdown sai do próprio HTML do site, montado aqui dentro, e assim não
// há segunda cópia do texto para manter. Só muda com um deploy, então fica guardado sem prazo.
const pages = new Map<string, Promise<string>>()

// Fora do texto: o que só serve para clicar, preencher ou enfeitar.
const NOISE = /<(script|style|svg|form|nav|aside|template|select)\b[\s\S]*?<\/\1>/gi
// Botão só com ação sai; o que envolve um título, ou está dentro de um, é conteúdo.
const dropButtons = (html: string) => html.replace(/(<h[1-6]\b[^>]*>\s*)?<button\b[\s\S]*?<\/button>/gi, (button) => (/<h[1-6]\b/i.test(button) ? button : ' '))
// O Vue cola os elementos vizinhos ("<span>A</span><span>B</span>"); aqui viram palavras separadas.
const GLUED = /(<\/(?:span|a|b|strong|small|em|i|label|time)>)(?=<(?:span|a|b|strong|small|em|i|label|time)\b)/gi

export function pageMarkdown(site: string, path: string, title: string): Promise<string> {
  let ready = pages.get(path)
  if (!ready) {
    ready = (async () => {
      const response = await useNitroApp().localFetch(path, { headers: { 'accept-language': 'pt-BR' } })
      if (!response.ok) throw new Error(`${path}: ${response.status}`)
      const html = (await response.text()).replace(/<!--[\s\S]*?-->/g, '')
      const content = /<main\b[^>]*>([\s\S]*)<\/main>/.exec(html)?.[1]
      if (!content) throw new Error(`${path}: conteúdo não encontrado`)
      const text = htmlToMarkdown(dropButtons(content.replace(NOISE, ' ')).replace(GLUED, '$1 '), { siteUrl: site, heading: (level) => Math.max(2, level) })
      return `# ${title}\n\nPágina: ${site}${path}\n\n${text}\n`
    })()
    pages.set(path, ready)
    // Falha não fica guardada: o próximo pedido tenta de novo.
    ready.catch(() => pages.delete(path))
  }
  return ready
}

export function sendMarkdown(event: H3Event, body: string) {
  const etag = `"${createHash('sha1').update(body).digest('base64url')}"`
  setResponseHeaders(event, {
    'content-type': 'text/markdown; charset=utf-8',
    'cache-control': 'public, max-age=300',
    'x-content-type-options': 'nosniff',
    // Cópia para agentes: quem deve aparecer na busca é a página.
    'x-robots-tag': 'noindex',
    link: '</llms.txt>; rel="describedby"',
    etag,
  })
  // A Cloudflare pode devolver o ETag como fraco (W/"...").
  const known = (getRequestHeader(event, 'if-none-match') || '').split(',').map((value) => value.trim().replace(/^W\//, ''))
  if (known.includes(etag)) {
    setResponseStatus(event, 304)
    return ''
  }
  return body
}
