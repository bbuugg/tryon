export type VideoAspectRatio = "16:9" | "9:16" | "1:1"

export type VideoProjectStatus = "draft" | "rendering" | "completed"

export type VideoSnapshotStatus = "idle" | "pending" | "succeeded" | "failed"

export type VideoShotLens = "wide" | "medium" | "close_up"

export type VideoAsset = {
  assetNo: string
  name: string
  coverImageUrl: string
  prompt: string
  tags: string[]
}

export type VideoShot = {
  shotId: string
  name: string
  frameMs: number
  durationMs: number
  characterNos: string[]
  sceneNo: string
  lens: VideoShotLens
  cameraMovement: string
  prompt: string
  narration: string
  snapshotStatus: VideoSnapshotStatus
  snapshotImageUrl: string
}

export type VideoProjectDetail = {
  projectNo: string
  name: string
  description: string
  status: VideoProjectStatus
  aspectRatio: VideoAspectRatio
  totalDurationMs: number
  coverImageUrl: string
  shots: VideoShot[]
}
