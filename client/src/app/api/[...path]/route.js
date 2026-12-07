// Server-side proxy to the Go API. The browser only ever talks to this origin,
// so the API address (e.g. http://server:8080 inside Docker) stays private.

export const dynamic = 'force-dynamic';
export const maxDuration = 90;

// A free host sleeps when idle and takes up to about a minute to wake.
const WAKE_MS = 75_000;
const RETRY_MS = 3_000;

const SESSION_COOKIE = 'lunapulse_session';

function fail(status, message) {
  return Response.json({ error: { message } }, { status });
}

async function proxy(request, { params }) {
  const base = process.env.API_BASE_URL;
  if (!base) return fail(500, 'Chưa cấu hình API_BASE_URL cho client.');

  const { path } = await params;
  if (path.some((part) => part === '.' || part === '..')) return fail(404, 'Không tìm thấy.');
  const url = `${base.replace(/\/+$/, '')}/api/${path.map(encodeURIComponent).join('/')}`;

  const headers = {
    // Lets the API mark its cookie Secure when the visitor uses HTTPS.
    'X-Forwarded-Proto': request.headers.get('x-forwarded-proto') ?? new URL(request.url).protocol.slice(0, -1),
  };
  if (process.env.API_ACCESS_TOKEN) headers.Authorization = `Bearer ${process.env.API_ACCESS_TOKEN}`;
  const session = request.cookies.get(SESSION_COOKIE)?.value;
  if (session) headers.Cookie = `${SESSION_COOKIE}=${session}`;

  let body;
  if (request.method === 'POST' || request.method === 'PUT') {
    // Requiring JSON forces a CORS preflight, which blocks cross-site form posts.
    if (!request.headers.get('content-type')?.startsWith('application/json')) {
      return fail(415, 'Yêu cầu không hợp lệ.');
    }
    headers['Content-Type'] = 'application/json';
    body = await request.text();
  }

  let response;
  const deadline = Date.now() + WAKE_MS;
  try {
    let upstream;
    for (;;) {
      upstream = await fetch(url, {
        method: request.method,
        headers,
        body,
        cache: 'no-store',
        signal: AbortSignal.timeout(Math.max(deadline - Date.now(), 1)),
      });
      // The API never answers with HTML: that is the host's "waking up" page.
      if (!upstream.headers.get('content-type')?.startsWith('text/html')) break;
      if (Date.now() + RETRY_MS >= deadline) return fail(503, 'Máy chủ đang thức dậy, đợi một chút rồi thử lại nhé.');
      await new Promise((resolve) => setTimeout(resolve, RETRY_MS));
    }
    response = new Response(await upstream.text(), {
      status: upstream.status,
      headers: { 'Content-Type': 'application/json; charset=utf-8', 'Cache-Control': 'no-store' },
    });
    for (const cookie of upstream.headers.getSetCookie()) response.headers.append('Set-Cookie', cookie);
  } catch {
    response = fail(502, 'Không kết nối được máy chủ LunaPulse. Hãy kiểm tra server Go đã chạy chưa.');
  }

  return response;
}

export { proxy as GET, proxy as POST, proxy as PUT, proxy as DELETE };
