// Forwards /api/* from the browser to the Go API, so the browser talks to a
// single origin. API_URL is read at runtime (docker-compose sets http://api:8080).
import type { NextRequest } from "next/server";

export const dynamic = "force-dynamic";

const API_URL = process.env.API_URL ?? "http://localhost:8080";

async function forward(req: NextRequest, ctx: { params: Promise<{ path: string[] }> }) {
  const { path } = await ctx.params;
  const target = `${API_URL}/api/${path.map(encodeURIComponent).join("/")}${req.nextUrl.search}`;
  const headers = new Headers();
  for (const name of ["authorization", "content-type", "accept"]) {
    const v = req.headers.get(name);
    if (v) headers.set(name, v);
  }
  const body = req.method === "GET" || req.method === "HEAD" ? undefined : await req.arrayBuffer();
  let res: Response;
  try {
    res = await fetch(target, { method: req.method, headers, body, cache: "no-store" });
  } catch {
    return Response.json({ error: "api_unavailable", message: "API is not reachable" }, { status: 502 });
  }
  const out = new Headers();
  for (const name of ["content-type", "content-disposition"]) {
    const v = res.headers.get(name);
    if (v) out.set(name, v);
  }
  return new Response(res.body, { status: res.status, headers: out });
}

export { forward as GET, forward as POST, forward as PUT, forward as PATCH, forward as DELETE };
