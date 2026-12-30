// sitemap.xml: páginas públicas fixas e os relatórios públicos (server/utils/publicReports.ts).
const PATHS = ['/', '/ajuda']

const entry = (path: string, lastmod?: string) =>
  `  <url><loc>${SITE}${path}</loc>${lastmod ? `<lastmod>${lastmod}</lastmod>` : ''}</url>`

export default defineEventHandler(async (event) => {
  const list = await publicReports().catch(() => null)
  setResponseHeaders(event, {
    'content-type': 'application/xml; charset=utf-8',
    // Sem a API saem só as páginas fixas: resposta incompleta, que ninguém deve guardar.
    'cache-control': list ? 'public, max-age=300' : 'no-store',
  })
  const urls = [
    ...PATHS.map((path) => entry(path)),
    ...(list || []).map((item) => entry(`/report/${encodeURIComponent(item.id)}`, item.lastmod)),
  ]
  return `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls.join('\n')}\n</urlset>\n`
})
