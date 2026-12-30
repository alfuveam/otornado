// HTML em Markdown, para as versões .md lidas por agentes de IA (server/middleware/markdown.ts).
// Cobre só as tags que esses textos usam; o resto perde a tag e mantém o texto.

const ENTITIES: Record<string, string> = {
  nbsp: ' ', lt: '<', gt: '>', quot: '"', apos: "'", amp: '&',
};

function decodeEntities(text: string): string {
  return text.replace(/&(?:#(\d+)|#x([\da-f]+)|([a-z]+));/gi, (raw, dec, hex, name) => {
    if (name) return ENTITIES[name.toLowerCase()] ?? raw;
    const code = dec ? Number(dec) : parseInt(hex, 16);
    // Quebra de linha escrita como entidade não pode abrir um título ou uma lista no texto.
    if (code < 32) return ' ';
    return code <= 0x10ffff ? String.fromCodePoint(code) : raw;
  });
}

// Barras que sobram no fim da linha de tabela. Laço, e não regex: com regex, uma linha cheia de barras travava o servidor.
function dropLastBars(line: string): string {
  let end = line.length;
  while (end > 0 && (line[end - 1] === '|' || line[end - 1] === ' ')) end--;
  return line.slice(0, end);
}

// Cada nível refaz o texto de dentro: sem teto, milhares de <a> sem fechar travavam o servidor.
const MAX_DEPTH = 32;

interface Options {
  /** Base dos links relativos (/footer/faq vira https://site/footer/faq). */
  siteUrl?: string;
  /** Nível do título em Markdown para cada <h1>..<h6>. */
  heading?: (level: number) => number;
}

const BLOCK = new Set(['p', 'div', 'ul', 'ol', 'section', 'table', 'tr', 'blockquote',
  'article', 'header', 'footer', 'figure', 'figcaption', 'details', 'summary', 'dl', 'dt', 'dd', 'pre']);
const TAG = /^\/?([a-z][a-z0-9-]*)/i;
const HREF = /\shref=(?:"([^"]*)"|'([^']*)')/i;

// Uma passada só, com pilha, e não uma regex por tag: o texto vem de qualquer conta, e com regex
// uma descrição cheia de "<a href>" sem fechar parava o servidor inteiro enquanto era convertida.
export function htmlToMarkdown(html?: string | null, { siteUrl = '', heading = (n) => n }: Options = {}): string {
  if (!html) return '';
  // Cada nível da pilha é uma tag aberta com o texto dela; o primeiro é o documento.
  const stack = [{ tag: '', href: '', text: '' }];
  const open: Record<string, number> = {};
  const add = (text: string) => { stack[stack.length - 1]!.text += text; };
  const lineBreak = (text: string) => add(open.li || open.a || open.h ? ' ' : text);

  const close = () => {
    const { tag, href, text } = stack.pop()!;
    open[tag]!--;
    const label = text.trim();
    if (!label) return add(text);
    if (tag === 'a') return add(/^(https?:|mailto:|\/(?!\/))/i.test(href) ? `[${label}](${href.startsWith('/') ? siteUrl + href : href})` : text);
    // Os espaços da borda ficam fora dos asteriscos: "** texto**" não vira negrito.
    if (tag === 'b') return add(open.h || open.a ? text : `${/^\s/.test(text) ? ' ' : ''}**${label}**${/\s$/.test(text) ? ' ' : ''}`);
    if (tag === 'h') return add(open.li || open.a ? text : `\n\n${'#'.repeat(heading(Number(href)))} ${label}\n\n`);
    add(open.li ? text : `\n- ${label}`);
  };

  let at = 0;
  while (at < html.length) {
    const start = html.indexOf('<', at);
    add(html.slice(at, start < 0 ? undefined : start).replace(/\s+/g, ' '));
    if (start < 0) break;
    const comment = html.startsWith('<!--', start);
    const end = html.indexOf(comment ? '-->' : '>', start);
    if (end < 0) break;
    at = end + (comment ? 3 : 1);
    const raw = html.slice(start + 1, end);
    const name = comment ? '' : (TAG.exec(raw)?.[1] || '').toLowerCase();
    if (!name) continue;
    const closing = raw[0] === '/';

    if ((name === 'script' || name === 'style') && !closing) {
      const rest = new RegExp(`</${name}`, 'gi');
      rest.lastIndex = at;
      at = rest.exec(html) ? html.indexOf('>', rest.lastIndex) + 1 : 0;
      if (!at) break;
      continue;
    }
    // Células na mesma linha, separadas: "Tempo: | 10h".
    if (name === 'td' || name === 'th') { if (closing) add(' | '); continue; }
    if (name === 'br') { lineBreak('\n'); continue; }
    if (BLOCK.has(name)) { lineBreak('\n\n'); continue; }

    const level = /^h([1-6])$/.exec(name)?.[1];
    const tag = level ? 'h' : name === 'strong' ? 'b' : name;
    if (tag !== 'a' && tag !== 'b' && tag !== 'h' && tag !== 'li') continue;
    if (closing) {
      // Fecha também o que ficou aberto dentro; fechamento sem abertura é ignorado.
      if (!open[tag]) continue;
      while (stack[stack.length - 1]!.tag !== tag) close();
      close();
    } else if (stack.length < MAX_DEPTH) {
      open[tag] = (open[tag] || 0) + 1;
      const href = tag === 'a' ? HREF.exec(raw) : null;
      stack.push({ tag, href: level || href?.[1] || href?.[2] || '', text: '' });
    }
  }
  while (stack.length > 1) close();

  return decodeEntities(stack[0]!.text)
    .split('\n')
    .map((line) => line.replace(/\s+/g, ' ').trim()).map(dropLastBars)
    .join('\n')
    .replace(/\n{3,}/g, '\n\n')
    .trim();
}
