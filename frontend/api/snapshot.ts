// Vercel runs this on the server. The browser only needs a same-origin URL.
export async function GET() {
  const origin = process.env.MONITOR_URL
  if (!origin?.startsWith('https://')) return new Response(null, { status: 503 })

  try {
    const result = await fetch(new URL('/api/snapshot', origin), {
      redirect: 'error',
      signal: AbortSignal.timeout(11000),
      cache: 'no-store',
    })
    if (!result.ok) return new Response(null, { status: 503 })
    const data = await result.json()
    // A preview must not invite users to submit to the live contract.
    data.writable =
      data.writable &&
      process.env.VERCEL_ENV === 'production' &&
      process.env.ENABLE_SUBMISSIONS === 'true'
    return Response.json(data, { headers: { 'Cache-Control': 'no-store' } })
  } catch {
    return new Response(null, { status: 503 })
  }
}
