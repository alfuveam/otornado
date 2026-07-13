export default defineEventHandler(async (event) => {
  const query = getQuery(event)
  const targetUrl = query.url

  if (!targetUrl) {
    throw createError({ statusCode: 400, message: 'URL is required' })
  }

  try {
    const response = await fetch(targetUrl)
    const arrayBuffer = await response.arrayBuffer()
    const contentType = response.headers.get('content-type')

    setResponseHeader(event, 'Content-Type', contentType)
    setResponseHeader(event, 'Access-Control-Allow-Origin', '*')
    setResponseHeader(event, 'Cache-Control', 'public, max-age=31536000')

    return Buffer.from(arrayBuffer)
  } catch (err) {
    throw createError({ statusCode: 500, message: 'Failed to proxy image' })
  }
})
