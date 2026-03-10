import type { ReactNode } from "react"

import {
  AlertCircle,
  ChevronLeft,
  ChevronRight,
  CheckCircle2,
  Clock,
  LoaderCircle,
  RotateCw,
  RefreshCw,
  Share2,
  Sparkles,
  X,
  ZoomIn,
  ZoomOut,
} from "lucide-react"
import { PhotoProvider, PhotoView } from "react-photo-view"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Switch } from "@/components/ui/switch"
import { cn } from "@/lib/utils"

import type {
  PreviewState,
  TryOnTaskListItem,
} from "../types"

type PreviewPanelProps = {
  preview: PreviewState
  title?: string
  sticky?: boolean
  fullHeight?: boolean
  className?: string
}

export function PreviewPanel({
  preview,
  title = "试衣结果",
  sticky = true,
  fullHeight = true,
  className,
}: PreviewPanelProps) {
  const isBusy =
    preview.status === "uploading" ||
    preview.status === "queued" ||
    preview.status === "generating"
  const queueHeading =
    preview.status === "queued"
      ? preview.queuePosition && preview.queuePosition > 0
        ? `排队等待中（第 ${preview.queuePosition} 位）`
        : "排队等待中..."
      : null
  const queueSummary =
    preview.status === "queued"
      ? preview.queuePosition && preview.queuePosition > 0
        ? `前方还有 ${Math.max(preview.aheadCount ?? 0, 0)} 个任务，请等待。`
        : "任务已进入队列，即将开始生成。"
      : null

  return (
    <div className={cn(sticky && "xl:sticky xl:top-30 xl:self-start", className)}>
      <Card className={cn(
        "overflow-hidden rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)] backdrop-blur-sm",
        fullHeight && "xl:flex xl:h-[calc(100dvh-8rem)] xl:flex-col",
      )}>
        <CardHeader className="pb-3">
          <div className="flex items-center justify-between gap-3">
            <div className="flex items-center gap-2">
              <Sparkles className="size-4 text-primary" />
              <CardTitle className="text-base">{title}</CardTitle>
            </div>
            <StatusBadge status={preview.status} />
          </div>
        </CardHeader>
        <CardContent className={cn("space-y-3 pb-4", fullHeight && "xl:flex xl:min-h-0 xl:flex-1 xl:flex-col")}>
          {/* Result image — primary focus */}
          <div className={cn(
            "relative overflow-hidden rounded-2xl bg-muted/30 shadow-[inset_0_0_0_1px_rgba(15,23,42,0.04)]",
            fullHeight && "xl:min-h-0 xl:flex-1",
          )}>
            {preview.resultImageUrl ? (
              <PhotoProvider
                className="try-on-photo-preview"
                maskOpacity={0.96}
                photoClosable={false}
                toolbarRender={({ scale, onScale, rotate, onRotate, onClose }) => (
                  <div className="pointer-events-auto absolute left-1/2 top-3 z-20 flex -translate-x-1/2 items-center gap-1 rounded-full border border-white/12 bg-black/50 p-1.5 shadow-[0_10px_30px_rgba(0,0,0,0.28)] backdrop-blur-md">
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-sm"
                      className="rounded-full border-0 bg-transparent text-white/88 shadow-none hover:bg-white/12 hover:text-white"
                      onClick={(event) => {
                        event.stopPropagation()
                        onScale(clampPreviewScale(scale - PREVIEW_SCALE_STEP))
                      }}
                      aria-label="缩小预览"
                    >
                      <ZoomOut className="size-4" />
                    </Button>
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-sm"
                      className="rounded-full border-0 bg-transparent text-white/88 shadow-none hover:bg-white/12 hover:text-white"
                      onClick={(event) => {
                        event.stopPropagation()
                        onScale(clampPreviewScale(scale + PREVIEW_SCALE_STEP))
                      }}
                      aria-label="放大预览"
                    >
                      <ZoomIn className="size-4" />
                    </Button>
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-sm"
                      className="rounded-full border-0 bg-transparent text-white/88 shadow-none hover:bg-white/12 hover:text-white"
                      onClick={(event) => {
                        event.stopPropagation()
                        onRotate(rotate + 90)
                      }}
                      aria-label="顺时针旋转 90 度"
                    >
                      <RotateCw className="size-4" />
                    </Button>
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      className="rounded-full border-0 bg-transparent px-3 text-white/88 shadow-none hover:bg-white/12 hover:text-white"
                      onClick={(event) => {
                        event.stopPropagation()
                        onScale(1)
                        onRotate(0)
                      }}
                    >
                      重置
                    </Button>
                    <div className="mx-1 h-5 w-px bg-white/12" />
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-sm"
                      className="rounded-full border-0 bg-transparent text-white/88 shadow-none hover:bg-white/12 hover:text-white"
                      onClick={(event) => {
                        event.stopPropagation()
                        onClose(event)
                      }}
                      aria-label="关闭预览"
                    >
                      <X className="size-4" />
                    </Button>
                  </div>
                )}
              >
                <PhotoView src={preview.resultImageUrl}>
                  <button
                    type="button"
                    className="group relative block h-full w-full cursor-zoom-in text-left"
                    aria-label="预览试衣结果大图"
                  >
                    <img
                      src={preview.resultImageUrl}
                      alt="AI试衣结果"
                      className={cn(
                        "aspect-[3/4] w-full object-contain transition-transform duration-300 group-hover:scale-[1.01]",
                        fullHeight && "xl:h-full xl:aspect-auto",
                      )}
                    />
                    <div className="absolute right-3 top-3 inline-flex items-center gap-1 rounded-full bg-background/88 px-2.5 py-1 text-[11px] font-medium text-foreground shadow-sm backdrop-blur-sm">
                      <ZoomIn className="size-3.5" />
                      点击预览
                    </div>
                    {/* Overlay for summary when result exists */}
                    {preview.summary && (
                      <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/70 to-transparent px-4 pb-4 pt-10">
                        <p className="text-xs leading-relaxed text-white/90">{preview.summary}</p>
                      </div>
                    )}
                  </button>
                </PhotoView>
              </PhotoProvider>
            ) : (
              <div className={cn(
                "flex aspect-[3/4] flex-col items-center justify-center gap-3 p-6 text-center",
                fullHeight && "xl:h-full xl:aspect-auto",
              )}>
                {isBusy ? (
                  <LoaderCircle className="size-10 animate-spin text-primary/60" />
                ) : preview.status === "failed" ? (
                  <AlertCircle className="size-10 text-destructive/70" />
                ) : (
                  <CheckCircle2 className="size-10 text-muted-foreground/40" />
                )}
                <div className="space-y-1">
                  <p className="text-sm font-medium text-foreground/70">
                    {queueHeading ?? getPreviewHeading(preview)}
                  </p>
                  <p className="text-xs leading-relaxed text-muted-foreground">
                    {queueSummary ?? preview.summary}
                  </p>
                </div>
                {preview.taskNo && (
                  <p className="text-xs text-muted-foreground/60">
                    任务编号：{preview.taskNo}
                  </p>
                )}
              </div>
            )}
          </div>
        </CardContent>
      </Card>
    </div>
  )
}

const PREVIEW_SCALE_STEP = 0.5

function clampPreviewScale(scale: number) {
  return Math.min(6, Math.max(1, Number(scale.toFixed(2))))
}

type HistoryPanelProps = {
  history: TryOnTaskListItem[]
  activeTaskNo?: string | null
  currentPage?: number
  pageSize?: number
  total?: number
  isLoading?: boolean
  onSelect?: (entry: TryOnTaskListItem) => void
  onShare?: (entry: TryOnTaskListItem) => void
  onTogglePublic?: (entry: TryOnTaskListItem, isPublic: boolean) => void
  onRefresh?: () => void
  onPageChange?: (page: number) => void
  emptyText?: ReactNode
}

export function HistoryPanel({
  history,
  activeTaskNo,
  currentPage = 1,
  pageSize = 5,
  total = 0,
  isLoading = false,
  onSelect,
  onShare,
  onTogglePublic,
  onRefresh,
  onPageChange,
  emptyText,
}: HistoryPanelProps) {
  const totalPages = Math.max(1, Math.ceil(total / Math.max(pageSize, 1)))
  const showPagination = total > 0 && totalPages > 1

  return (
    <div>
      <Card className="rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)] backdrop-blur-sm">
        <CardHeader className="pb-3">
          <div className="flex items-center justify-between gap-3">
            <div className="flex items-center gap-2">
              <Clock className="size-4 text-muted-foreground" />
              <CardTitle className="text-base">最近记录</CardTitle>
            </div>
            <Button type="button" variant="ghost" size="xs" onClick={() => onRefresh?.()} disabled={isLoading}>
              <RefreshCw className={cn("size-3.5", isLoading && "animate-spin")} />
              刷新
            </Button>
          </div>
        </CardHeader>
        <CardContent className="space-y-2 pb-4">
          {history.length > 0 ? (
            history.map((entry) => (
              <div
                key={entry.taskNo}
                className={cn(
                  "flex items-start gap-2 overflow-hidden rounded-2xl p-3 transition-colors",
                  activeTaskNo === entry.taskNo
                    ? "bg-primary/10 ring-1 ring-primary/15"
                    : "bg-muted/35 hover:bg-muted/55",
                )}
              >
                <button
                  type="button"
                  onClick={() => onSelect?.(entry)}
                  className="flex min-w-0 flex-1 items-start gap-3 text-left"
                >
                  <div className="aspect-[3/4] w-14 shrink-0 overflow-hidden rounded-xl bg-muted">
                    {entry.resultImageUrl ? (
                      <img
                        src={entry.resultImageUrl}
                        alt={entry.taskNo}
                        className="h-full w-full object-contain"
                      />
                    ) : entry.modelImageUrl ? (
                      <img
                        src={entry.modelImageUrl}
                        alt={entry.taskNo}
                        className="h-full w-full object-contain opacity-50"
                      />
                    ) : (
                      <div className="flex h-full items-center justify-center">
                        <Sparkles className="size-4 text-muted-foreground/40" />
                      </div>
                    )}
                  </div>
                  <div className="min-w-0 flex-1 space-y-1">
                    <div className="flex items-center justify-between gap-2">
                      <span className="truncate text-xs font-medium text-foreground">
                        {entry.taskNo}
                      </span>
                      <div className="flex shrink-0 items-center gap-1">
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
                    </div>
                    <p className="line-clamp-2 text-xs text-muted-foreground">{entry.prompt}</p>
                    <p className="text-xs text-muted-foreground/60">
                      {entry.finishedAt || entry.createdAt || "刚刚创建"}
                    </p>
                  </div>
                </button>
                <div className="mt-1 flex shrink-0 flex-col items-end gap-2">
                  {onTogglePublic ? (
                    <div className="flex items-center gap-2">
                      <span className="text-[11px] text-muted-foreground">公开</span>
                      <Switch
                        checked={entry.isPublic}
                        onCheckedChange={(checked) => onTogglePublic(entry, checked)}
                        aria-label={`切换任务 ${entry.taskNo} 的公开状态`}
                      />
                    </div>
                  ) : null}
                  {entry.isPublic && onShare ? (
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-xs"
                      className="rounded-lg text-muted-foreground hover:text-foreground"
                      onClick={() => onShare(entry)}
                      aria-label={`分享任务 ${entry.taskNo}`}
                    >
                      <Share2 className="size-3.5" />
                    </Button>
                  ) : null}
                </div>
              </div>
            ))
          ) : (
            <div className="rounded-2xl bg-muted/35 px-3 py-6 text-center text-xs text-muted-foreground">
              {emptyText || "生成后会在这里沉淀试衣版本记录。"}
            </div>
          )}

          {showPagination ? (
            <div className="flex items-center justify-between gap-2 pt-1">
              <p className="text-[11px] text-muted-foreground">
                第 {currentPage} / {totalPages} 页 · 共 {total} 条
              </p>
              <div className="flex items-center gap-1">
                <Button
                  type="button"
                  size="icon-xs"
                  variant="outline"
                  onClick={() => onPageChange?.(currentPage - 1)}
                  disabled={isLoading || currentPage <= 1}
                  aria-label="上一页"
                >
                  <ChevronLeft className="size-3.5" />
                </Button>
                <Button
                  type="button"
                  size="icon-xs"
                  variant="outline"
                  onClick={() => onPageChange?.(currentPage + 1)}
                  disabled={isLoading || currentPage >= totalPages}
                  aria-label="下一页"
                >
                  <ChevronRight className="size-3.5" />
                </Button>
              </div>
            </div>
          ) : null}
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
      return "任务已进入队列..."
    case "generating":
      return "正在生成结果..."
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