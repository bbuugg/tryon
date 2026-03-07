import { useEffect, useRef, useState } from "react"
import { useOutletContext } from "react-router"

import { ThreePanelWorkspace } from "@/app/layout/three-panel-workspace"
import type { AppShellOutletContext } from "@/app/layout/app-shell-layout"

import {
  createTryOnTask,
  getTryOnProviderOptions,
  getTryOnTaskDetail,
  getTryOnTaskList,
  resolveTryOnFileUrl,
  uploadTryOnFile,
} from "../api/try-on"
import { tryOnPresets } from "../data/mock"
import type {
  PreviewState,
  ProviderCatalogState,
  SelectedImageAsset,
  TryOnFormState,
  TryOnProviderOption,
  TryOnTaskDetail,
  TryOnTaskListItem,
  TryOnPreset,
} from "../types"
import { HistoryPanel, PreviewPanel } from "./preview-panel"
import { TryOnForm } from "./try-on-form"

const defaultPreset = tryOnPresets[0]

const initialFormState: TryOnFormState = {
  prompt: defaultPreset.prompt,
  providerKey: "",
  modelKey: "",
  garmentType: defaultPreset.garmentType,
  fitPriority: defaultPreset.fitPriority,
  strength: defaultPreset.strength,
}

function revokeAssetPreview(asset: SelectedImageAsset | null) {
  if (asset?.previewUrl?.startsWith("blob:")) {
    URL.revokeObjectURL(asset.previewUrl)
  }
}

function createHistoryAsset(name: string, fileUrl: string): SelectedImageAsset | null {
  if (!fileUrl) {
    return null
  }

  return {
    name: name || "已上传图片",
    previewUrl: resolveTryOnFileUrl(fileUrl),
    uploadedFileName: name || undefined,
    uploadedFileUrl: fileUrl,
  }
}

function normalizeFormSelection(formState: TryOnFormState, providerOptions: TryOnProviderOption[]) {
  if (providerOptions.length === 0) {
    return { ...formState, providerKey: "", modelKey: "" }
  }
  const provider =
    providerOptions.find((item) => item.providerKey === formState.providerKey) ?? providerOptions[0]
  const model =
    provider!.models.find((item) => item.modelKey === formState.modelKey) ?? provider!.models[0]

  return {
    ...formState,
    providerKey: provider!.providerKey,
    modelKey: model?.modelKey ?? "",
  }
}

export function VirtualTryOnPage() {
  const { refreshSession } = useOutletContext<AppShellOutletContext>()
  const [formState, setFormState] = useState(initialFormState)
  const [catalogState, setCatalogState] = useState<ProviderCatalogState>({ status: "loading" })
  const [modelAsset, setModelAsset] = useState<SelectedImageAsset | null>(null)
  const [garmentAsset, setGarmentAsset] = useState<SelectedImageAsset | null>(null)
  const [preview, setPreview] = useState<PreviewState>({
    status: "idle",
    summary: "上传素材后即可开始试穿。创建任务后会进入 RabbitMQ 队列等待 worker 处理。",
    lastGeneratedAt: null,
  })
  const [history, setHistory] = useState<TryOnTaskListItem[]>([])
  const pollTimerRef = useRef<number | null>(null)

  const providerOptions = catalogState.status === "ready" ? catalogState.providers : []
  const currentProvider =
    providerOptions.find((item) => item.providerKey === formState.providerKey) ?? providerOptions[0]
  const currentModelOptions = currentProvider?.models ?? []

  const applyTaskDetailToForm = (detail: TryOnTaskDetail) => {
    setFormState((current) =>
      normalizeFormSelection(
        {
          ...current,
          prompt: detail.prompt,
          providerKey: detail.providerKey,
          modelKey: detail.modelKey,
          garmentType: detail.garmentType,
          fitPriority: detail.fitPriority,
          strength: detail.strength,
        },
        providerOptions,
      ),
    )

    setModelAsset((previous) => {
      revokeAssetPreview(previous)
      return createHistoryAsset(detail.modelImageName, detail.modelImageUrl)
    })

    setGarmentAsset((previous) => {
      revokeAssetPreview(previous)
      return createHistoryAsset(detail.garmentImageName, detail.garmentImageUrl)
    })
  }

  async function refreshHistory() {
    try {
      const response = await getTryOnTaskList(5)
      setHistory(response.list)
    } catch {
      setHistory([])
    }
  }

  useEffect(() => {
    let cancelled = false

    void Promise.allSettled([getTryOnTaskList(5), getTryOnProviderOptions()]).then((results) => {
      if (cancelled) {
        return
      }

      const [historyResult, providerResult] = results

      if (historyResult.status === "fulfilled") {
        setHistory(historyResult.value.list)
      } else {
        setHistory([])
      }

      if (providerResult.status === "fulfilled") {
        const list = providerResult.value.list
        if (list.length > 0) {
          setCatalogState({ status: "ready", providers: list })
          setFormState((current) => normalizeFormSelection(current, list))
        } else {
          setCatalogState({ status: "empty" })
        }
      } else {
        const msg =
          providerResult.reason instanceof Error
            ? providerResult.reason.message
            : "加载 AI 服务商列表失败"
        setCatalogState({ status: "error", message: msg })
      }
    })

    return () => {
      cancelled = true
    }
  }, [])

  useEffect(() => {
    return () => {
      if (pollTimerRef.current) {
        window.clearTimeout(pollTimerRef.current)
      }
    }
  }, [])

  useEffect(() => {
    const previewUrl = modelAsset?.previewUrl

    return () => {
      if (previewUrl?.startsWith("blob:")) {
        URL.revokeObjectURL(previewUrl)
      }
    }
  }, [modelAsset?.previewUrl])

  useEffect(() => {
    const previewUrl = garmentAsset?.previewUrl

    return () => {
      if (previewUrl?.startsWith("blob:")) {
        URL.revokeObjectURL(previewUrl)
      }
    }
  }, [garmentAsset?.previewUrl])

  const handleFormChange = (patch: Partial<TryOnFormState>) => {
    setFormState((current) => normalizeFormSelection({ ...current, ...patch }, providerOptions))
  }

  const handleApplyPreset = (preset: TryOnPreset) => {
    setFormState((current) =>
      normalizeFormSelection(
        {
          ...current,
          prompt: preset.prompt,
          garmentType: preset.garmentType,
          fitPriority: preset.fitPriority,
          strength: preset.strength,
        },
        providerOptions,
      ),
    )
  }

  const handleAssetChange = (slot: "model" | "garment", file: File | null) => {
    const setAsset = slot === "model" ? setModelAsset : setGarmentAsset

    setAsset((previous) => {
      revokeAssetPreview(previous)

      return file
        ? {
            file,
            name: file.name,
            previewUrl: URL.createObjectURL(file),
          }
        : null
    })
  }

  const schedulePoll = (taskId: number, attempt = 0) => {
    pollTimerRef.current = window.setTimeout(() => {
      void pollTask(taskId, attempt)
    }, 1500)
  }

  const applyTaskDetailToPreview = (detail: TryOnTaskDetail) => {
    const nextStatus =
      detail.status === "succeeded"
        ? "ready"
        : detail.status === "failed"
          ? "failed"
          : "generating"

    setPreview({
      status: nextStatus,
      summary:
        detail.failReason ||
        detail.resultSummary ||
        (detail.status === "pending"
          ? "任务已进入 RabbitMQ 队列，等待 worker 消费。"
          : "RabbitMQ worker 正在执行试衣生成流程。"),
      lastGeneratedAt: detail.finishedAt || detail.updatedAt || null,
      taskId: detail.taskId,
      taskNo: detail.taskNo,
      resultImageUrl: detail.resultImageUrl ? resolveTryOnFileUrl(detail.resultImageUrl) : null,
      failReason: detail.failReason || null,
    })
  }

  const handleHistorySelect = async (entry: TryOnTaskListItem) => {
    if (pollTimerRef.current) {
      window.clearTimeout(pollTimerRef.current)
      pollTimerRef.current = null
    }

    try {
      const detail = await getTryOnTaskDetail(entry.taskId)
      applyTaskDetailToForm(detail)
      applyTaskDetailToPreview(detail)
    } catch (error) {
      setPreview({
        status: "failed",
        summary: error instanceof Error ? error.message : "读取历史任务详情失败",
        lastGeneratedAt: null,
        failReason: error instanceof Error ? error.message : "读取历史任务详情失败",
      })
    }
  }

  const pollTask = async (taskId: number, attempt = 0) => {
    try {
      const detail = await getTryOnTaskDetail(taskId)
      applyTaskDetailToPreview(detail)

      if (detail.status === "succeeded" || detail.status === "failed") {
        await refreshHistory()
        return
      }

      if (attempt >= 20) {
        setPreview((current) => ({
          ...current,
          status: "failed",
          summary: "轮询超时，请稍后刷新列表查看最终结果。",
          failReason: "轮询超时",
        }))
        await refreshHistory()
        return
      }

      schedulePoll(taskId, attempt + 1)
    } catch (error) {
      setPreview({
        status: "failed",
        summary: error instanceof Error ? error.message : "获取任务详情失败",
        lastGeneratedAt: null,
        failReason: error instanceof Error ? error.message : "获取任务详情失败",
      })
    }
  }

  const handleGenerate = async () => {
    if (!modelAsset || !garmentAsset || !formState.prompt.trim()) {
      return
    }

    if (pollTimerRef.current) {
      window.clearTimeout(pollTimerRef.current)
    }

    try {
      setPreview({
        status: "uploading",
        summary: "正在上传模特图和服装图，请稍候...",
        lastGeneratedAt: null,
        resultImageUrl: null,
        failReason: null,
      })

      const [uploadedModel, uploadedGarment] = await Promise.all([
        modelAsset.file
          ? uploadTryOnFile(modelAsset.file, "model")
          : Promise.resolve({
              assetType: "model",
              fileName: modelAsset.uploadedFileName || modelAsset.name,
              fileUrl: modelAsset.uploadedFileUrl || "",
            }),
        garmentAsset.file
          ? uploadTryOnFile(garmentAsset.file, "garment")
          : Promise.resolve({
              assetType: "garment",
              fileName: garmentAsset.uploadedFileName || garmentAsset.name,
              fileUrl: garmentAsset.uploadedFileUrl || "",
            }),
      ])

      if (!uploadedModel.fileName || !uploadedModel.fileUrl || !uploadedGarment.fileName || !uploadedGarment.fileUrl) {
        throw new Error("历史素材地址缺失，请重新上传模特图和服装图后再试")
      }

      setModelAsset((current) =>
        current
          ? {
              ...current,
              uploadedFileName: uploadedModel.fileName,
              uploadedFileUrl: uploadedModel.fileUrl,
            }
          : current,
      )
      setGarmentAsset((current) =>
        current
          ? {
              ...current,
              uploadedFileName: uploadedGarment.fileName,
              uploadedFileUrl: uploadedGarment.fileUrl,
            }
          : current,
      )

      setPreview({
        status: "queued",
        summary: "素材上传完成，正在创建试衣任务并投递 RabbitMQ 队列...",
        lastGeneratedAt: null,
      })

      const createdTask = await createTryOnTask({
        prompt: formState.prompt.trim(),
        providerKey: formState.providerKey,
        modelKey: formState.modelKey,
        garmentType: formState.garmentType,
        fitPriority: formState.fitPriority,
        strength: formState.strength,
        modelImageName: uploadedModel.fileName,
        modelImageUrl: uploadedModel.fileUrl,
        garmentImageName: uploadedGarment.fileName,
        garmentImageUrl: uploadedGarment.fileUrl,
      })

      setPreview({
        status: "queued",
        summary: `任务 ${createdTask.taskNo} 已创建，正在等待 RabbitMQ worker 消费。`,
        lastGeneratedAt: null,
        taskId: createdTask.taskId,
        taskNo: createdTask.taskNo,
      })

      await Promise.all([refreshHistory(), refreshSession()])
      void pollTask(createdTask.taskId)
    } catch (error) {
      if (error instanceof Error && error.message.includes("请先登录")) {
        void refreshSession()
      }
      setPreview({
        status: "failed",
        summary: error instanceof Error ? error.message : "创建试衣任务失败",
        lastGeneratedAt: null,
        failReason: error instanceof Error ? error.message : "创建试衣任务失败",
        resultImageUrl: null,
      })
    }
  }

  const isBusy = preview.status === "uploading" || preview.status === "queued" || preview.status === "generating"
  const submitLabel =
    preview.status === "uploading"
      ? "正在上传素材..."
      : preview.status === "queued"
        ? "队列排队中..."
        : preview.status === "generating"
          ? "正在生成中..."
          : "生成试穿效果"
  const footerStatusMessage =
    preview.status === "failed" ? preview.summary : "先上传两张素材图，再生成首版 AI 试穿预览。"

  return (
    <ThreePanelWorkspace
      main={
        <div className="mx-auto w-full space-y-4 xl:mx-0 xl:max-w-[560px] 2xl:max-w-[600px]">
          <TryOnForm
            formState={formState}
            catalogState={catalogState}
            providerOptions={providerOptions}
            modelOptions={currentModelOptions}
            modelAsset={modelAsset}
            garmentAsset={garmentAsset}
            isGenerating={isBusy}
            submitLabel={submitLabel}
            statusMessage={footerStatusMessage}
            onChange={handleFormChange}
            onAssetChange={handleAssetChange}
            onApplyPreset={handleApplyPreset}
            onGenerate={handleGenerate}
          />
          <HistoryPanel
            history={history}
            activeTaskId={preview.taskId ?? null}
            onSelect={handleHistorySelect}
          />
        </div>
      }
      aside={<PreviewPanel preview={preview} />}
    />
  )
}