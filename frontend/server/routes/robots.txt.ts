// Rota, e não arquivo em public/: com srcDir "app/", o Nuxt não serve a pasta frontend/public.
export default defineEventHandler((event) => {
  setResponseHeader(event, 'content-type', 'text/plain; charset=utf-8')
  return `User-agent: *
Disallow: /admin
Disallow: /dashboard
Disallow: /editor/
Disallow: /auth/
Disallow: /api/

Sitemap: ${SITE}/sitemap.xml
`
})
