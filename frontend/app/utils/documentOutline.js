// Keep the outline derived from saved HTML so edits, undo and pagination stay in sync.
export function getDocumentOutline(pages, query = '') {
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
        title: heading.textContent.trim() || 'Sem título',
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

  const search = query.trim().toLocaleLowerCase('pt-BR')
  if (!search) return sections
  return sections.flatMap(section => {
    if (section.title.toLocaleLowerCase('pt-BR').includes(search)) return [section]
    const subSections = section.subSections.filter(sub => sub.title.toLocaleLowerCase('pt-BR').includes(search))
    return subSections.length ? [{ ...section, subSections }] : []
  })
}
