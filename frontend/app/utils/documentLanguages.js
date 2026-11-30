// Idiomas em que um documento/modelo pode ser escrito. Os códigos são os
// mesmos dos idiomas da interface (i18n/locales) e do backend.
export const DOCUMENT_LANGUAGES = [
  { code: 'pt-BR', key: 'ptBR', short: 'PT' },
  { code: 'en', key: 'en', short: 'EN' },
  { code: 'es', key: 'es', short: 'ES' }
]

export const DEFAULT_DOCUMENT_LANGUAGE = 'pt-BR'

// Documentos anteriores ao campo de idioma foram escritos em português.
export const normalizeDocumentLanguage = (code) =>
  DOCUMENT_LANGUAGES.some(l => l.code === code) ? code : DEFAULT_DOCUMENT_LANGUAGE

export const documentLanguageInfo = (code) =>
  DOCUMENT_LANGUAGES.find(l => l.code === normalizeDocumentLanguage(code))

// --- Versões por idioma de um relatório ou modelo ---
// As páginas trazem o idioma da versão (as antigas, sem idioma, são do idioma
// principal) e translations guarda título/descrição das outras versões.

// Idiomas com versão, o principal primeiro.
export const documentVersionLanguages = (doc) => {
  const main = normalizeDocumentLanguage(doc?.language)
  const found = new Set([main])
  for (const page of doc?.pages || []) found.add(normalizeDocumentLanguage(page.language || main))
  return DOCUMENT_LANGUAGES.map(l => l.code).filter(code => found.has(code)).sort((a, b) => (a === main ? -1 : b === main ? 1 : 0))
}

// Idioma a exibir: o preferido (normalmente o da interface) se houver versão
// nele, senão o principal.
export const pickDocumentLanguage = (doc, preferred) => {
  const versions = documentVersionLanguages(doc)
  const want = normalizeDocumentLanguage(preferred)
  return versions.includes(want) ? want : versions[0]
}

// Título, descrição e páginas da versão em `lang`.
export const documentVersion = (doc, lang) => {
  const main = normalizeDocumentLanguage(doc?.language)
  const code = normalizeDocumentLanguage(lang)
  const text = code === main ? { title: doc?.title, description: doc?.description } : (doc?.translations?.[code] || {})
  return {
    language: code,
    title: text.title || doc?.title || '',
    description: text.description || (code === main ? '' : doc?.description) || '',
    pages: (doc?.pages || []).filter(p => normalizeDocumentLanguage(p.language || main) === code)
  }
}
