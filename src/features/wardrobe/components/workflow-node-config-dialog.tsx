import { ImagePlus, WandSparkles } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Slider } from "@/components/ui/slider"
import { Spinner } from "@/components/ui/spinner"
import { Textarea } from "@/components/ui/textarea"
import { PreviewPanel } from "@/features/virtual-try-on/components/preview-panel"
import {
  fitPriorityLabels,
  fitPriorityOptions,
  garmentTypeLabels,
  garmentTypeOptions,
  presetModelOptions,
  tryOnPresets,
} from "@/features/virtual-try-on/data/mock"
import type { SelectedImageAsset } from "@/features/virtual-try-on/types"
import { cn } from "@/lib/utils"

import type {
  WorkflowDialogDraft,
  WorkflowDialogField,
  WorkflowDialogMode,
  WorkflowDialogRuntime,
  WorkflowDialogSummaryValueSource,
  WorkflowNode,
  WorkflowNodeDefinition,
} from "./workflow-types"

type WorkflowNodeConfigDialogProps = {
  open: boolean
  node: WorkflowNode | null
  definition: WorkflowNodeDefinition | null
  mode: WorkflowDialogMode
  draft: WorkflowDialogDraft
  runtime: WorkflowDialogRuntime
  onOpenChange: (open: boolean) => void
  onSave: () => void
  onGenerate: () => void
  onOpenTaskRoute: (taskNo: string) => void
  onDraftChange: (updater: (current: WorkflowDialogDraft) => WorkflowDialogDraft) => void
  onAssetChange: (asset: SelectedImageAsset | null) => void
  normalizeProviderModelSelection: (providerKey: string, modelKey: string) => { providerKey: string; modelKey: string }
}

function truncateText(value: string, maxLength = 72) {
  if (value.length <= maxLength) return value
  return `${value.slice(0, maxLength - 1)}…`
}

function createPresetModelAsset(preset: (typeof presetModelOptions)[number]): SelectedImageAsset {
  return {
    name: preset.title,
    previewUrl: preset.previewUrl,
    sourceFileName: preset.fileName,
  }
}

function InfoRow({ label, value }: { label: string; value: string }) {
  return (
    <div className="space-y-1">
      <p className="text-xs text-muted-foreground">{label}</p>
      <p className="text-sm leading-6 text-foreground">{value}</p>
    </div>
  )
}

function AssetPreviewCard({ asset, emptyText }: { asset: Pick<SelectedImageAsset, "name" | "previewUrl"> | null; emptyText: string }) {
  return (
    <div className="overflow-hidden rounded-3xl border border-border bg-muted/15">
      {asset ? (
        <>
          <div className="aspect-[3/4] bg-black/5">
            <img src={asset.previewUrl} alt={asset.name} className="h-full w-full object-contain" />
          </div>
          <div className="border-t border-border px-4 py-3">
            <p className="text-sm font-medium text-foreground">{asset.name}</p>
          </div>
        </>
      ) : (
        <div className="flex aspect-[3/4] flex-col items-center justify-center gap-3 p-6 text-center text-sm text-muted-foreground">
          <ImagePlus className="size-10 text-muted-foreground/45" />
          <p className="leading-6">{emptyText}</p>
        </div>
      )}
    </div>
  )
}

export function WorkflowNodeConfigDialog({
  open,
  node,
  definition,
  mode,
  draft,
  runtime,
  onOpenChange,
  onSave,
  onGenerate,
  onOpenTaskRoute,
  onDraftChange,
  onAssetChange,
  normalizeProviderModelSelection,
}: WorkflowNodeConfigDialogProps) {
  const { catalogState, providerOptions, preview, isBusy } = runtime

  if (!node || !definition) {
    return null
  }

  const dialogModelOptions = providerOptions.find((item) => item.providerKey === draft.providerKey)?.models ?? []
  const selectedProvider = providerOptions.find((item) => item.providerKey === draft.providerKey)
  const selectedModel = dialogModelOptions.find((item) => item.modelKey === draft.modelKey)

  const getSummaryValue = (source: WorkflowDialogSummaryValueSource, fallback = "-") => {
    switch (source) {
      case "garment-type-label":
        return garmentTypeLabels[draft.garmentType] ?? fallback
      case "fit-priority-label":
        return fitPriorityLabels[draft.fitPriority] ?? fallback
      case "strength":
        return String(draft.strength)
      case "prompt-text":
        return draft.textValue.trim() ? truncateText(draft.textValue.trim()) : fallback
      case "provider-label":
        return selectedProvider?.label ?? fallback
      case "model-label":
        return selectedModel?.label ?? fallback
      case "preview-summary":
        return preview.summary || fallback
      case "preview-task-no":
        return preview.taskNo ?? fallback
      case "preview-updated-at":
        return preview.lastGeneratedAt ? new Date(preview.lastGeneratedAt).toLocaleString() : fallback
    }
  }

  const renderField = (field: WorkflowDialogField) => {
    switch (field.type) {
      case "info":
        return <div className="rounded-2xl border border-dashed border-border bg-muted/20 p-4 text-sm text-muted-foreground">{field.text}</div>

      case "file-upload":
        return (
          <div className="space-y-2">
            <label className="text-sm font-medium text-foreground">{field.label}</label>
            <Input
              type="file"
              accept={field.accept}
              onChange={(event) => {
                const file = event.currentTarget.files?.[0] ?? null
                onAssetChange(file ? { file, name: file.name, previewUrl: URL.createObjectURL(file) } : null)
                event.currentTarget.value = ""
              }}
            />
            {field.description ? <p className="text-xs text-muted-foreground">{field.description}</p> : null}
          </div>
        )

      case "preset-models":
        return (
          <div className="space-y-2">
            <label className="text-sm font-medium text-foreground">{field.label}</label>
            <div className="grid gap-2 sm:grid-cols-3">
              {presetModelOptions.map((preset) => (
                <Button key={preset.id} type="button" variant="outline" className="h-auto justify-start px-3 py-2 text-left" onClick={() => onAssetChange(createPresetModelAsset(preset))}>
                  <span className="line-clamp-2">{preset.title}</span>
                </Button>
              ))}
            </div>
          </div>
        )

      case "asset-preview":
        return <AssetPreviewCard asset={draft.asset} emptyText={field.emptyText} />

      case "textarea":
        return (
          <div className="space-y-2">
            <label className="text-sm font-medium text-foreground">{field.label}</label>
            <Textarea
              className={cn(field.minHeightClassName)}
              value={draft.textValue}
              placeholder={field.placeholder}
              onChange={(event) => onDraftChange((current) => ({ ...current, textValue: event.target.value }))}
            />
            {field.description ? <p className="text-xs text-muted-foreground">{field.description}</p> : null}
          </div>
        )

      case "prompt-presets":
        return (
          <div className="space-y-2">
            <label className="text-sm font-medium text-foreground">{field.label}</label>
            <div className="grid gap-2 sm:grid-cols-2">
              {tryOnPresets.map((preset) => (
                <Button
                  key={preset.id}
                  type="button"
                  variant="outline"
                  className="h-auto justify-start px-3 py-2 text-left"
                  onClick={() =>
                    onDraftChange((current) => ({
                      ...current,
                      textValue: preset.prompt,
                      garmentType: preset.garmentType,
                      fitPriority: preset.fitPriority,
                      strength: preset.strength,
                    }))
                  }
                >
                  <span className="line-clamp-2">{preset.title}</span>
                </Button>
              ))}
            </div>
          </div>
        )

      case "select": {
        const options =
          field.optionsSource === "provider"
            ? providerOptions.map((option) => ({ value: option.providerKey, label: option.label }))
            : field.optionsSource === "model"
              ? dialogModelOptions.map((option) => ({ value: option.modelKey, label: option.label }))
              : field.optionsSource === "garmentType"
                ? garmentTypeOptions.map((option) => ({ value: option.value, label: option.label }))
                : fitPriorityOptions.map((option) => ({ value: option.value, label: option.label }))

        return (
          <div className="space-y-2">
            <label className="text-sm font-medium text-foreground">{field.label}</label>
            <Select
              value={(draft[field.key] as string) || undefined}
              onValueChange={(value) => {
                if (field.key === "providerKey") {
                  const normalized = normalizeProviderModelSelection(value, "")
                  onDraftChange((current) => ({
                    ...current,
                    providerKey: normalized.providerKey,
                    modelKey: normalized.modelKey,
                  }))
                  return
                }

                onDraftChange((current) => ({ ...current, [field.key]: value }))
              }}
            >
              <SelectTrigger className="w-full">
                <SelectValue placeholder={field.placeholder} />
              </SelectTrigger>
              <SelectContent>
                {options.map((option) => (
                  <SelectItem key={option.value} value={option.value}>
                    {option.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        )
      }

      case "slider":
        return (
          <div className="space-y-3 rounded-2xl border border-border bg-muted/15 p-4">
            <div className="flex items-center justify-between gap-3">
              <label className="text-sm font-medium text-foreground">{field.label}</label>
              <span className="text-sm font-medium text-primary">{draft.strength}</span>
            </div>
            <Slider
              min={field.min}
              max={field.max}
              step={field.step}
              value={[draft.strength]}
              onValueChange={(value) =>
                onDraftChange((current) => ({
                  ...current,
                  strength: Math.max(field.min, Math.min(field.max, value[0] ?? current.strength)),
                }))
              }
            />
          </div>
        )

      case "summary":
        return (
          <div className="space-y-3">
            <p className="text-sm font-medium text-foreground">{field.title}</p>
            {field.items.map((item) => (
              <InfoRow key={`${field.id}-${item.label}`} label={item.label} value={getSummaryValue(item.source, item.fallback ?? "-")} />
            ))}
            {field.description ? <p className="text-xs leading-5 text-muted-foreground">{field.description}</p> : null}
          </div>
        )

      case "output-info":
        return (
          <div className="rounded-2xl border border-border bg-muted/15 p-4">
            <div className="space-y-2">
              <InfoRow label="当前状态" value={preview.summary} />
              <InfoRow label="任务编号" value={preview.taskNo ?? "尚未创建任务"} />
              <InfoRow label="最后更新" value={getSummaryValue("preview-updated-at", "暂无")} />
            </div>
          </div>
        )

      case "output-actions":
        return (
          <div className="flex flex-wrap gap-2">
            <Button type="button" onClick={onGenerate} disabled={isBusy || catalogState.status === "loading"}>
              <WandSparkles className="size-4" />
              {isBusy ? "正在执行..." : "重新生成"}
            </Button>
            {preview.taskNo ? (
              <Button type="button" variant="outline" onClick={() => onOpenTaskRoute(preview.taskNo!)}>
                打开任务路由
              </Button>
            ) : null}
          </div>
        )

      case "output-preview":
        return preview.resultImageUrl ? (
          <PreviewPanel preview={preview} title="最终试衣输出" sticky={false} fullHeight={false} />
        ) : (
          <AssetPreviewCard asset={null} emptyText={field.emptyText} />
        )
    }
  }

  const renderSections = (layout: "full" | "main" | "aside") =>
    definition.dialog.sections
      .filter((section) => section.layout === layout)
      .map((section) => {
        const content = <div className="space-y-5">{section.fields.map((field) => <div key={field.id}>{renderField(field)}</div>)}</div>

        if (section.surface === "panel") {
          return (
            <div key={section.id} className="rounded-2xl border border-border bg-muted/15 p-4">
              {content}
            </div>
          )
        }

        return <div key={section.id}>{content}</div>
      })

  const requiresCatalog = definition.binding === "engine" || definition.binding === "custom-model-call"
  const renderCatalogState = () => {
    if (!requiresCatalog || catalogState.status === "ready") return null
    if (catalogState.status === "loading") {
      return (
        <div className="flex items-center gap-2 rounded-2xl border border-border bg-muted/20 p-4 text-sm text-muted-foreground">
          <Spinner className="size-4 text-muted-foreground" />
          正在加载模型列表...
        </div>
      )
    }
    if (catalogState.status === "error") {
      return <div className="rounded-2xl border border-border bg-muted/20 p-4 text-sm text-muted-foreground">{catalogState.message}</div>
    }
    return <div className="rounded-2xl border border-border bg-muted/20 p-4 text-sm text-muted-foreground">当前没有可用模型，请先在系统设置中完成配置。</div>
  }

  const catalogStateContent = renderCatalogState()
  const editable = definition.dialog.editable

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="w-[min(94vw,1040px)] max-w-[1040px]">
        <DialogHeader>
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="outline">{definition.shortLabel}</Badge>
            <Badge variant="secondary">{node.data.isCore ? "核心节点" : "扩展节点"}</Badge>
            <Badge variant="secondary">{mode === "create" ? "新增模式" : "编辑模式"}</Badge>
          </div>
          <DialogTitle>{definition.title}</DialogTitle>
          <DialogDescription>{definition.description}</DialogDescription>
        </DialogHeader>

        {catalogStateContent ?? (
          <div className="space-y-6">
            {renderSections("full")}
            {(definition.dialog.sections.some((section) => section.layout === "main") || definition.dialog.sections.some((section) => section.layout === "aside")) ? (
              <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
                <div className="space-y-5">{renderSections("main")}</div>
                <div className="space-y-5">{renderSections("aside")}</div>
              </div>
            ) : null}
          </div>
        )}

        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            {editable ? "取消" : "关闭"}
          </Button>
          {editable ? (
            <Button type="button" onClick={onSave}>
              {mode === "create" ? "创建节点" : "保存配置"}
            </Button>
          ) : null}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}