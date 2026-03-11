export type FeatureKey = "virtual-try-on" | "wardrobe" | "history" | "studio"

export type FeatureNavItem = {
  key: FeatureKey
  title: string
  description: string
  status: "active" | "planned"
}

export type GarmentType = "tops" | "outerwear" | "dress" | "bottoms" | "accessories" | "full_body"

export type FitPriority = "fidelity" | "balanced" | "stylized"

export type TryOnPreset = {
  id: string
  title: string
  prompt: string
  garmentType: GarmentType
  fitPriority: FitPriority
  strength: number
}

export type TryOnPresetModel = {
  id: string
  title: string
  fileName: string
  previewUrl: string
}

export type TryOnModelOption = {
  modelKey: string
  label: string
  description: string
}

export type TryOnProviderOption = {
  providerKey: string
  label: string
  description: string
  models: TryOnModelOption[]
}

export type TryOnProviderManageItem = {
  id: number
  providerKey: string
  adapterKey: string
  providerName: string
  description: string
  status: number
  sort: number
  configJson: string
  hasAdapter: boolean
}

export type TryOnProviderSavePayload = {
  id?: number
  providerKey: string
  adapterKey: string
  providerName: string
  description: string
  status: number
  sort: number
  configJson: string
}

export type TryOnModelManageItem = {
  id: number
  providerId: number
  providerKey: string
  providerName: string
  modelKey: string
  modelName: string
  description: string
  capability: string
  status: number
  isDefault: number
  sort: number
  configJson: string
}

export type TryOnModelSavePayload = {
  id?: number
  providerId: number
  modelKey: string
  modelName: string
  description: string
  capability: string
  status: number
  isDefault: number
  sort: number
  configJson: string
}

export type TryOnUserManageItem = {
  uuid: string
  name: string
  email: string
  avatar: string
  isDisabled: boolean
  points: number
  taskCount: number
  createdAt: string
  updatedAt: string
}

export type TryOnTaskManageUser = {
  uuid: string
  name: string
  email: string
  avatar: string
  isDisabled: boolean
}

export type TryOnTaskManageItem = {
  taskNo: string
  status: TryOnTaskStatus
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
  resultImageName: string
  resultImageUrl: string
  resultSummary: string
  failReason: string
  finishedAt: string
  createdAt: string
  updatedAt: string
  user: TryOnTaskManageUser | null
}

export type ProviderCatalogState =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "empty" }
  | { status: "ready"; providers: TryOnProviderOption[] }

export type TryOnFormState = {
  prompt: string
  providerKey: string
  modelKey: string
  garmentType: GarmentType
  fitPriority: FitPriority
  strength: number
}

export type SelectedImageAsset = {
  file?: File
  name: string
  previewUrl: string
  sourceFileName?: string
  uploadedFileName?: string
  uploadedFileUrl?: string
}

export type TryOnTaskStatus = "pending" | "processing" | "succeeded" | "failed"

export type PreviewState = {
  status: "idle" | "uploading" | "queued" | "generating" | "ready" | "failed"
  summary: string
  lastGeneratedAt: string | null
  taskNo?: string | null
  resultImageUrl?: string | null
  failReason?: string | null
  queuePosition?: number | null
  aheadCount?: number | null
}

export type TryOnTaskAsset = {
  assetType: string
  fileName: string
  fileUrl: string
}

export type TryOnTaskDetail = {
  taskNo: string
  status: TryOnTaskStatus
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
  resultImageName: string
  resultImageUrl: string
  resultSummary: string
  failReason: string
  isPublic: boolean
  finishedAt: string
  createdAt: string
  updatedAt: string
  queuePosition: number
  aheadCount: number
  assets: TryOnTaskAsset[]
}

export type TryOnTaskListItem = {
  taskNo: string
  status: TryOnTaskStatus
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
  resultImageName: string
  resultImageUrl: string
  resultSummary: string
  failReason: string
  isPublic: boolean
  finishedAt: string
  createdAt: string
  updatedAt: string
}

export type TryOnTaskListResponse = {
  list: TryOnTaskListItem[]
  total: number
  page: number
  pageSize: number
}

export type TryOnWalletChangeType = "register_bonus" | "invite_reward" | "task_deduct" | "task_refund" | "admin_adjust"

export type TryOnWalletDirection = "credit" | "debit"

export type TryOnWalletBizType = "register_bonus" | "invite_reward" | "try_on_task" | "admin_adjust"

export type TryOnWalletLedgerItem = {
  orderNo: string
  changeType: TryOnWalletChangeType
  direction: TryOnWalletDirection
  amount: number
  balanceBefore: number
  balanceAfter: number
  bizType: TryOnWalletBizType
  bizId: string
  createdAt: string
}

export type TryOnWalletLedgerListResponse = {
  list: TryOnWalletLedgerItem[]
  total: number
  page: number
  pageSize: number
}