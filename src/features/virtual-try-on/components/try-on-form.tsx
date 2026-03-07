import type { ChangeEvent, ReactNode } from "react"
import { ImagePlus, Shirt, Sparkles, UserRound } from "lucide-react"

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
import { Slider } from "@/components/ui/slider"
import { Textarea } from "@/components/ui/textarea"

import {
  fitPriorityOptions,
  garmentTypeOptions,
  tryOnPresets,
} from "../data/mock"
import type {
  ProviderCatalogState,
  TryOnProviderOption,
  SelectedImageAsset,
  TryOnFormState,
  TryOnPreset,
} from "../types"

type TryOnFormProps = {
  formState: TryOnFormState
  catalogState: ProviderCatalogState
  providerOptions: TryOnProviderOption[]
  modelOptions: TryOnProviderOption["models"]
  modelAsset: SelectedImageAsset | null
  garmentAsset: SelectedImageAsset | null
  isGenerating: boolean
  submitLabel: string
  statusMessage?: string
  onChange: (patch: Partial<TryOnFormState>) => void
  onAssetChange: (slot: "model" | "garment", file: File | null) => void
  onApplyPreset: (preset: TryOnPreset) => void
  onGenerate: () => void
}

export function TryOnForm({
  formState,
  catalogState,
  providerOptions,
  modelOptions,
  modelAsset,
  garmentAsset,
  isGenerating,
  submitLabel,
  statusMessage,
  onChange,
  onAssetChange,
  onApplyPreset,
  onGenerate,
}: TryOnFormProps) {
  const isCatalogReady = catalogState.status === "ready"
  const canGenerate =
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

  return (
    <div className="space-y-4">
      <Card className="rounded-3xl border-border/80 shadow-sm">
        <CardHeader>
          <div className="flex items-start justify-between gap-3">
            <div>
              <CardTitle>AI 试穿工作台</CardTitle>
              <CardDescription>
                左边切功能，中间配置输入，右边查看试穿预览。
              </CardDescription>
            </div>
            <Badge variant="secondary">MVP</Badge>
          </div>
        </CardHeader>
        <CardContent>
        <div className="grid gap-3 lg:grid-cols-2">
          <UploadField
            title="模特图"
            description="建议上传正面、半身或全身清晰照片。"
            icon={<UserRound className="size-4" />}
            asset={modelAsset}
            onChange={handleFileInput("model")}
          />
          <UploadField
            title="服装图"
            description="建议白底平铺图或人台图，利于服装对齐。"
            icon={<Shirt className="size-4" />}
            asset={garmentAsset}
            onChange={handleFileInput("garment")}
          />
        </div>
        </CardContent>
      </Card>

      <Card className="rounded-3xl border-border/80 shadow-sm">
        <CardHeader>
          <CardTitle>生成参数</CardTitle>
          <CardDescription>先用基础参数完成第一版试穿。</CardDescription>
        </CardHeader>
        <CardContent className="space-y-5">
          {catalogState.status === "loading" && (
            <p className="text-sm text-muted-foreground">正在加载 AI 服务商列表...</p>
          )}
          {catalogState.status === "error" && (
            <p className="text-sm text-destructive">
              {catalogState.message}，请刷新页面重试。
            </p>
          )}
          {catalogState.status === "empty" && (
            <p className="text-sm text-muted-foreground">
              暂无可用的 AI 服务商，请联系管理员在后台启用。
            </p>
          )}
          {isCatalogReady && (
            <div className="grid gap-4 lg:grid-cols-2">
              <div>
                <label className="mb-2 block text-sm font-medium">AI 服务商</label>
                <Select
                  value={formState.providerKey}
                  disabled={isGenerating}
                  onValueChange={(value) => onChange({ providerKey: value })}
                >
                  <SelectTrigger className="h-11 w-full rounded-2xl bg-background px-4">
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
                <label className="mb-2 block text-sm font-medium">AI 模型</label>
                <Select
                  value={formState.modelKey}
                  disabled={isGenerating || modelOptions.length === 0}
                  onValueChange={(value) => onChange({ modelKey: value })}
                >
                  <SelectTrigger className="h-11 w-full rounded-2xl bg-background px-4">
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
            <label className="mb-2 block text-sm font-medium">试穿要求</label>
            <Textarea
              value={formState.prompt}
              disabled={isGenerating}
              onChange={(event) => onChange({ prompt: event.target.value })}
              rows={5}
              placeholder="例如：保持人物脸部和姿态不变，让服装自然贴合身体，保留服装纹理与版型。"
              className="min-h-32 rounded-2xl bg-background px-4 py-3"
            />
          </div>

          <div className="grid gap-4 lg:grid-cols-2">
            <div>
              <label className="mb-2 block text-sm font-medium">服装类型</label>
              <Select
                value={formState.garmentType}
                disabled={isGenerating}
                onValueChange={(value) =>
                  onChange({ garmentType: value as TryOnFormState["garmentType"] })
                }
              >
                <SelectTrigger className="h-11 w-full rounded-2xl bg-background px-4">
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
              <label className="mb-2 block text-sm font-medium">生成策略</label>
              <Select
                value={formState.fitPriority}
                disabled={isGenerating}
                onValueChange={(value) =>
                  onChange({ fitPriority: value as TryOnFormState["fitPriority"] })
                }
              >
                <SelectTrigger className="h-11 w-full rounded-2xl bg-background px-4">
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
            <div className="mb-2 flex items-center justify-between text-sm">
              <label className="font-medium">服装保留强度</label>
              <Badge variant="outline">{formState.strength}%</Badge>
            </div>
            <Slider
              min={0}
              max={100}
              step={1}
              disabled={isGenerating}
              value={[formState.strength]}
              onValueChange={(value) => onChange({ strength: value[0] ?? 0 })}
              className="py-2"
            />
          </div>

          <div>
            <div className="mb-3 flex items-center gap-2 text-sm font-medium">
              <Sparkles className="size-4 text-primary" />
              快速预设
            </div>
            <div className="flex flex-wrap gap-2">
              {tryOnPresets.map((preset) => (
                <Button
                  key={preset.id}
                  type="button"
                  variant="outline"
                  disabled={isGenerating}
                  onClick={() => onApplyPreset(preset)}
                >
                  {preset.title}
                </Button>
              ))}
            </div>
          </div>

        </CardContent>
        <CardFooter className="flex flex-wrap items-center justify-between gap-3 rounded-b-3xl border-t bg-muted/55 text-sm text-muted-foreground">
            <p>{statusMessage ?? "先上传两张素材图，再生成首版 AI 试穿预览。"}</p>
            <Button type="button" size="lg" onClick={onGenerate} disabled={!canGenerate}>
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
  onChange: (event: ChangeEvent<HTMLInputElement>) => void
}

function UploadField({ title, description, icon, asset, onChange }: UploadFieldProps) {
  const badgeText = asset?.uploadedFileUrl ? "已上传" : asset ? "已选择" : "待上传"

  return (
    <label className="group block cursor-pointer rounded-2xl border border-dashed p-4 transition hover:border-primary hover:bg-muted/50">
      <input type="file" accept="image/*" className="hidden" onChange={onChange} />
      <div className="flex items-start gap-3">
        <span className="rounded-2xl bg-secondary p-2 text-secondary-foreground">{icon}</span>
        <div className="min-w-0 flex-1">
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2 font-medium">
              {title}
              <ImagePlus className="size-4 text-muted-foreground transition group-hover:text-primary" />
            </div>
            <Badge variant={asset ? "secondary" : "outline"}>
              {badgeText}
            </Badge>
          </div>
          <p className="mt-1 text-sm text-muted-foreground">{description}</p>
          <p className="mt-3 truncate text-sm text-foreground/80">
            {asset ? asset.name : "点击上传图片"}
          </p>
        </div>
      </div>
    </label>
  )
}