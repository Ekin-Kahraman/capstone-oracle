export async function POST(request: Request) {
  if (process.env.VERCEL_ENV !== 'production' || process.env.ENABLE_SUBMISSIONS !== 'true') {
    return new Response(null, { status: 403 })
  }
  const origin = process.env.MONITOR_URL
  if (!origin?.startsWith('https://')) return new Response(null, { status: 503 })

  const body = await request.text()
  if (body.length > 1024) return new Response(null, { status: 413 })

  try {
    const result = await fetch(new URL('/api/request', origin), {
      method: 'POST',
      redirect: 'error',
      signal: AbortSignal.timeout(14000),
      headers: {
        'Content-Type': 'application/json',
        Authorization: request.headers.get('Authorization') ?? '',
      },
      body,
    })
    if (result.status !== 202)
      return new Response(null, { status: result.status >= 400 ? result.status : 502 })
    return Response.json(await result.json(), { status: 202, headers: { 'Cache-Control': 'no-store' } })
  } catch {
    return new Response(null, { status: 503 })
  }
}
