// Demo only: use HTTPS before exposing credentials or bearer tokens on the internet.
export const AUTH_KEY = 'smartlibrary_auth_token'

export interface PersonalCheckin {
  id: number
  desk_id: number
  desk_number: string
  started_at: string
  absent_since: string | null
  absence_warning: boolean
}

export function currentToken(): string {
  try { return sessionStorage.getItem(AUTH_KEY) ?? '' } catch { return '' }
}

export async function authRequest<T>(
  path: string,
  method = 'GET',
  body?: object,
  token = currentToken(),
): Promise<T> {
  const response = await fetch(path, {
    method,
    headers: {
      ...(body ? { 'Content-Type': 'application/json' } : {}),
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    ...(body ? { body: JSON.stringify(body) } : {}),
    cache: 'no-store',
  })
  if (!response.ok) {
    const payload = await response.json().catch(() => ({})) as { error?: string }
    throw new Error(payload.error ?? `İstek başarısız (HTTP ${response.status})`)
  }
  if (response.status === 204) return undefined as T
  return response.json() as Promise<T>
}
