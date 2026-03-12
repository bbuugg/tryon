import { useRef, useState, type ChangeEvent, type ClipboardEvent, type KeyboardEvent, type ReactNode } from "react"
import { ImagePlus, LoaderCircle, LogIn, RefreshCw, Shirt, ShieldAlert, Sparkles, UserRound, Zap } from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Slider } from "@/components/ui/slider"
import { Spinner } from "@/components/ui/spinner"
import { Textarea } from "@/components/ui/textarea"
import { cn } from "@/lib/utils"

import {
  fitPriorityOptions,
  garmentTypeOptions,
  presetModelOptions,
  tryOnPresets,
} from "../data/mock"
import type {
  ProviderCatalogState,
  TryOnProviderOption,
  SelectedImageAsset,
  TryOnFormState,
  TryOnPresetModel,
  TryOnPreset,
} from "../types"

type TryOnFormProps = {
  formState: TryOnFormState
  catalogState: ProviderCatalogState
  providerOptions: TryOnProviderOption[]
  modelOptions: TryOnProviderOption["models"]
  modelAsset: SelectedImageAsset | null
  garmentAsset: SelectedImageAsset | null
  isLoggedIn: boolean
  isDisabled: boolean
  isSessionLoading: boolean
  isGenerating: boolean
  submitLabel: string
  statusMessage?: string
  onChange: (patch: Partial<TryOnFormState>) => void
  onAssetChange: (slot: "model" | "garment", file: File | null) => void
  onSelectPresetModel: (preset: TryOnPresetModel) => void
  onApplyPreset: (preset: TryOnPreset) => void
  onGenerate: () => void
  onOpenGallery: (slot: "model" | "garment") => void
}

function extractClipboardImageFile(clipboardData: DataTransfer | null) {
  if (!clipboardData) {
    return null
  }

  for (const item of Array.from(clipboardData.items)) {
    if (item.kind === "file" && item.type.startsWith("image/")) {
      const file = item.getAsFile()

      if (file) {
        return file
      }
    }
  }

  for (const file of Array.from(clipboardData.files)) {
    if (file.type.startsWith("image/")) {
      return file
    }
  }

  return null
}

function normalizePastedFile(file: File, slot: "model" | "garment") {
  if (file.name.trim()) {
    return file
  }

  const rawExtension = file.type.startsWith("image/") ? file.type.slice("image/".length) : "png"
  const extension = rawExtension === "jpeg" ? "jpg" : rawExtension || "png"

  return new File([file], `${slot}-${Date.now()}.${extension}`, {
    type: file.type || "image/png",
  })
}

export function TryOnForm({
  formState,
  catalogState,
  providerOptions,
  modelOptions,
  modelAsset,
  garmentAsset,
  isLoggedIn,
  isDisabled,
  isSessionLoading,
  isGenerating,
  submitLabel,
  statusMessage,
  onChange,
  onAssetChange,
  onSelectPresetModel,
  onApplyPreset,
  onGenerate,
  onOpenGallery,
}: TryOnFormProps) {
  const isCatalogReady = catalogState.status === "ready"
  const isBusy = isSessionLoading || isGenerating
  const disabledReason = isDisabled ? "disabled" : isBusy ? "busy" : !isLoggedIn ? "login" : null
  const isUploadDisabled = disabledReason !== null
  const isFormInteractionDisabled = isDisabled || isBusy
  const canGenerate =
    isLoggedIn &&
    !isDisabled &&
    !isSessionLoading &&
    isCatalogReady &&
    Boolean(modelAsset && garmentAsset) &&
    Boolean(formState.prompt.trim()) &&
    Boolean(formState.providerKey && formState.modelKey) &&
    !isGenerating

  const handleFileInput =
    (slot: "model" | "garment") =>
    (event: ChangeEvent<HTMLInputElement>) => {
      onAssetChange(slot, event.target.files?.[0] ?? null)
      event.target.value = ""
    }

  const handlePasteUpload =
    (slot: "model" | "garment") =>
    (event: ClipboardEvent<HTMLDivElement>) => {
      if (isUploadDisabled) {
        return
      }

      const file = extractClipboardImageFile(event.clipboardData)

      if (!file) {
        toast.error(`剪贴板中没有可用的${slot === "model" ? "模特图" : "服饰图"}图片`)
        return
      }

      event.preventDefault()
      onAssetChange(slot, normalizePastedFile(file, slot))
    }

  return (
    <div className="space-y-4">
      {isLoggedIn && isDisabled && (
        <Card className="rounded-3xl border-destructive/20 bg-destructive/5 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)] backdrop-blur-sm">
          <CardContent className="flex flex-col gap-3 p-5 sm:flex-row sm:items-center sm:justify-between">
            <div className="space-y-1.5">
              <div className="flex items-center gap-2 text-sm font-medium text-destructive">
                <ShieldAlert className="size-4" />
                当前账号已被禁用
              </div>
              <p className="text-xs leading-6 text-muted-foreground">
                当前账号暂不可上传素材或创建试衣任务，如有需要请联系管理员处理。
              </p>
            </div>
          </CardContent>
        </Card>
      )}

      {/* Upload section */}
      <div className="grid grid-cols-2 gap-2 sm:gap-3">
        <UploadField
          title="模特图"
          description="建议上传正面、半身或全身清晰照片。"
          icon={<UserRound className="size-4" />}
          asset={modelAsset}
          disabled={isUploadDisabled}
          disabledReason={disabledReason}
          onChange={handleFileInput("model")}
          onPaste={handlePasteUpload("model")}
          onOpenGallery={isUploadDisabled ? undefined : () => onOpenGallery("model")}
          presetOptions={presetModelOptions}
          selectedPresetId={
            presetModelOptions.find((option) => option.previewUrl === modelAsset?.previewUrl)?.id ?? null
          }
          onSelectPreset={onSelectPresetModel}
        />
        <UploadField
          title="服饰图"
          description="建议白底平铺图或人台图，利于服装对齐。"
          icon={<Shirt className="size-4" />}
          asset={garmentAsset}
          disabled={isUploadDisabled}
          disabledReason={disabledReason}
          onChange={handleFileInput("garment")}
          onPaste={handlePasteUpload("garment")}
          onOpenGallery={isUploadDisabled ? undefined : () => onOpenGallery("garment")}
        />
      </div>

      <Card className="rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)] backdrop-blur-sm">
        <CardHeader className="pb-3">
          <div className="flex items-center gap-2">
            <CardTitle className="text-base">生成参数</CardTitle>
            {catalogState.status === "loading" && (
              <span className="inline-flex items-center gap-1.5 text-xs text-muted-foreground">
                <Spinner className="size-3.5 text-muted-foreground" />
                <span>正在加载服务商...</span>
              </span>
            )}
            {catalogState.status === "error" && (
              <span className="text-xs text-destructive">{catalogState.message}</span>
            )}
            {catalogState.status === "empty" && (
              <span className="text-xs text-muted-foreground">暂无可用服务商</span>
            )}
          </div>
          <CardDescription>配置 AI 引擎与穿搭选项。</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          {isCatalogReady && (
            <div className="grid gap-3 sm:grid-cols-2">
              <div>
                <label className="mb-1.5 block text-xs font-medium text-muted-foreground">AI 服务商</label>
                <Select
                  value={formState.providerKey}
                  disabled={isFormInteractionDisabled}
                  onValueChange={(value) => onChange({ providerKey: value })}
                >
                  <SelectTrigger className="h-10 w-full rounded-xl px-3 focus-visible:ring-primary/15">
                    <SelectValue placeholder="选择 AI 服务商" />
                  </SelectTrigger>
                  <SelectContent>
                    {providerOptions.map((option) => (
                      <SelectItem key={option.providerKey} value={option.providerKey}>
                        {option.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div>
                <label className="mb-1.5 block text-xs font-medium text-muted-foreground">AI 模型</label>
                <Select
                  value={formState.modelKey}
                  disabled={isFormInteractionDisabled || modelOptions.length === 0}
                  onValueChange={(value) => onChange({ modelKey: value })}
                >
                  <SelectTrigger className="h-10 w-full rounded-xl px-3 focus-visible:ring-primary/15">
                    <SelectValue placeholder="选择 AI 模型" />
                  </SelectTrigger>
                  <SelectContent>
                    {modelOptions.map((option) => (
                      <SelectItem key={option.modelKey} value={option.modelKey}>
                        {option.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>
          )}

          <div>
            <label className="mb-1.5 block text-xs font-medium text-muted-foreground">试衣要求</label>
            <Textarea
              value={formState.prompt}
              disabled={isFormInteractionDisabled}
              onChange={(event) => onChange({ prompt: event.target.value })}
              rows={4}
              placeholder="例如：保持人物脸部和姿态不变，让服装自然贴合身体，保留服装纹理与版型。"
              className="min-h-[100px] rounded-xl px-3 py-2.5 text-sm focus-visible:ring-primary/15"
            />
          </div>

          <div className="grid gap-3 sm:grid-cols-2">
            <div>
              <label className="mb-1.5 block text-xs font-medium text-muted-foreground">服装类型</label>
              <Select
                value={formState.garmentType}
                disabled={isFormInteractionDisabled}
                onValueChange={(value) =>
                  onChange({ garmentType: value as TryOnFormState["garmentType"] })
                }
              >
                <SelectTrigger className="h-10 w-full rounded-xl px-3 focus-visible:ring-primary/15">
                  <SelectValue placeholder="选择服装类型" />
                </SelectTrigger>
                <SelectContent>
                  {garmentTypeOptions.map((option) => (
                    <SelectItem key={option.value} value={option.value}>
                      {option.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div>
              <label className="mb-1.5 block text-xs font-medium text-muted-foreground">生成策略</label>
              <Select
                value={formState.fitPriority}
                disabled={isFormInteractionDisabled}
                onValueChange={(value) =>
                  onChange({ fitPriority: value as TryOnFormState["fitPriority"] })
                }
              >
                <SelectTrigger className="h-10 w-full rounded-xl px-3 focus-visible:ring-primary/15">
                  <SelectValue placeholder="选择生成策略" />
                </SelectTrigger>
                <SelectContent>
                  {fitPriorityOptions.map((option) => (
                    <SelectItem key={option.value} value={option.value}>
                      {option.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>

          <div>
            <div className="mb-2 flex items-center justify-between text-xs">
              <label className="font-medium text-muted-foreground">服装保留强度</label>
              <Badge variant="secondary" className="bg-background/80 text-xs text-foreground">{formState.strength}%</Badge>
            </div>
            <Slider
              min={0}
              max={100}
              step={1}
              disabled={isFormInteractionDisabled}
              value={[formState.strength]}
              onValueChange={(value) => onChange({ strength: value[0] ?? 0 })}
              className="py-1.5"
            />
          </div>

          <div>
            <div className="mb-2 flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
              <Sparkles className="size-3.5 text-primary" />
              快速预设
            </div>
            <div className="flex flex-wrap gap-2">
              {tryOnPresets.map((preset) => (
                <Button
                  key={preset.id}
                  type="button"
                  variant="secondary"
                  size="sm"
                  disabled={isFormInteractionDisabled}
                  onClick={() => onApplyPreset(preset)}
                  className="rounded-xl bg-muted/60 text-xs shadow-none hover:bg-muted"
                >
                  {preset.title}
                </Button>
              ))}
            </div>
          </div>

        </CardContent>
        <CardFooter className="flex flex-col gap-3 rounded-b-3xl bg-transparent px-5 py-4">
          {statusMessage && (
            <p className="w-full text-xs text-muted-foreground">{statusMessage}</p>
          )}
          <Button
            type="button"
            size="lg"
            onClick={onGenerate}
            disabled={!canGenerate}
            className="w-full gap-2 rounded-2xl text-sm font-semibold"
          >
            <Zap className="size-4" />
            {submitLabel}
          </Button>
        </CardFooter>
      </Card>
    </div>
  )
}

type UploadFieldProps = {
  title: string
  description: string
  icon: ReactNode
  asset: SelectedImageAsset | null
  disabled?: boolean
  disabledReason?: "login" | "disabled" | "busy" | null
  onChange: (event: ChangeEvent<HTMLInputElement>) => void
  onPaste: (event: ClipboardEvent<HTMLDivElement>) => void
  presetOptions?: TryOnPresetModel[]
  selectedPresetId?: string | null
  onSelectPreset?: (preset: TryOnPresetModel) => void
  onOpenGallery?: () => void
}

function UploadField({
  title,
  description,
  icon,
  asset,
  disabled = false,
  disabledReason = null,
  onChange,
  onPaste,
  presetOptions = [],
  selectedPresetId = null,
  onSelectPreset,
  onOpenGallery,
}: UploadFieldProps) {
  const [presetDialogOpen, setPresetDialogOpen] = useState(false)
  const containerRef = useRef<HTMLDivElement | null>(null)
  const inputRef = useRef<HTMLInputElement | null>(null)
  const selectedPreset = presetOptions.find((preset) => preset.id === selectedPresetId) ?? null
  const overlayIcon = disabledReason === "login" ? (
    <LogIn className="size-4" />
  ) : disabledReason === "disabled" ? (
    <ShieldAlert className="size-4" />
  ) : disabledReason === "busy" ? (
    <LoaderCircle className="size-4 animate-spin" />
  ) : (
    <RefreshCw className="size-4" />
  )
  const overlayText = disabledReason === "login"
      ? "登录后可更换"
      : disabledReason === "disabled"
        ? "账号已禁用"
        : disabledReason === "busy"
          ? "生成中暂不可更换"
          : "更换图片"
  const emptyTitle = disabledReason === "login"
      ? `登录后上传${title}`
      : disabledReason === "disabled"
        ? `当前账号无法上传${title}`
        : disabledReason === "busy"
          ? `生成中暂不可更换${title}`
          : `点击或粘贴上传${title}`
  const emptyDescription = disabledReason === "login"
      ? "当前入口需登录后使用。"
      : disabledReason === "disabled"
        ? "当前账号已被禁用，如有需要请联系管理员。"
        : disabledReason === "busy"
          ? "请等待当前任务处理完成后再更换素材。"
          : `${description} 鼠标移入后支持 Cmd/Ctrl + V 粘贴上传。`

  const openFilePicker = () => {
    if (disabled) {
      return
    }

    inputRef.current?.click()
  }

  const handleMouseEnter = () => {
    if (disabled) {
      return
    }

    containerRef.current?.focus({ preventScroll: true })
  }

  const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (disabled) {
      return
    }

    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault()
      openFilePicker()
    }
  }

  return (
    <div className="min-w-0 flex flex-col gap-2">
      <div className="flex items-center gap-1.5 text-sm font-medium h-10">
        <span className="flex size-6 items-center justify-center rounded-lg bg-primary/10 text-primary">
          {icon}
        </span>
        {title}
        {(asset || (presetOptions.length > 0 && onSelectPreset) || onOpenGallery) && (
          <div className="ml-auto flex items-center gap-2">
            {onOpenGallery && (
              <Button
                type="button"
                size="sm"
                variant="secondary"
                disabled={disabled}
                onClick={(e) => { e.stopPropagation(); onOpenGallery() }}
                className="h-7 rounded-lg px-2.5 text-xs"
              >
                我的图库
              </Button>
            )}
            {presetOptions.length > 0 && onSelectPreset && (
              <Button
                type="button"
                size="sm"
                variant="secondary"
                disabled={disabled}
                onClick={() => setPresetDialogOpen(true)}
                className="h-7 rounded-lg px-2.5 text-xs"
              >
                选择预设
              </Button>
            )}
          </div>
        )}
      </div>
      <div
        ref={containerRef}
        className={cn(
          "group relative block overflow-hidden rounded-2xl focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/30 focus-visible:ring-offset-2",
          disabled ? "cursor-not-allowed opacity-75" : "cursor-pointer",
        )}
        role="button"
        tabIndex={disabled ? -1 : 0}
        aria-disabled={disabled}
        aria-label={`${title}上传区域，鼠标移入后可粘贴图片，点击或按回车可选择文件`}
        onMouseEnter={handleMouseEnter}
        onClick={openFilePicker}
        onPaste={onPaste}
        onKeyDown={handleKeyDown}
      >
        <input ref={inputRef} type="file" accept="image/*" className="hidden" onChange={onChange} disabled={disabled} />
        {asset ? (
          <div className="relative aspect-[3/4] overflow-hidden rounded-2xl">
            <img
              src={asset.previewUrl}
              alt={asset.name}
              className={cn(
                "h-full w-full object-contain",
                !disabled && "transition-transform duration-300 group-hover:scale-105",
              )}
            />
            <div
              className={cn(
                "absolute inset-0 flex flex-col items-center justify-center transition-colors duration-200",
                disabled ? "bg-black/30" : "bg-black/0 group-hover:bg-black/35",
              )}
            >
              <div
                className={cn(
                  "flex flex-col items-center gap-2 transition-all duration-200",
                  disabled
                    ? "translate-y-0 opacity-100"
                    : "translate-y-3 opacity-0 group-hover:translate-y-0 group-hover:opacity-100",
                )}
              >
                <span className="rounded-full bg-white/90 p-2.5 text-foreground shadow-sm">
                  {overlayIcon}
                </span>
                <span className="text-xs font-medium text-white drop-shadow">{overlayText}</span>
              </div>
            </div>
            <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/65 to-transparent px-3 pb-3 pt-8">
              <p className="truncate text-xs text-white/90">{asset.name}</p>
            </div>
          </div>
        ) : (
          <div
            className={cn(
              "flex aspect-[3/4] flex-col items-center justify-center gap-4 rounded-2xl",
              "border border-dashed border-border/50 bg-muted/35 p-6 text-center",
              disabled
                ? "border-border/40 bg-muted/20"
                : "transition-colors duration-200 hover:border-primary/35 hover:bg-primary/5",
            )}
          >
            <div className="rounded-2xl bg-background/90 p-4 shadow-[0_8px_24px_rgba(15,23,42,0.06)] transition-shadow group-hover:shadow-[0_12px_28px_rgba(15,23,42,0.08)]">
              <ImagePlus className="size-7 text-muted-foreground transition-colors group-hover:text-primary" />
            </div>
            <div className="space-y-1">
              <p className="text-sm font-medium">{emptyTitle}</p>
              <p className="text-xs leading-relaxed text-muted-foreground">{emptyDescription}</p>
            </div>
          </div>
        )}
      </div>
      {presetOptions.length > 0 && onSelectPreset && (
        <Dialog open={presetDialogOpen} onOpenChange={setPresetDialogOpen}>
          <DialogContent className="max-w-5xl overflow-hidden rounded-3xl p-5 sm:p-6">
            <DialogHeader>
              <DialogTitle>选择预设模特</DialogTitle>
              <DialogDescription>
                {selectedPreset
                  ? `当前已选：${selectedPreset.title}。你也可以在这里切换其他预设模特。`
                  : "选中后会直接作为当前模特图使用，生成时仍会走现有上传流程。"}
              </DialogDescription>
            </DialogHeader>

            <div className="max-h-[65vh] overflow-y-auto pr-1">
              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
                {presetOptions.map((preset) => {
                  const isSelected = selectedPresetId === preset.id

                  return (
                    <button
                      key={preset.id}
                      type="button"
                      onClick={() => {
                        onSelectPreset(preset)
                        setPresetDialogOpen(false)
                      }}
                      className={cn(
                        "group overflow-hidden rounded-2xl border bg-card text-left transition-colors",
                        "hover:border-primary/40 hover:bg-primary/5",
                        isSelected && "border-primary/45 bg-primary/5 ring-1 ring-primary/20",
                      )}
                    >
                      <div className="aspect-[4/5] overflow-hidden bg-muted/30">
                        <img
                          src={preset.previewUrl}
                          alt={preset.title}
                          className="h-full w-full object-contain transition-transform duration-300 group-hover:scale-[1.02]"
                        />
                      </div>
                      <div className="flex items-center justify-between gap-2 px-3 py-2.5">
                        <p className="truncate text-xs font-medium text-foreground">{preset.title}</p>
                        {isSelected && <Badge className="rounded-lg text-[10px]">已选中</Badge>}
                      </div>
                    </button>
                  )
                })}
              </div>
            </div>
          </DialogContent>
        </Dialog>
      )}
    </div>
  )
}