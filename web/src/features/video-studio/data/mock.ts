import groupImage from "@/assets/images/group.jpg"
import presetModel1 from "@/assets/images/models/1.png"
import presetModel2 from "@/assets/images/models/2.png"
import presetModel3 from "@/assets/images/models/3.png"

import type { VideoAspectRatio, VideoAsset, VideoProjectDetail, VideoShotLens } from "../types"

export const videoAspectRatioOptions: Array<{ value: VideoAspectRatio; label: string }> = [
  { value: "16:9", label: "横版 16:9" },
  { value: "9:16", label: "竖版 9:16" },
  { value: "1:1", label: "方版 1:1" },
]

export const videoLensOptions: Array<{ value: VideoShotLens; label: string }> = [
  { value: "wide", label: "大全景" },
  { value: "medium", label: "中景" },
  { value: "close_up", label: "特写" },
]

export const videoLensLabels: Record<VideoShotLens, string> = {
  wide: "大全景",
  medium: "中景",
  close_up: "特写",
}

export const mockCharacters: VideoAsset[] = [
  {
    assetNo: "character-demo-001",
    name: "城市通勤女主",
    coverImageUrl: presetModel1,
    prompt: "25岁女性，都市轻商务气质，稳定面部特征，适合服饰短片。",
    tags: ["通勤", "轻商务", "女装"],
  },
  {
    assetNo: "character-demo-002",
    name: "街头潮流男主",
    coverImageUrl: presetModel2,
    prompt: "年轻男性，街头感穿搭，适合镜头运动和节奏型短视频。",
    tags: ["街头", "男装", "潮流"],
  },
  {
    assetNo: "character-demo-003",
    name: "质感大片模特",
    coverImageUrl: presetModel3,
    prompt: "高冷气质模特，适合广告级定帧和高质感镜头。",
    tags: ["大片", "高级感", "广告"],
  },
]

export const mockScenes: VideoAsset[] = [
  {
    assetNo: "scene-demo-001",
    name: "极简摄影棚",
    coverImageUrl: groupImage,
    prompt: "纯净背景棚拍，柔光，便于突出服装版型和人物轮廓。",
    tags: ["棚拍", "电商", "纯色背景"],
  },
  {
    assetNo: "scene-demo-002",
    name: "落地窗展厅",
    coverImageUrl: presetModel2,
    prompt: "高级展厅空间，自然光与玻璃反射，适合品牌展示。",
    tags: ["展厅", "自然光", "品牌感"],
  },
  {
    assetNo: "scene-demo-003",
    name: "夜间街景",
    coverImageUrl: presetModel3,
    prompt: "霓虹夜景，街头氛围，适合节奏型转场。",
    tags: ["夜景", "街头", "霓虹"],
  },
]

export const mockVideoProject: VideoProjectDetail = {
  projectNo: "",
  name: "春夏新款视频分镜",
  description: "用于服饰主图延展短视频，先完成关键断点快照，再串联生成成片。",
  status: "draft",
  aspectRatio: "16:9",
  totalDurationMs: 12500,
  coverImageUrl: groupImage,
  shots: [
    {
      shotId: "shot-001",
      name: "开场定场",
      frameMs: 0,
      durationMs: 3500,
      characterNos: ["character-demo-001"],
      sceneNo: "scene-demo-001",
      lens: "wide",
      cameraMovement: "缓慢推进",
      prompt: "人物站在摄影棚中央，服装轮廓清晰，镜头从全景缓慢推进到中景。",
      narration: "开场建立品牌主视觉，强调轮廓和面料质感。",
      snapshotStatus: "succeeded",
      snapshotImageUrl: groupImage,
    },
    {
      shotId: "shot-002",
      name: "人物展示",
      frameMs: 3500,
      durationMs: 4000,
      characterNos: ["character-demo-002"],
      sceneNo: "scene-demo-002",
      lens: "medium",
      cameraMovement: "侧向平移",
      prompt: "人物在展厅中自然转身，突出肩线和服装层次。",
      narration: "中段用人物动作带出服装结构变化。",
      snapshotStatus: "idle",
      snapshotImageUrl: "",
    },
    {
      shotId: "shot-003",
      name: "品牌收束",
      frameMs: 8000,
      durationMs: 4500,
      characterNos: ["character-demo-003"],
      sceneNo: "scene-demo-003",
      lens: "close_up",
      cameraMovement: "轻微摇镜",
      prompt: "夜景霓虹氛围下切到服装材质特写，最后停在品牌主标。",
      narration: "结尾强化记忆点，为最终成片留出 Logo 与文案区。",
      snapshotStatus: "idle",
      snapshotImageUrl: "",
    },
  ],
}
