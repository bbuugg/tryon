import { AlertCircle, CheckCircle2, Clock, LoaderCircle, Sparkles } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { cn } from "@/lib/utils"

import type {
  PreviewState,
  SelectedImageAsset,
  TryOnTaskListItem,
} from "../types"

type PreviewPanelProps = {
  modelAsset: SelectedImageAsset | null
  garmentAsset: SelectedImageAsset | null
  preview: PreviewState
  history: TryOnTaskListItem[]
}

export function PreviewPanel({
  modelAsset,
  garmentAsset,
  preview,
  history,
}: PreviewPanelProps) {
  const isBusy =
    preview.status === "uploading" ||
    preview.status === "queued" ||
    preview.status === "generating"

  return (
    <div className="space-y-4 xl:sticky xl:top-[72px]">
      {/* Main result card */}
      <Card className="overflow-hidden rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)] backdrop-blur-sm">
        <CardHeader className="pb-3">
          <div className="flex items-center justify-between gap-3">
            <div className="flex items-center gap-2">
              <Sparkles className="size-4 text-primary" />
              <CardTitle className="text-base">试穿结果</CardTitle>
            </div>
            <StatusBadge status={preview.status} />
          </div>
        </CardHeader>
        <CardContent className="space-y-3 pb-4">
          {/* Input thumbnails row */}
          <div className="grid grid-cols-2 gap-2">
            <AssetThumb title="模特" asset={modelAsset} />
            <AssetThumb title="服装" asset={garmentAsset} />
          </div>

          {/* Result image — primary focus */}
          <div className="relative overflow-hidden rounded-2xl bg-muted/30 shadow-[inset_0_0_0_1px_rgba(15,23,42,0.04)]">
            {preview.resultImageUrl ? (
              <img
                src={preview.resultImageUrl}
                alt="AI试穿结果"
                className="aspect-[3/4] w-full object-cover"
              />
            ) : (
              <div className="flex aspect-[3/4] flex-col items-center justify-center gap-3 p-6 text-center">
                {isBusy ? (
                  <LoaderCircle className="size-10 animate-spin text-primary/60" />
                ) : preview.status === "failed" ? (
                  <AlertCircle className="size-10 text-destructive/70" />
                ) : (
                  <CheckCircle2 className="size-10 text-muted-foreground/40" />
                )}
                <div className="space-y-1">
                  <p className="text-sm font-medium text-foreground/70">
                    {getPreviewHeading(preview)}
                  </p>
                  <p className="text-xs leading-relaxed text-muted-foreground">
                    {preview.summary}
                  </p>
                </div>
                {preview.taskNo && (
                  <p className="text-xs text-muted-foreground/60">
                    任务编号：{preview.taskNo}
                  </p>
                )}
              </div>
            )}
            {/* Overlay for summary when result exists */}
            {preview.resultImageUrl && preview.summary && (
              <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/70 to-transparent px-4 pb-4 pt-10">
                <p className="text-xs leading-relaxed text-white/90">{preview.summary}</p>
              </div>
            )}
          </div>
        </CardContent>
      </Card>

      {/* History card */}
      <Card className="rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)] backdrop-blur-sm">
        <CardHeader className="pb-3">
          <div className="flex items-center gap-2">
            <Clock className="size-4 text-muted-foreground" />
            <CardTitle className="text-base">最近记录</CardTitle>
          </div>
        </CardHeader>
        <CardContent className="space-y-2 pb-4">
          {history.length > 0 ? (
            history.map((entry) => (
              <div
                key={entry.taskId}
                className="flex items-start gap-3 overflow-hidden rounded-2xl bg-muted/35 p-3"
              >
                {/* Thumbnail */}
                <div className="aspect-[3/4] w-14 shrink-0 overflow-hidden rounded-xl bg-muted">
                  {entry.resultImageUrl ? (
                    <img
                      src={entry.resultImageUrl}
                      alt={entry.taskNo}
                      className="h-full w-full object-cover"
                    />
                  ) : entry.modelImageUrl ? (
                    <img
                      src={entry.modelImageUrl}
                      alt={entry.taskNo}
                      className="h-full w-full object-cover opacity-50"
                    />
                  ) : (
                    <div className="flex h-full items-center justify-center">
                      <Sparkles className="size-4 text-muted-foreground/40" />
                    </div>
                  )}
                </div>
                {/* Info */}
                <div className="min-w-0 flex-1 space-y-1">
                  <div className="flex items-center justify-between gap-2">
                    <span className="truncate text-xs font-medium text-foreground">
                      {entry.taskNo}
                    </span>
                    <Badge
                      variant="secondary"
                      className={cn(
                        "shrink-0 border-transparent text-xs",
                        entry.status === "succeeded" && "bg-primary/12 text-primary",
                        entry.status === "failed" && "bg-destructive/12 text-destructive",
                      )}
                    >
                      {getHistoryStatusText(entry.status)}
                    </Badge>
                  </div>
                  <p className="line-clamp-2 text-xs text-muted-foreground">{entry.prompt}</p>
                  <p className="text-xs text-muted-foreground/60">
                    {entry.finishedAt || entry.createdAt || "刚刚创建"}
                  </p>
                </div>
              </div>
            ))
          ) : (
            <div className="rounded-2xl bg-muted/35 px-3 py-6 text-center text-xs text-muted-foreground">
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

function AssetThumb({ title, asset }: { title: string; asset: SelectedImageAsset | null }) {
  return (
    <div className="overflow-hidden rounded-2xl bg-muted/30 shadow-[inset_0_0_0_1px_rgba(15,23,42,0.04)]">
      <div className="flex items-center justify-between px-2.5 py-1.5">
        <span className="text-xs font-medium text-muted-foreground">{title}</span>
        <Badge variant={asset ? "secondary" : "outline"} className="max-w-[80px] truncate text-xs">
          {asset ? "已选择" : "待上传"}
        </Badge>
      </div>
      <div className="aspect-[3/4] bg-muted/40">
        {asset ? (
          <img src={asset.previewUrl} alt={asset.name} className="h-full w-full object-cover" />
        ) : (
          <div className="flex h-full items-center justify-center text-xs text-muted-foreground/50">
            未上传
          </div>
        )}
      </div>
    </div>
  )
}