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

export async function listVideoCharacters(projectNo: string) {
  const response = await request<{ list: VideoAsset[] }>(`/api/video/character/list?projectNo=${encodeURIComponent(projectNo)}`)
  return response.list ?? []
}

export async function listVideoScenes(projectNo: string) {
  const response = await request<{ list: VideoAsset[] }>(`/api/video/scene/list?projectNo=${encodeURIComponent(projectNo)}`)
  return response.list ?? []
}

export async function getVideoProjectDetail(projectNo: string) {
  return request<VideoProjectDetail>(`/api/video/project/detail?projectNo=${encodeURIComponent(projectNo)}`)
}

export async function createVideoProject(name: string, aspectRatio: string) {
  return request<VideoProjectDetail>("/api/video/project/create", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ name, aspectRatio }),
  })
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

export async function createVideoShot(payload: {
  projectNo: string
  shotId?: string
  name: string
  frameMs: number
  durationMs: number
  characterNo: string
  sceneNo: string
  lens: VideoShot["lens"]
  cameraMovement: string
  prompt: string
  narration: string
}) {
  return request<VideoShot & { characterNo: string }>("/api/video/shot/create", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
}

export async function updateVideoShot(payload: {
  shotId: string
  name: string
  frameMs: number
  durationMs: number
  characterNo: string
  sceneNo: string
  lens: VideoShot["lens"]
  cameraMovement: string
  prompt: string
  narration: string
}) {
  return request<VideoShot & { characterNo: string }>("/api/video/shot/update", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
}

export async function deleteVideoShot(projectNo: string, shotId: string) {
  return request("/api/video/shot/delete", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ projectNo, shotId }),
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

export async function listVideoProjects() {
  const response = await request<{ list: VideoProjectDetail[] }>("/api/video/project/list")
  return response.list ?? []
}

export async function deleteVideoProject(projectNo: string) {
  return request("/api/video/project/delete", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ projectNo }),
  })
}

export async function saveVideoCharacter(payload: {
  projectNo: string
  characterNo?: string
  name: string
  description: string
  coverImage: string
  prompt: string
  tags: string[]
}) {
  return request<VideoAsset>("/api/video/character/save", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
}

export async function deleteVideoCharacter(projectNo: string, characterNo: string) {
  return request("/api/video/character/delete", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ projectNo, characterNo }),
  })
}

export async function saveVideoScene(payload: {
  projectNo: string
  sceneNo?: string
  name: string
  description: string
  coverImage: string
  prompt: string
  tags: string[]
}) {
  return request<VideoAsset>("/api/video/scene/save", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
}

export async function deleteVideoScene(projectNo: string, sceneNo: string) {
  return request("/api/video/scene/delete", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ projectNo, sceneNo }),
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
