import sanitize from "sanitize-html"

// HTML escrito por usuários (relatórios), limpo antes de todo v-html.
// Só passa o que está nas listas abaixo; o resto (scripts, on*, iframes, formulários) é removido.
// Roda igual no servidor e no navegador.
const size = /^\d+(\.\d+)?(px|pt|em|rem|%|mm|cm)?$/
const color = /^(#[0-9a-f]{3,8}|[a-z]+|(rgb|hsl)a?\([\d\s.,%/]+\))$/i
const box = /^(\d+(\.\d+)?(px|pt|em|rem|%)?|auto)(\s+(\d+(\.\d+)?(px|pt|em|rem|%)?|auto)){0,3}$/
const border = /^[\w\s.#(),%-]{1,60}$/

const options: sanitize.IOptions = {
  allowedTags: sanitize.defaults.allowedTags.concat(["img", "del", "ins", "font"]),
  allowedAttributes: {
    "*": ["style", "title", "align", "dir", "lang"],
    a: ["href", "target", "rel"],
    img: ["src", "alt", "width", "height"],
    font: ["color", "size", "face"],
    ol: ["start", "type"],
    li: ["value"],
    table: ["border", "cellpadding", "cellspacing", "width"],
    col: ["span", "width"],
    td: ["colspan", "rowspan", "width"],
    th: ["colspan", "rowspan", "width", "scope"],
  },
  allowedStyles: {
    "*": {
      color: [color],
      "background-color": [color],
      "font-size": [size, /^(xx?-|xxx-)?(small|large)$|^medium$/],
      "font-family": [/^[\w\s,"'-]{1,120}$/],
      "font-weight": [/^(bold|normal|[1-9]00)$/],
      "font-style": [/^(italic|normal)$/],
      "text-align": [/^(left|right|center|justify)$/],
      "text-decoration": [/^[a-z\s-]{1,40}$/],
      "line-height": [size, /^normal$/],
      "vertical-align": [/^[a-z-]{1,12}$/],
      "list-style-type": [/^[a-z-]{1,24}$/],
      float: [/^(left|right|none)$/],
      display: [/^(block|inline|inline-block)$/],
      width: [size, /^auto$/],
      height: [size, /^auto$/],
      margin: [box],
      "margin-left": [box],
      "margin-right": [box],
      padding: [box],
      "padding-left": [box],
      border: [border],
      "border-width": [box],
      "border-style": [/^[a-z\s]{1,40}$/],
      "border-color": [color],
      "border-collapse": [/^(collapse|separate)$/],
    },
  },
  allowedSchemes: ["http", "https", "mailto", "tel"],
  allowedSchemesByTag: { img: ["http", "https", "data"] },
  transformTags: {
    a: (tagName, attribs) => {
      if (attribs.target === "_blank") attribs.rel = "noopener noreferrer"
      return { tagName, attribs }
    },
  },
}

export function sanitizeHtml(input: string | null | undefined): string {
  return input ? sanitize(String(input), options) : ""
}
