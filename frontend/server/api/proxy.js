import { lookup } from 'node:dns/promises'
import net from 'node:net'

// Proxy de imagens para o html2canvas (CORS) na geração do PDF.
// Só aceita imagens de endereços públicos: sem isso o servidor buscaria
// qualquer URL, inclusive a rede interna do Docker (http://backend:8201 etc).

const MAX_BYTES = 10 * 1024 * 1024
const MAX_REDIRECTS = 3
const TIMEOUT_MS = 10000

const isPrivateAddress = (address) => {
  if (net.isIPv4(address)) {
    const [a, b] = address.split('.').map(Number)
    return a === 0 || a === 10 || a === 127 ||
      (a === 100 && b >= 64 && b <= 127) ||
      (a === 169 && b === 254) ||
      (a === 172 && b >= 16 && b <= 31) ||
      (a === 192 && b === 168) ||
      a >= 224
  }
  const v6 = address.toLowerCase()
  if (v6.startsWith('::ffff:')) return isPrivateAddress(v6.slice(7))
  return v6 === '::' || v6 === '::1' ||
    v6.startsWith('fc') || v6.startsWith('fd') || v6.startsWith('fe80')
}

const assertPublicUrl = async (raw) => {
  let url
  try {
    url = new URL(raw)
  } catch {
    throw createError({ statusCode: 400, message: 'Invalid URL' })
  }
  if (url.protocol !== 'http:' && url.protocol !== 'https:') {
    throw createError({ statusCode: 400, message: 'Invalid URL' })
  }
  const addresses = await lookup(url.hostname, { all: true }).catch(() => [])
  if (addresses.length === 0 || addresses.some(a => isPrivateAddress(a.address))) {
    throw createError({ statusCode: 400, message: 'URL not allowed' })
  }
  return url
}

export default defineEventHandler(async (event) => {
  const query = getQuery(event)
  const targetUrl = query.url

  if (!targetUrl || typeof targetUrl !== 'string') {
    throw createError({ statusCode: 400, message: 'URL is required' })
  }

  let url = await assertPublicUrl(targetUrl)
  let response

  // Redirects seguidos à mão para revalidar cada destino.
  for (let hop = 0; ; hop++) {
    try {
      response = await fetch(url, { redirect: 'manual', signal: AbortSignal.timeout(TIMEOUT_MS) })
    } catch (err) {
      throw createError({ statusCode: 502, message: 'Failed to proxy image' })
    }
    const location = response.headers.get('location')
    if (response.status < 300 || response.status >= 400 || !location) break
    if (hop >= MAX_REDIRECTS) {
      throw createError({ statusCode: 502, message: 'Too many redirects' })
    }
    url = await assertPublicUrl(new URL(location, url).toString())
  }

  const contentType = response.headers.get('content-type') || ''
  // SVG servido pelo nosso domínio executaria script se aberto direto.
  if (!response.ok || !contentType.startsWith('image/') || contentType.includes('svg')) {
    throw createError({ statusCode: 415, message: 'Not an image' })
  }
  if (Number(response.headers.get('content-length') || 0) > MAX_BYTES) {
    throw createError({ statusCode: 413, message: 'Image too large' })
  }

  const arrayBuffer = await response.arrayBuffer()
  if (arrayBuffer.byteLength > MAX_BYTES) {
    throw createError({ statusCode: 413, message: 'Image too large' })
  }

  setResponseHeader(event, 'Content-Type', contentType)
  setResponseHeader(event, 'Access-Control-Allow-Origin', '*')
  setResponseHeader(event, 'Cache-Control', 'public, max-age=86400')
  setResponseHeader(event, 'Content-Security-Policy', "default-src 'none'; sandbox")
  setResponseHeader(event, 'X-Content-Type-Options', 'nosniff')

  return Buffer.from(arrayBuffer)
})
