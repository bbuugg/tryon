import type {
  GarmentType,
  FitPriority,
  TryOnModelManageItem,
  TryOnModelSavePayload,
  TryOnProviderOption,
  TryOnProviderManageItem,
  TryOnProviderSavePayload,
  TryOnTaskManageItem,
  TryOnTaskListResponse,
  TryOnTaskStatus,
  TryOnTaskDetail,
  TryOnUserManageItem,
  TryOnWalletLedgerListResponse,
} from "../types"

const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL as string | undefined)?.replace(/\/$/, "") ?? ""

type ApiEnvelope<T> = {
  code?: number
  message?: string
  data?: T
}

type CreateTaskPayload = {
  prompt: string
  providerKey: string
  modelKey: string
  garmentType: GarmentType
  fitPriority: FitPriority
  strength: number
  modelImageName: string
  modelImageUrl: string
  garmentImageName: string
  garmentImageUrl: string
}

type CreateTaskResponse = {
  taskNo: string
  status: string
}

type UploadFileResponse = {
  assetType: string
  fileName: string
  fileUrl: string
}

type ProviderOptionsResponse = {
  list: TryOnProviderOption[]
}

type ProviderManageListResponse = {
  list: TryOnProviderManageItem[]
}

type ModelManageListResponse = {
  list: TryOnModelManageItem[]
}

type UserManageListResponse = {
  list: TryOnUserManageItem[]
  total: number
  page: number
  pageSize: number
}

type UpdateUserDisabledPayload = {
  userUuid: string
  isDisabled: number
}

type UpdateUserDisabledResponse = {
  userUuid: string
  isDisabled: boolean
}

type UpdateUserPointsPayload = {
  userUuid: string
  points: number
}

type UpdateUserPointsResponse = {
  userUuid: string
  points: number
}

type TaskManageListResponse = {
  list: TryOnTaskManageItem[]
  total: number
  page: number
  pageSize: number
}

type SaveManageResponse = {
  id: number
}

type DeleteManagePayload = {
  id: number
}

type DeleteManageTaskPayload = {
  taskNo: string
}

type DeleteManageTaskResponse = {
  taskNo: string
}

type DeleteTaskPayload = {
  taskNo: string
}

type DeleteTaskResponse = {
  taskNo: string
}

type UpdateTaskPublicPayload = {
  taskNo: string
  isPublic: 0 | 1
}

type UpdateTaskPublicResponse = {
  taskNo: string
  isPublic: boolean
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

export async function uploadTryOnFile(file: File, assetType: "model" | "garment") {
  const formData = new FormData()
  formData.append("assetType", assetType)
  formData.append("file", file)

	return request<UploadFileResponse>("/api/try-on/file/upload", {
    method: "POST",
    body: formData,
  })
}

export async function getTryOnProviderOptions() {
	return request<ProviderOptionsResponse>("/api/try-on/provider/options")
}

export async function getTryOnProviderManageList() {
  return request<ProviderManageListResponse>("/api/try-on/provider/manage/list")
}

export async function getTryOnUserManageList(page = 1, pageSize = 12, search?: string) {
  const query = new URLSearchParams({
    page: String(page),
    pageSize: String(pageSize),
  })

  if (search?.trim()) {
    query.set("search", search.trim())
  }

  return request<UserManageListResponse>(`/api/try-on/user/manage/list?${query.toString()}`)
}

export async function updateTryOnUserDisabled(payload: UpdateUserDisabledPayload) {
  return request<UpdateUserDisabledResponse>("/api/try-on/user/manage/disable", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(payload),
  })
}

export async function updateTryOnUserPoints(payload: UpdateUserPointsPayload) {
  return request<UpdateUserPointsResponse>("/api/try-on/user/manage/points/update", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(payload),
  })
}

export async function saveTryOnProvider(payload: TryOnProviderSavePayload) {
  return request<SaveManageResponse>("/api/try-on/provider/manage/save", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(payload),
  })
}

export async function deleteTryOnProvider(id: number) {
  return request<SaveManageResponse>("/api/try-on/provider/manage/delete", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ id } satisfies DeleteManagePayload),
  })
}

export async function getTryOnModelManageList(providerId?: number) {
  const query = providerId ? `?providerId=${providerId}` : ""
  return request<ModelManageListResponse>(`/api/try-on/model/manage/list${query}`)
}

export async function saveTryOnModel(payload: TryOnModelSavePayload) {
  return request<SaveManageResponse>("/api/try-on/model/manage/save", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(payload),
  })
}

export async function deleteTryOnModel(id: number) {
  return request<SaveManageResponse>("/api/try-on/model/manage/delete", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ id } satisfies DeleteManagePayload),
  })
}

export async function getTryOnTaskManageList(page = 1, pageSize = 12, status?: TryOnTaskStatus, search?: string) {
  const query = new URLSearchParams({
    page: String(page),
    pageSize: String(pageSize),
  })

  if (status) {
    query.set("status", status)
  }
  if (search?.trim()) {
    query.set("search", search.trim())
  }

  return request<TaskManageListResponse>(`/api/try-on/task/manage/list?${query.toString()}`)
}

export async function deleteTryOnManageTask(taskNo: string) {
  return request<DeleteManageTaskResponse>("/api/try-on/task/manage/delete", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ taskNo } satisfies DeleteManageTaskPayload),
  })
}

export async function deleteTryOnTask(taskNo: string) {
  return request<DeleteTaskResponse>("/api/try-on/task/delete", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ taskNo } satisfies DeleteTaskPayload),
  })
}

export async function createTryOnTask(payload: CreateTaskPayload) {
	return request<CreateTaskResponse>("/api/try-on/task/create", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(payload),
  })
}

export async function getTryOnTaskDetail(taskNo: string) {
	return request<TryOnTaskDetail>(`/api/try-on/task/detail?taskNo=${encodeURIComponent(taskNo)}`)
}

export async function getTryOnPublicTaskDetail(taskNo: string) {
	return request<TryOnTaskDetail>(`/api/try-on/task/public/detail?taskNo=${encodeURIComponent(taskNo)}`)
}

export async function updateTryOnTaskPublic(payload: UpdateTaskPublicPayload) {
	return request<UpdateTaskPublicResponse>("/api/try-on/task/public/update", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(payload),
  })
}

export async function getTryOnTaskList(page = 1, pageSize = 5) {
	return request<TryOnTaskListResponse>(`/api/try-on/task/list?page=${page}&pageSize=${pageSize}`)
}

export async function getPublicTryOnTaskList(page = 1, pageSize = 6) {
	return request<TryOnTaskListResponse>(`/api/try-on/task/public/list?page=${page}&pageSize=${pageSize}`)
}

export async function getMyWalletLedgerList(page = 1, pageSize = 10) {
	return request<TryOnWalletLedgerListResponse>(`/api/try-on/wallet/ledger/my/list?page=${page}&pageSize=${pageSize}`)
}

export function resolveTryOnFileUrl(fileUrl: string) {
  if (!fileUrl) {
    return ""
  }
  return /^https?:\/\//i.test(fileUrl) ? fileUrl : buildUrl(fileUrl)
}