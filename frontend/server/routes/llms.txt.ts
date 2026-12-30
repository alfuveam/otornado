// /llms.txt (https://llmstxt.org): resumo do site para agentes de IA, com os relatórios públicos (server/utils/publicReports.ts).
export default defineEventHandler(async (event) => {
  const list = await publicReports().catch(() => null)
  setResponseHeaders(event, {
    'content-type': 'text/plain; charset=utf-8',
    'cache-control': list ? 'public, max-age=300' : 'no-store',
  })
  const items = (list || []).map((item) => `- [${item.title}](${SITE}/report/${encodeURIComponent(item.id)}.md): ${item.lastmod.slice(0, 10)}`)
  return `# O tornado

> Plataforma brasileira para escrever, padronizar e publicar relatórios de levantamento de danos após tornados, com apoio de inteligência artificial.

- Origem: trabalho de conclusão da Especialização em Gestão de Riscos e Desastres do IFSC, Câmpus Gaspar (2026).
- Referência: Storm Data Preparation (NWSI 10-1605) e Public Information Statement, do National Weather Service dos Estados Unidos.
- Leitura: os relatórios públicos podem ser lidos sem conta. Para escrever, é preciso entrar.
- IA: cada pessoa usa a própria chave de API (Google Gemini, Anthropic Claude ou OpenAI).
- Os relatórios são escritos pelos usuários da plataforma.

## Páginas

- [Como usar](${SITE}/ajuda.md): da criação da conta ao relatório publicado
${items.length ? `\n## Relatórios públicos\n\n${items.join('\n')}\n` : ''}
## Optional

- [Código-fonte](https://github.com/alfuveam/otornado)
`
})
