const INVITE_CODE_QUERY_KEY = "invite_code"
const INVITE_CODE_STORAGE_KEY = "tryon_invite_code"

export function normalizeInviteCode(code?: string | null) {
  const normalized = (code ?? "").trim().toUpperCase().replace(/[^0-9A-Z]/g, "")
  return normalized
}

export function getInviteCodeFromSearch(search: string) {
  return normalizeInviteCode(new URLSearchParams(search).get(INVITE_CODE_QUERY_KEY))
}

export function getStoredInviteCode() {
  if (typeof window === "undefined") {
    return ""
  }

  return normalizeInviteCode(window.localStorage.getItem(INVITE_CODE_STORAGE_KEY))
}

export function storeInviteCode(code?: string | null) {
  const normalized = normalizeInviteCode(code)

  if (typeof window === "undefined") {
    return normalized
  }

  if (normalized) {
    window.localStorage.setItem(INVITE_CODE_STORAGE_KEY, normalized)
  } else {
    window.localStorage.removeItem(INVITE_CODE_STORAGE_KEY)
  }

  return normalized
}

export function clearStoredInviteCode() {
  if (typeof window === "undefined") {
    return
  }

  window.localStorage.removeItem(INVITE_CODE_STORAGE_KEY)
}

export function removeInviteCodeFromSearch(search: string) {
  if (!search) {
    return ""
  }

  const params = new URLSearchParams(search)
  params.delete(INVITE_CODE_QUERY_KEY)

  const nextSearch = params.toString()
  return nextSearch ? `?${nextSearch}` : ""
}

export function getRedirectUriWithoutInviteCode(
  pathname: string,
  search: string,
  hash: string,
  options?: { absolute?: boolean },
) {
  const relativeUrl = `${pathname || "/"}${removeInviteCodeFromSearch(search)}${hash || ""}` || "/"

  if (!options?.absolute || typeof window === "undefined") {
    return relativeUrl
  }

  return new URL(relativeUrl, window.location.origin).toString()
}