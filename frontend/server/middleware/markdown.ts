// Versões em Markdown das páginas, para agentes de IA (https://llmstxt.org): o endereço da página com .md no fim.
// Os relatórios vêm da API (server/utils/publicReports.ts); a ajuda, da própria página.
// Middleware, e não rota, porque o roteador do Nitro não casa "[id].md". Endereço fora da lista segue adiante (404).

const PAGES: Record<string, string> = {
  '/ajuda': 'Como usar',
}

export default defineEventHandler(async (event) => {
  if (event.method !== 'GET' && event.method !== 'HEAD') return
  const url = getRequestURL(event).pathname
  if (!url.endsWith('.md')) return
  const path = url.slice(0, -'.md'.length)
  if (Object.hasOwn(PAGES, path)) return sendMarkdown(event, await pageMarkdown(SITE, path === '/index' ? '/' : path, PAGES[path]!))

  if (!path.startsWith('/report/')) return
  const id = path.slice('/report/'.length)
  try {
    // Confere na lista antes: endereço inventado não ocupa o cache.
    const text = (await publicReports()).some((item) => item.id === id) && await reportMarkdown(id)
    if (text) return sendMarkdown(event, text)
    setResponseStatus(event, 404)
    setResponseHeaders(event, { 'content-type': 'text/plain; charset=utf-8', 'cache-control': 'no-store' })
    return `Página não encontrada. Índice do site: ${SITE}/llms.txt\n`
  } catch {
    // API fora e nada guardado ainda.
    setResponseStatus(event, 503)
    setResponseHeaders(event, { 'content-type': 'text/plain; charset=utf-8', 'cache-control': 'no-store', 'retry-after': 60 })
    return 'Conteúdo indisponível no momento. Tente de novo em instantes.\n'
  }
})
