import type { ChangeEvent, ReactNode } from "react"
import { ImagePlus, Shirt, Sparkles, UserRound } from "lucide-react"

import { Button } from "@/components/ui/button"
import { SectionCard } from "@/shared/ui/section-card"

import {
  fitPriorityOptions,
  garmentTypeOptions,
  tryOnPresets,
} from "../data/mock"
import type {
  SelectedImageAsset,
  TryOnFormState,
  TryOnPreset,
} from "../types"

type TryOnFormProps = {
  formState: TryOnFormState
  modelAsset: SelectedImageAsset | null
  garmentAsset: SelectedImageAsset | null
  isGenerating: boolean
  onChange: (patch: Partial<TryOnFormState>) => void
  onAssetChange: (slot: "model" | "garment", file: File | null) => void
  onApplyPreset: (preset: TryOnPreset) => void
  onGenerate: () => void
}

export function TryOnForm({
  formState,
  modelAsset,
  garmentAsset,
  isGenerating,
  onChange,
  onAssetChange,
  onApplyPreset,
  onGenerate,
}: TryOnFormProps) {
  const canGenerate =
    Boolean(modelAsset && garmentAsset) && Boolean(formState.prompt.trim()) && !isGenerating

  const handleFileInput =
    (slot: "model" | "garment") =>
    (event: ChangeEvent<HTMLInputElement>) => {
      onAssetChange(slot, event.target.files?.[0] ?? null)
      event.target.value = ""
    }

  return (
    <div className="space-y-4">
      <SectionCard
        title="AI 试穿工作台"
        description="左边切功能，中间配置输入，右边查看试穿预览。"
        action={
          <span className="rounded-full bg-secondary px-3 py-1 text-xs text-secondary-foreground">
            MVP
          </span>
        }
      >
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
      </SectionCard>

      <SectionCard title="生成参数" description="先用基础参数完成第一版试穿。">
        <div className="space-y-5">
          <div>
            <label className="mb-2 block text-sm font-medium">试穿要求</label>
            <textarea
              value={formState.prompt}
              onChange={(event) => onChange({ prompt: event.target.value })}
              rows={5}
              placeholder="例如：保持人物脸部和姿态不变，让服装自然贴合身体，保留服装纹理与版型。"
              className="w-full rounded-2xl border bg-background px-4 py-3 text-sm outline-none transition focus:border-primary"
            />
          </div>

          <div className="grid gap-4 lg:grid-cols-2">
            <div>
              <label className="mb-2 block text-sm font-medium">服装类型</label>
              <select
                value={formState.garmentType}
                onChange={(event) =>
                  onChange({ garmentType: event.target.value as TryOnFormState["garmentType"] })
                }
                className="h-11 w-full rounded-2xl border bg-background px-4 text-sm outline-none transition focus:border-primary"
              >
                {garmentTypeOptions.map((option) => (
                  <option key={option.value} value={option.value}>
                    {option.label}
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label className="mb-2 block text-sm font-medium">生成策略</label>
              <select
                value={formState.fitPriority}
                onChange={(event) =>
                  onChange({ fitPriority: event.target.value as TryOnFormState["fitPriority"] })
                }
                className="h-11 w-full rounded-2xl border bg-background px-4 text-sm outline-none transition focus:border-primary"
              >
                {fitPriorityOptions.map((option) => (
                  <option key={option.value} value={option.value}>
                    {option.label}
                  </option>
                ))}
              </select>
            </div>
          </div>

          <div>
            <div className="mb-2 flex items-center justify-between text-sm">
              <label className="font-medium">服装保留强度</label>
              <span className="text-muted-foreground">{formState.strength}%</span>
            </div>
            <input
              type="range"
              min={0}
              max={100}
              value={formState.strength}
              onChange={(event) => onChange({ strength: Number(event.target.value) })}
              className="w-full accent-primary"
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
                  onClick={() => onApplyPreset(preset)}
                >
                  {preset.title}
                </Button>
              ))}
            </div>
          </div>

          <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl bg-muted/60 p-4 text-sm text-muted-foreground">
            <p>先上传两张素材图，再生成首版 AI 试穿预览。</p>
            <Button type="button" size="lg" onClick={onGenerate} disabled={!canGenerate}>
              {isGenerating ? "正在生成..." : "生成试穿效果"}
            </Button>
          </div>
        </div>
      </SectionCard>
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
  return (
    <label className="group block cursor-pointer rounded-2xl border border-dashed p-4 transition hover:border-primary hover:bg-muted/50">
      <input type="file" accept="image/*" className="hidden" onChange={onChange} />
      <div className="flex items-start gap-3">
        <span className="rounded-2xl bg-secondary p-2 text-secondary-foreground">{icon}</span>
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2 font-medium">
            {title}
            <ImagePlus className="size-4 text-muted-foreground transition group-hover:text-primary" />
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