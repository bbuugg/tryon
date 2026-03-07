import { CheckCircle2, LoaderCircle, Sparkles } from "lucide-react"

import { SectionCard } from "@/shared/ui/section-card"
import { cn } from "@/lib/utils"

import { fitPriorityLabels, garmentTypeLabels } from "../data/mock"
import type {
  PreviewState,
  SelectedImageAsset,
  TryOnFormState,
} from "../types"

type PreviewPanelProps = {
  formState: TryOnFormState
  modelAsset: SelectedImageAsset | null
  garmentAsset: SelectedImageAsset | null
  preview: PreviewState
  history: string[]
}

export function PreviewPanel({
  formState,
  modelAsset,
  garmentAsset,
  preview,
  history,
}: PreviewPanelProps) {
  return (
    <div className="space-y-4 xl:sticky xl:top-4">
      <SectionCard
        title="预览区域"
        description="这里将来可以接入真实生成结果、对比视图和下载能力。"
        action={<StatusBadge status={preview.status} />}
      >
        <div className="space-y-4">
          <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-1 2xl:grid-cols-2">
            <AssetCard title="模特素材" asset={modelAsset} />
            <AssetCard title="服装素材" asset={garmentAsset} />
          </div>

          <div className="rounded-3xl border bg-muted/40 p-4">
            <div className="flex items-center gap-2 text-sm font-medium">
              <Sparkles className="size-4 text-primary" />
              试穿结果
            </div>
            <div className="mt-4 rounded-2xl border bg-background p-4">
              <div className="flex items-center gap-2 text-sm text-muted-foreground">
                {preview.status === "generating" ? (
                  <LoaderCircle className="size-4 animate-spin" />
                ) : (
                  <CheckCircle2 className="size-4 text-primary" />
                )}
                {preview.status === "generating" ? "正在模拟生成流程..." : "已准备好接真实接口"}
              </div>
              <p className="mt-3 text-sm leading-6 text-foreground/85">{preview.summary}</p>
            </div>
          </div>
        </div>
      </SectionCard>

      <SectionCard title="本次配置" description="当前输入参数摘要。">
        <dl className="space-y-3 text-sm">
          <Row label="服装类型" value={garmentTypeLabels[formState.garmentType]} />
          <Row label="生成策略" value={fitPriorityLabels[formState.fitPriority]} />
          <Row label="保留强度" value={`${formState.strength}%`} />
          <Row
            label="最近生成"
            value={preview.lastGeneratedAt ? preview.lastGeneratedAt : "尚未生成"}
          />
        </dl>
      </SectionCard>

      <SectionCard title="最近记录" description="后续可替换为服务端历史结果。">
        <div className="space-y-2 text-sm text-muted-foreground">
          {history.length > 0 ? (
            history.map((entry) => (
              <div key={entry} className="rounded-2xl border bg-background px-3 py-2">
                {entry}
              </div>
            ))
          ) : (
            <div className="rounded-2xl border border-dashed px-3 py-4 text-center">
              生成后会在这里沉淀试穿版本记录。
            </div>
          )}
        </div>
      </SectionCard>
    </div>
  )
}

function StatusBadge({ status }: Pick<PreviewState, "status">) {
  const text =
    status === "idle" ? "待生成" : status === "generating" ? "生成中" : "已完成"

  return (
    <span
      className={cn(
        "rounded-full px-3 py-1 text-xs",
        status === "ready" && "bg-primary/12 text-primary",
        status === "generating" && "bg-secondary text-secondary-foreground",
        status === "idle" && "bg-muted text-muted-foreground",
      )}
    >
      {text}
    </span>
  )
}

function AssetCard({ title, asset }: { title: string; asset: SelectedImageAsset | null }) {
  return (
    <div className="overflow-hidden rounded-3xl border bg-background">
      <div className="flex items-center justify-between border-b px-4 py-3 text-sm">
        <span className="font-medium">{title}</span>
        <span className="truncate text-xs text-muted-foreground">{asset?.name ?? "未上传"}</span>
      </div>
      <div className="aspect-[4/5] bg-muted/40">
        {asset ? (
          <img src={asset.previewUrl} alt={asset.name} className="h-full w-full object-cover" />
        ) : (
          <div className="flex h-full items-center justify-center px-4 text-center text-sm text-muted-foreground">
            上传图片后即可在这里预览。
          </div>
        )}
      </div>
    </div>
  )
}

function Row({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-center justify-between gap-3 rounded-2xl bg-muted/45 px-3 py-2">
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="font-medium">{value}</dd>
    </div>
  )
}