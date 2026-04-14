const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL as string | undefined)?.replace(/\/$/, "") ?? ""

type ApiEnvelope<T> = {
  code?: number
  message?: string
  data?: T
}

export type UserImage = {
  imageNo: string
  userId: string
  imageType: string
  title: string
  description: string
  fileName: string
  fileUrl: string
  isPublic: number
  useCount: number
  pointsCost: number
  createdAt: string
}

type ImageListResponse = {
  list: UserImage[]
  total: number
  page: number
}

type UploadImageResponse = {
  imageNo: string
  imageType: string
  title: string
  fileName: string
  fileUrl: string
  isPublic: number
  pointsCost: number
}

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE_URL}${url}`, {
    credentials: "include",
    ...options,
  })
  const json: ApiEnvelope<T> = await res.json()
  if (json.code !== 0) throw new Error(json.message ?? "请求失败")
  return json.data as T
}

export async function listPublicImages(imageType: string, page = 1, pageSize = 20): Promise<ImageListResponse> {
  return request<ImageListResponse>(`/api/image/public/list?imageType=${imageType}&page=${page}&pageSize=${pageSize}`)
}

export async function listMyImages(imageType?: string, page = 1, pageSize = 50): Promise<ImageListResponse> {
  const params = new URLSearchParams({ page: String(page), pageSize: String(pageSize) })
  if (imageType) params.set("imageType", imageType)
  return request<ImageListResponse>(`/api/image/my/list?${params}`)
}

export async function uploadImage(file: File, payload: {
  imageType: string
  title: string
  description?: string
  isPublic?: number
  pointsCost?: number
}): Promise<UploadImageResponse> {
  const formData = new FormData()
  formData.append("file", file)
  formData.append("imageType", payload.imageType)
  formData.append("title", payload.title)
  if (payload.description) formData.append("description", payload.description)
  formData.append("isPublic", String(payload.isPublic ?? 1))
  formData.append("pointsCost", String(payload.pointsCost ?? 0))
  return request<UploadImageResponse>("/api/image/upload", { method: "POST", body: formData })
}

export async function deleteMyImage(imageNo: string): Promise<void> {
  return request<void>("/api/image/my/delete", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ imageNo }),
  })
}

export async function updateMyImage(imageNo: string, payload: {
  title?: string
  description?: string
  isPublic?: number
  pointsCost?: number
}): Promise<void> {
  return request<void>("/api/image/my/update", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ imageNo, ...payload }),
  })
}
