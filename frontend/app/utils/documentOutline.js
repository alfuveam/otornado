// Keep the outline derived from saved HTML so edits, undo and pagination stay in sync.
// `untitled` é o texto usado para cabeçalhos vazios, já traduzido por quem chama.
export function getDocumentOutline(pages, query = '', { locale = 'pt-BR', untitled = 'Sem título' } = {}) {
  if (typeof DOMParser === 'undefined') return []
  const sections = []
  let currentSection = null
  const parser = new DOMParser()

  for (const [index, page] of (pages || []).entries()) {
    const pageIndex = page.originalIndex ?? index
    const document = parser.parseFromString(page.content || '', 'text/html')
    const headings = document.querySelectorAll('h1, h2')
    headings.forEach((heading, headingIndex) => {
      const entry = {
        key: `${pageIndex}-${headingIndex}`,
        pageIndex,
        headingIndex,
        level: heading.tagName.toLowerCase(),
        title: heading.textContent.trim() || untitled,
        subSections: [],
      }
      if (entry.level === 'h1') {
        sections.push(entry)
        currentSection = entry
      } else if (currentSection) {
        currentSection.subSections.push(entry)
      } else {
        // A document may start with H2; keep it navigable without inventing H1.
        sections.push(entry)
      }
    })
  }

  const search = query.trim().toLocaleLowerCase(locale)
  if (!search) return sections
  return sections.flatMap(section => {
    if (section.title.toLocaleLowerCase(locale).includes(search)) return [section]
    const subSections = section.subSections.filter(sub => sub.title.toLocaleLowerCase(locale).includes(search))
    return subSections.length ? [{ ...section, subSections }] : []
  })
}
