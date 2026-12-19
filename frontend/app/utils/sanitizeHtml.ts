// Lightweight SSR-safe HTML sanitizer for defense-in-depth before v-html.
export function sanitizeHtml(input: string | null | undefined): string {
  if (!input) return ""
  return String(input)
    .replace(/<(script|iframe|object|embed|form|style|meta|link|base)\b[^>]*>[\s\S]*?<\/\1>/gi, "")
    .replace(/<(script|iframe|object|embed|form|style|meta|link|base)\b[^>]*\/?>/gi, "")
    .replace(/\son[a-z]+\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)/gi, "")
    .replace(/(href|src|action|formaction)\s*=\s*(["']?)\s*(?:javascript|vbscript|data:text\/html):/gi, "$1=$2#blocked:")
}
