// Relatórios públicos para o sitemap.xml e o /llms.txt. A API devolve cada relatório inteiro (megabytes); aqui fica só o necessário.
export const SITE = 'https://otornado.com'

type Item = { id: string, title: string, lastmod: string }

// Em uma linha e sem colchetes, que quebrariam o link em Markdown.
const oneLine = (value: unknown) => String(value || '').replace(/\[/g, '(').replace(/\]/g, ')').replace(/\s+/g, ' ').trim()

// Guardado em memória por 10 minutos. Vencido o prazo, responde com o que tem e atualiza por trás (swr);
// se a API estiver fora, continua valendo a última lista.
export const publicReports = defineCachedFunction(async (): Promise<Item[]> => {
  const list = await $fetch<{ id: string, title?: string, updatedAt: string }[]>(`${useRuntimeConfig().apiBaseUrl}/reports/public`, { timeout: 10000, retry: 0 })
  if (!Array.isArray(list)) throw new Error('publicReports: resposta inesperada da API')
  return list.map((item) => ({ id: String(item.id), title: oneLine(item.title || 'Sem título'), lastmod: new Date(item.updatedAt).toISOString() }))
}, { name: 'publicReports', getKey: () => 'all', maxAge: 10 * 60, swr: true })
