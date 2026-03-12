import type { VideoAsset, VideoProjectDetail, VideoShot } from "../types"

const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL as string | undefined)?.replace(/\/$/, "") ?? ""

type ApiEnvelope<T> = {
  code?: number
  message?: string
  data?: T
}

type SaveVideoProjectPayload = {
  projectNo?: string
  name: string
  description: string
  aspectRatio: VideoProjectDetail["aspectRatio"]
  shots: VideoShot[]
}

type CreateSnapshotPayload = {
  projectNo?: string
  shotId: string
  characterNo: string
  sceneNo: string
  prompt: string
  narration: string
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
    return (json.data ?? ({} as T)) as T
  }

  return json as T
}

export async function listVideoCharacters() {
  const response = await request<{ list: VideoAsset[] }>("/api/video/character/list")
  return response.list ?? []
}

export async function listVideoScenes() {
  const response = await request<{ list: VideoAsset[] }>("/api/video/scene/list")
  return response.list ?? []
}

export async function getVideoProjectDetail(projectNo: string) {
  return request<VideoProjectDetail>(`/api/video/project/detail?projectNo=${encodeURIComponent(projectNo)}`)
}

export async function saveVideoProject(payload: SaveVideoProjectPayload) {
  return request<VideoProjectDetail>("/api/video/project/save", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(payload),
  })
}

export async function createVideoShotSnapshot(payload: CreateSnapshotPayload) {
  return request<Pick<VideoShot, "shotId" | "snapshotStatus" | "snapshotImageUrl">>("/api/video/shot/snapshot/create", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(payload),
  })
}

export function resolveVideoFileUrl(fileUrl: string) {
  if (!fileUrl) {
    return ""
  }

  if (/^(https?:|blob:|data:)/i.test(fileUrl)) {
    return fileUrl
  }

  if (/^\/(assets|src)\//i.test(fileUrl)) {
    return fileUrl
  }

  return buildUrl(fileUrl)
}
