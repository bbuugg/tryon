const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL as string | undefined)?.replace(/\/$/, "") ?? ""

type ApiEnvelope<T> = {
  code?: number
  message?: string
  data?: T
}

export type SessionUser = {
  uuid: string
  name: string
  email: string
  avatar: string
  points: number
}

export type CurrentSessionResponse = {
  loggedIn: boolean
  isRoot: boolean
  isDisabled: boolean
  hasAcceptedAgreement: boolean
  user?: SessionUser | null
}

type AcceptAgreementResponse = {
  hasAcceptedAgreement: boolean
}

function buildUrl(path: string) {
  return path.startsWith("http") ? path : `${API_BASE_URL}${path}`
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(buildUrl(path), {
    credentials: "include",
    ...init,
  })
  const json = (await response.json()) as ApiEnvelope<T> | T

  if (!response.ok) {
    const message = typeof json === "object" && json && "message" in json ? json.message : "请求失败"
    throw new Error(message || `请求失败(${response.status})`)
  }

  if (typeof json === "object" && json && "code" in json) {
    if ((json.code ?? 0) !== 0) {
      throw new Error(json.message || "请求失败")
    }
    return (json.data ?? {}) as T
  }

  return json as T
}

export async function getCurrentSession() {
	return request<CurrentSessionResponse>("/api/passport/me")
}

export async function acceptAgreement() {
  return request<AcceptAgreementResponse>("/api/passport/agreement/accept", {
    method: "POST",
  })
}