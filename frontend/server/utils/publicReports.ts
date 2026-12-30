// Relatórios públicos para o sitemap.xml, o /llms.txt e as versões .md. A API devolve cada relatório inteiro (megabytes); aqui fica só o necessário.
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

type Page = { title?: string, sectionTitle?: string, subSectionTitle?: string, language?: string, content?: string }
type Report = { title?: string, description?: string, publishText?: string, isPublic?: boolean, isBlocked?: boolean, language?: string, pages?: Page[] | null, updatedAt: string }

// Um relatório em Markdown, no idioma principal dele, sem as imagens e sem o nome de quem escreveu.
// Sem token, a API só entrega o que é público. Aqui o cache não responde depois de vencido (swr: false):
// um relatório ocultado pelo autor sai em até 5 minutos. '' = não existe ou não é público.
export const reportMarkdown = defineCachedFunction(async (id: string): Promise<string> => {
  const report = await $fetch<Report>(`${useRuntimeConfig().apiBaseUrl}/reports/${id}`, { timeout: 10000, retry: 0 })
    .catch((error) => { if ([400, 401, 403, 404].includes(error?.statusCode)) return null; throw error })
  if (!report?.isPublic || report.isBlocked) return ''
  const main = report.language || 'pt-BR'
  const toText = (html?: string) => htmlToMarkdown(html, { siteUrl: SITE, heading: (level) => Math.min(6, level + 2) })
  const blocks: string[] = []
  let last = ''
  for (const page of (report.pages || []).filter((item) => (item.language || main) === main)) {
    // Uma seção ocupa várias páginas do documento; o título aparece uma vez.
    const title = [...new Set([page.sectionTitle, page.subSectionTitle, page.title].map(oneLine).filter(Boolean))].join(' › ')
    if (title && title !== last) blocks.push(`## ${title}`)
    last = title
    blocks.push(toText(page.content))
  }
  if (!blocks.length) blocks.push(toText(report.publishText || report.description))
  return `# ${oneLine(report.title || 'Sem título')}\n\nPágina: ${SITE}/report/${id}\nAtualizado em: ${new Date(report.updatedAt).toISOString().slice(0, 10)}\n\n${blocks.filter(Boolean).join('\n\n')}\n`
}, { name: 'reportMarkdown', getKey: (id: string) => id, maxAge: 5 * 60, swr: false })
