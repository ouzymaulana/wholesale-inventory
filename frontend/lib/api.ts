// Thin wrapper around fetch for the Go API. Contract: docs/openapi.yaml.
//
// - Every request goes to /api/... on this same origin; next.config.ts forwards it to Go.
// - The session cookie is HttpOnly: the browser sends it, JavaScript never sees it.
// - Non-GET requests need X-Requested-With, or Go answers 403 (CSRF guard).
// - Every error from Go looks like {"error": "<pesan untuk pengguna>"}.

import { HttpStatusCode } from "@/constants/status-code";

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message);
  }
}

export async function api<T = void>(
  path: string,
  options: { method?: string; body?: unknown } = {},
): Promise<T> {
  const method = options.method ?? (options.body === undefined ? "GET" : "POST");

  let res: Response;
  try {
    res = await fetch(`/api${path}`, {
      method,
      headers: {
        "X-Requested-With": "fetch",
        ...(options.body !== undefined && { "Content-Type": "application/json" }),
      },
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
    });
  } catch {
    throw new ApiError(0, "Tidak bisa terhubung ke server. Periksa koneksi internet Anda.");
  }

  if (res.ok) {
    // 204 No Content (logout, resend) has no body to parse.
    return (res.status === HttpStatusCode.NO_CONTENT ? undefined : await res.json()) as T;
  }

  // 401 is NOT redirected here: on /login it means "wrong password" and the form shows it.
  // Pages inside the app handle 401 by sending the user to /login.
  const data = await res.json().catch(() => null);
  throw new ApiError(res.status, data?.error ?? "Terjadi kesalahan. Coba lagi.");
}
