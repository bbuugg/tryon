import { AlertCircle, CheckCircle2, LoaderCircle, Sparkles } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { cn } from "@/lib/utils"

import { fitPriorityLabels, garmentTypeLabels } from "../data/mock"
import type {
  PreviewState,
  SelectedImageAsset,
  TryOnTaskListItem,
  TryOnFormState,
} from "../types"

type PreviewPanelProps = {
  formState: TryOnFormState
  modelAsset: SelectedImageAsset | null
  garmentAsset: SelectedImageAsset | null
  preview: PreviewState
  history: TryOnTaskListItem[]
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
      <Card className="rounded-3xl border-border/80 shadow-sm">
        <CardHeader>
          <div className="flex items-start justify-between gap-3">
            <div>
              <CardTitle>预览区域</CardTitle>
              <CardDescription>
                这里将来可以接入真实生成结果、对比视图和下载能力。
              </CardDescription>
            </div>
            <StatusBadge status={preview.status} />
          </div>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-2">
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
                {preview.status === "uploading" || preview.status === "queued" || preview.status === "generating" ? (
                  <LoaderCircle className="size-4 animate-spin" />
                ) : preview.status === "failed" ? (
                  <AlertCircle className="size-4 text-destructive" />
                ) : (
                  <CheckCircle2 className="size-4 text-primary" />
                )}
                {getPreviewHeading(preview)}
              </div>
              <p className="mt-3 text-sm leading-6 text-foreground/85">{preview.summary}</p>
              {preview.taskNo ? (
                <p className="mt-2 text-xs text-muted-foreground">任务编号：{preview.taskNo}</p>
              ) : null}
              {preview.resultImageUrl ? (
                <div className="mt-4 overflow-hidden rounded-2xl border bg-muted/30">
                  <img
                    src={preview.resultImageUrl}
                    alt="AI试穿结果"
                    className="aspect-[4/5] w-full object-cover"
                  />
                </div>
              ) : null}
            </div>
          </div>
        </CardContent>
      </Card>

      <Card className="rounded-3xl border-border/80 shadow-sm">
        <CardHeader>
          <CardTitle>本次配置</CardTitle>
          <CardDescription>当前输入参数摘要。</CardDescription>
        </CardHeader>
        <CardContent>
        <dl className="space-y-3 text-sm">
          <Row label="AI 服务商" value={formState.providerKey} />
          <Row label="AI 模型" value={formState.modelKey} />
          <Row label="服装类型" value={garmentTypeLabels[formState.garmentType]} />
          <Row label="生成策略" value={fitPriorityLabels[formState.fitPriority]} />
          <Row label="保留强度" value={`${formState.strength}%`} />
          <Row
            label="最近生成"
            value={preview.lastGeneratedAt ? preview.lastGeneratedAt : "尚未生成"}
          />
        </dl>
        </CardContent>
      </Card>

      <Card className="rounded-3xl border-border/80 shadow-sm">
        <CardHeader>
          <CardTitle>最近记录</CardTitle>
          <CardDescription>后续可替换为服务端历史结果。</CardDescription>
        </CardHeader>
        <CardContent className="space-y-2 text-sm text-muted-foreground">
          {history.length > 0 ? (
            history.map((entry) => (
              <div key={entry.taskId} className="rounded-2xl border bg-background px-3 py-3">
                <div className="flex items-center justify-between gap-3 text-foreground">
                  <span className="font-medium">{entry.taskNo}</span>
                  <Badge variant="outline">{getHistoryStatusText(entry.status)}</Badge>
                </div>
                <p className="mt-2 line-clamp-2 text-sm text-muted-foreground">{entry.prompt}</p>
                <p className="mt-2 text-xs text-muted-foreground">
                  服务商 / 模型：{entry.providerKey} / {entry.modelKey}
                </p>
                <p className="mt-2 text-xs text-muted-foreground">
                  {entry.finishedAt || entry.createdAt || "刚刚创建"}
                </p>
              </div>
            ))
          ) : (
            <div className="rounded-2xl border border-dashed px-3 py-4 text-center">
              生成后会在这里沉淀试穿版本记录。
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

function StatusBadge({ status }: Pick<PreviewState, "status">) {
  const text =
    status === "idle"
      ? "待生成"
      : status === "uploading"
        ? "上传中"
        : status === "queued"
          ? "排队中"
          : status === "generating"
            ? "生成中"
            : status === "failed"
              ? "失败"
              : "已完成"

  return (
    <Badge
      className={cn(
        status === "ready" && "bg-primary/12 text-primary",
        status === "failed" && "bg-destructive/12 text-destructive",
        status === "generating" && "bg-secondary text-secondary-foreground",
        status === "uploading" && "bg-secondary text-secondary-foreground",
        status === "queued" && "bg-secondary text-secondary-foreground",
        status === "idle" && "bg-muted text-muted-foreground",
      )}
    >
      {text}
    </Badge>
  )
}

function getPreviewHeading(preview: PreviewState) {
  switch (preview.status) {
    case "uploading":
      return "正在上传素材..."
    case "queued":
      return "任务已进入 RabbitMQ 队列..."
    case "generating":
      return "RabbitMQ worker 正在执行试衣生成..."
    case "failed":
      return "试衣任务执行失败"
    case "ready":
      return "试衣结果已生成"
    default:
      return "等待创建试衣任务"
  }
}

function getHistoryStatusText(status: TryOnTaskListItem["status"]) {
  switch (status) {
    case "pending":
      return "排队中"
    case "processing":
      return "生成中"
    case "succeeded":
      return "已完成"
    case "failed":
      return "失败"
  }
}

function AssetCard({ title, asset }: { title: string; asset: SelectedImageAsset | null }) {
  return (
    <Card className="overflow-hidden rounded-3xl border-border/80 bg-background py-0 shadow-none">
      <CardHeader className="border-b py-3">
        <div className="flex items-center justify-between gap-2 text-sm">
          <CardTitle className="text-sm font-medium">{title}</CardTitle>
          <Badge variant={asset ? "secondary" : "outline"} className="max-w-28 truncate">
            {asset?.name ?? "未上传"}
          </Badge>
        </div>
      </CardHeader>
      <CardContent className="px-0">
      <div className="aspect-[4/5] bg-muted/40">
        {asset ? (
          <img src={asset.previewUrl} alt={asset.name} className="h-full w-full object-cover" />
        ) : (
          <div className="flex h-full items-center justify-center px-4 text-center text-sm text-muted-foreground">
            上传图片后即可在这里预览。
          </div>
        )}
      </div>
      </CardContent>
    </Card>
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