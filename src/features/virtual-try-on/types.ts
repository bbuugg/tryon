export type FeatureKey = "virtual-try-on" | "wardrobe" | "history" | "studio"

export type FeatureNavItem = {
  key: FeatureKey
  title: string
  description: string
  status: "active" | "planned"
}

export type GarmentType = "tops" | "outerwear" | "dress" | "bottoms"

export type FitPriority = "fidelity" | "balanced" | "stylized"

export type TryOnPreset = {
  id: string
  title: string
  prompt: string
  garmentType: GarmentType
  fitPriority: FitPriority
  strength: number
}

export type TryOnFormState = {
  prompt: string
  garmentType: GarmentType
  fitPriority: FitPriority
  strength: number
}

export type SelectedImageAsset = {
  name: string
  previewUrl: string
}

export type PreviewState = {
  status: "idle" | "generating" | "ready"
  summary: string
  lastGeneratedAt: string | null
}