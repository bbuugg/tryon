import { applyNodeChanges, type Edge, type OnNodesChange } from "@xyflow/react"
import {
  Sparkles,
  WandSparkles,
} from "lucide-react"
import { useCallback, useEffect, useMemo, useRef, useState } from "react"
import { useNavigate, useParams } from "react-router"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Spinner } from "@/components/ui/spinner"
import { useSessionStore } from "@/features/auth/store/session-store"
import { cn } from "@/lib/utils"

import {
  createTryOnTask,
  getTryOnProviderOptions,
  getTryOnPublicTaskDetail,
  getTryOnTaskDetail,
  resolveTryOnFileUrl,
  uploadTryOnFile,
} from "@/features/virtual-try-on/api/try-on"
import {
  fitPriorityLabels,
  garmentTypeLabels,
  tryOnPresets,
} from "@/features/virtual-try-on/data/mock"
import { PreviewPanel } from "@/features/virtual-try-on/components/preview-panel"
import type {
  PreviewState,
  ProviderCatalogState,
  SelectedImageAsset,
  TryOnFormState,
  TryOnProviderOption,
  TryOnTaskDetail,
} from "@/features/virtual-try-on/types"

import { WorkflowEditor } from "./workflow-editor"
import { WorkflowNodeConfigDialog } from "./workflow-node-config-dialog"
import {
  coreEdgeDefinitions,
  createBaseNodes,
  createCustomNode,
  getBindingLabel,
  getWorkflowNodeDefinition,
  layoutWorkflowNodes,
  workflowNodeTemplates,
} from "./workflow-node-registry"
import type {
  WorkflowDialogDraft,
  WorkflowDialogMode,
  WorkflowNode,
  WorkflowNodeConfig,
  WorkflowNodeStatus,
  WorkflowNodeTemplateKind,
} from "./workflow-types"

const defaultPreset = tryOnPresets[0]
const loginRequiredMessage = "请先登录后再上传素材并生成试衣效果。"
const disabledAccountMessage = "当前账号已被禁用，如有需要请联系管理员。"
const sharedTaskUnavailableMessage = "分享内容不存在或未公开。"
const taskCostPoints = 100
const genericTryOnFailureMessage = "试衣生成失败，请稍后重试。"
const genericTaskDetailFailureMessage = "获取任务详情失败，请稍后重试。"
const genericTaskCreateFailureMessage = "创建试衣任务失败，请稍后重试。"
const genericTaskSyncRetryMessage = "任务状态同步中，正在自动重试。"

const initialFormState: TryOnFormState = {
  prompt: defaultPreset.prompt,
  providerKey: "",
  modelKey: "",
  garmentType: defaultPreset.garmentType,
  fitPriority: defaultPreset.fitPriority,
  strength: defaultPreset.strength,
}

const initialPreviewState: PreviewState = {
  status: "idle",
  summary: "上传素材后即可开始试衣。创建任务后会进入队列等待处理。",
  lastGeneratedAt: null,
}

const emptyDialogDraft: WorkflowDialogDraft = {
  asset: null,
  textValue: "",
  providerKey: "",
  modelKey: "",
  garmentType: initialFormState.garmentType,
  fitPriority: initialFormState.fitPriority,
  strength: initialFormState.strength,
}

function shouldPollTaskStatus(status: TryOnTaskDetail["status"]) {
  return status === "pending" || status === "processing"
}

function revokeAssetPreview(asset: SelectedImageAsset | null | undefined) {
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

async function resolveSelectedAssetUpload(asset: SelectedImageAsset, assetType: "model" | "garment") {
  if (asset.file) {
    return uploadTryOnFile(asset.file, assetType)
  }

  if (asset.uploadedFileName && asset.uploadedFileUrl) {
    return Promise.resolve({
      assetType,
      fileName: asset.uploadedFileName,
      fileUrl: asset.uploadedFileUrl,
    })
  }

  const response = await fetch(asset.previewUrl)
  if (!response.ok) {
    throw new Error(`读取${assetType === "model" ? "预设模特图" : "预设服饰图"}失败，请重新选择后再试`)
  }

  const blob = await response.blob()
  const file = new File([blob], asset.sourceFileName || asset.name, {
    type: blob.type || "image/png",
  })

  return uploadTryOnFile(file, assetType)
}

function normalizeFormSelection(formState: TryOnFormState, providerOptions: TryOnProviderOption[]) {
  if (providerOptions.length === 0) {
    return { ...formState, providerKey: "", modelKey: "" }
  }

  const provider =
    providerOptions.find((item) => item.providerKey === formState.providerKey) ?? providerOptions[0]
  const model = provider.models.find((item) => item.modelKey === formState.modelKey) ?? provider.models[0]

  return {
    ...formState,
    providerKey: provider.providerKey,
    modelKey: model?.modelKey ?? "",
  }
}

function normalizeProviderModelSelection(providerKey: string, modelKey: string, providerOptions: TryOnProviderOption[]) {
  if (providerOptions.length === 0) {
    return { providerKey: "", modelKey: "" }
  }

  const provider = providerOptions.find((item) => item.providerKey === providerKey) ?? providerOptions[0]
  const model = provider.models.find((item) => item.modelKey === modelKey) ?? provider.models[0]

  return {
    providerKey: provider.providerKey,
    modelKey: model?.modelKey ?? "",
  }
}

function getErrorMessage(error: unknown) {
  return error instanceof Error ? error.message.trim() : ""
}

function truncateText(value: string, maxLength = 56) {
  if (value.length <= maxLength) {
    return value
  }
  return `${value.slice(0, maxLength - 1)}…`
}

function getStatusBadgeVariant(status: WorkflowNodeStatus): "secondary" | "outline" | "default" {
  if (status === "ready") return "default"
  if (status === "warning") return "outline"
  return "secondary"
}

function resolveWorkflowNodeData(args: {
  node: WorkflowNode
  catalogState: ProviderCatalogState
  providerOptions: TryOnProviderOption[]
  formState: TryOnFormState
  modelAsset: SelectedImageAsset | null
  garmentAsset: SelectedImageAsset | null
  preview: PreviewState
}) {
  const { node, catalogState, providerOptions, formState, modelAsset, garmentAsset, preview } = args
  const currentProvider = providerOptions.find((item) => item.providerKey === formState.providerKey) ?? providerOptions[0]
  const currentModel = currentProvider?.models.find((item) => item.modelKey === formState.modelKey) ?? currentProvider?.models[0]
  const base = node.data

  switch (base.binding) {
    case "trigger": {
      if (catalogState.status === "loading") {
        return {
          ...base,
          status: "idle" as const,
          summary: "正在读取可用的 AI 服务商与模型配置...",
        }
      }

      if (catalogState.status === "error") {
        return {
          ...base,
          status: "warning" as const,
          summary: catalogState.message,
        }
      }

      if (catalogState.status === "empty") {
        return {
          ...base,
          status: "warning" as const,
          summary: "当前没有可用的试衣模型，请先在系统设置中完成配置。",
        }
      }

      return {
        ...base,
        status: "ready" as const,
        summary: `当前已准备 ${providerOptions.length} 个服务商，可双击下游节点继续配置。`,
      }
    }

    case "model-asset":
      return {
        ...base,
        status: modelAsset ? ("ready" as const) : ("warning" as const),
        summary: modelAsset ? `已选择：${modelAsset.name}` : "双击上传模特图或直接选用预设模特。",
      }

    case "garment-asset":
      return {
        ...base,
        status: garmentAsset ? ("ready" as const) : ("warning" as const),
        summary: garmentAsset ? `已选择：${garmentAsset.name}` : "双击上传服饰图，作为当前试衣任务素材。",
      }

    case "engine": {
      if (catalogState.status === "loading") {
        return {
          ...base,
          status: "idle" as const,
          summary: "模型列表加载中，请稍候。",
        }
      }

      if (catalogState.status === "error") {
        return {
          ...base,
          status: "warning" as const,
          summary: catalogState.message,
        }
      }

      if (!currentProvider || !currentModel) {
        return {
          ...base,
          status: "warning" as const,
          summary: "请双击选择可用服务商与模型。",
        }
      }

      return {
        ...base,
        status: "ready" as const,
        summary: `${currentProvider.label} / ${currentModel.label}`,
      }
    }

    case "prompt": {
      const prompt = formState.prompt.trim()
      return {
        ...base,
        status: prompt ? ("ready" as const) : ("warning" as const),
        summary: prompt ? truncateText(prompt) : "双击填写提示词，并配置服饰类型、风格与强度。",
        hint: `${garmentTypeLabels[formState.garmentType]} · ${fitPriorityLabels[formState.fitPriority]} · 强度 ${formState.strength}`,
      }
    }

    case "output": {
      const status: WorkflowNodeStatus =
        preview.status === "ready"
          ? "ready"
          : preview.status === "queued" || preview.status === "generating" || preview.status === "uploading"
            ? "running"
            : preview.status === "failed"
              ? "warning"
              : "idle"

      const summary =
        preview.status === "ready"
          ? preview.summary || "试衣结果已生成，可查看大图细节。"
          : preview.status === "failed"
            ? preview.summary
            : preview.taskNo
              ? `任务 ${preview.taskNo} 正在执行：${preview.summary}`
              : "双击查看当前执行状态与最终试衣输出。"

      return {
        ...base,
        status,
        summary,
        hint: preview.taskNo ? `任务 ${preview.taskNo}` : "最终结果",
      }
    }

    case "custom-upload": {
      const asset = base.config?.asset ?? null
      return {
        ...base,
        status: asset ? ("ready" as const) : ("warning" as const),
        summary: asset ? `已保存扩展素材：${asset.name}` : "双击上传额外图片素材。",
      }
    }

    case "custom-text": {
      const textValue = base.config?.textValue?.trim() ?? ""
      return {
        ...base,
        status: textValue ? ("ready" as const) : ("warning" as const),
        summary: textValue ? truncateText(textValue) : "双击填写扩展文本说明。",
      }
    }

    case "custom-model-call": {
      const normalized = normalizeProviderModelSelection(
        base.config?.providerKey ?? "",
        base.config?.modelKey ?? "",
        providerOptions,
      )
      const provider = providerOptions.find((item) => item.providerKey === normalized.providerKey)
      const model = provider?.models.find((item) => item.modelKey === normalized.modelKey)

      return {
        ...base,
        status: provider && model ? ("ready" as const) : ("warning" as const),
        summary: provider && model ? `${provider.label} / ${model.label}` : "双击保存扩展模型配置。",
      }
    }

    case "custom-output": {
      const textValue = base.config?.textValue?.trim() ?? ""
      return {
        ...base,
        status: textValue ? ("ready" as const) : ("idle" as const),
        summary: textValue ? `输出说明：${truncateText(textValue)}` : "双击填写额外输出说明。",
      }
    }
  }
}

export function WardrobeWorkflowPage() {
  const { taskNo: routeTaskNoParam } = useParams()
  const navigate = useNavigate()
  const { sessionUser, isLoggedIn, isDisabled, isSessionLoading, refreshSession } = useSessionStore()

  const routeTaskNo = routeTaskNoParam?.trim() ?? ""
  const [formState, setFormState] = useState(initialFormState)
  const [catalogState, setCatalogState] = useState<ProviderCatalogState>({ status: "loading" })
  const [modelAsset, setModelAsset] = useState<SelectedImageAsset | null>(null)
  const [garmentAsset, setGarmentAsset] = useState<SelectedImageAsset | null>(null)
  const [preview, setPreview] = useState<PreviewState>(initialPreviewState)
  const [nodes, setNodes] = useState<WorkflowNode[]>(() => layoutWorkflowNodes(createBaseNodes()))
  const [edges, setEdges] = useState<Edge[]>(coreEdgeDefinitions)
  const [selectedNodeId, setSelectedNodeId] = useState("output")
  const [editingNodeId, setEditingNodeId] = useState<string | null>(null)
  const [dialogMode, setDialogMode] = useState<WorkflowDialogMode>("edit")
  const [dialogDraft, setDialogDraft] = useState<WorkflowDialogDraft>(emptyDialogDraft)

  const pollTimerRef = useRef<number | null>(null)
  const routeTaskLoadKeyRef = useRef<string | null>(null)
  const customNodeCounterRef = useRef(1)
  const customEdgeCounterRef = useRef(1)
  const nodesRef = useRef<WorkflowNode[]>(nodes)

  const providerOptions = useMemo(
    () => (catalogState.status === "ready" ? catalogState.providers : []),
    [catalogState],
  )
  const currentProvider = providerOptions.find((item) => item.providerKey === formState.providerKey) ?? providerOptions[0]
  const currentModelOptions = currentProvider?.models ?? []
  const currentPoints = sessionUser?.points ?? 0
  const insufficientPointsMessage = `积分不足（当前 ${currentPoints}，需要 ${taskCostPoints}）`
  const isBusy = preview.status === "uploading" || preview.status === "queued" || preview.status === "generating"
  const selectedNode = useMemo(
    () => nodes.find((node) => node.id === selectedNodeId) ?? nodes[0] ?? null,
    [nodes, selectedNodeId],
  )
  const editingNode = useMemo(
    () => nodes.find((node) => node.id === editingNodeId) ?? null,
    [editingNodeId, nodes],
  )
  const editingDefinition = useMemo(
    () => (editingNode ? getWorkflowNodeDefinition(editingNode.data.binding) : null),
    [editingNode],
  )
  const editingPersistedAsset = useMemo(() => {
    if (!editingNode) {
      return null
    }

    if (editingNode.data.binding === "model-asset") {
      return modelAsset
    }

    if (editingNode.data.binding === "garment-asset") {
      return garmentAsset
    }

    return editingNode.data.config?.asset ?? null
  }, [editingNode, garmentAsset, modelAsset])

  function stopPolling() {
    if (pollTimerRef.current) {
      window.clearTimeout(pollTimerRef.current)
      pollTimerRef.current = null
    }
  }

  function schedulePoll(taskNo: string) {
    stopPolling()
    pollTimerRef.current = window.setTimeout(() => {
      void pollTask(taskNo)
    }, 1500)
  }

  const getPublicFailureMessage = (rawMessage: string | null | undefined, fallback: string) => {
    const message = rawMessage?.trim() ?? ""

    if (!message) {
      return fallback
    }

    if (message.includes("请先登录")) {
      return loginRequiredMessage
    }

    if (message.includes("当前账号已被禁用")) {
      return disabledAccountMessage
    }

    if (message.includes("积分不足")) {
      return insufficientPointsMessage
    }

    if (message.includes("分享内容不存在") || message.includes("未公开")) {
      return sharedTaskUnavailableMessage
    }

    if (
      message.includes("预设模特图") ||
      message.includes("预设服饰图") ||
      message.includes("历史素材地址缺失") ||
      message.includes("重新选择") ||
      message.includes("重新上传")
    ) {
      return "素材处理失败，请重新选择图片后再试。"
    }

    if (message.includes("上传")) {
      return "素材上传失败，请稍后重试。"
    }

    return fallback
  }

  const applyTaskDetailToForm = (detail: TryOnTaskDetail) => {
    setFormState((current) => {
      const nextState = {
        ...current,
        prompt: detail.prompt,
        providerKey: detail.providerKey,
        modelKey: detail.modelKey,
        garmentType: detail.garmentType,
        fitPriority: detail.fitPriority,
        strength: detail.strength,
      }

      return providerOptions.length > 0 ? normalizeFormSelection(nextState, providerOptions) : nextState
    })

    setModelAsset((previous) => {
      revokeAssetPreview(previous)
      return createHistoryAsset(detail.modelImageName, detail.modelImageUrl)
    })

    setGarmentAsset((previous) => {
      revokeAssetPreview(previous)
      return createHistoryAsset(detail.garmentImageName, detail.garmentImageUrl)
    })
  }

  const applyTaskDetailToPreview = (detail: TryOnTaskDetail) => {
    const nextStatus =
      detail.status === "succeeded"
        ? "ready"
        : detail.status === "failed"
          ? "failed"
          : detail.status === "pending"
            ? "queued"
            : "generating"

    const summary =
      detail.status === "failed"
        ? getPublicFailureMessage(detail.failReason, genericTryOnFailureMessage)
        : detail.status === "succeeded"
          ? detail.resultSummary || "试衣结果已生成，可查看大图细节。"
          : detail.status === "pending"
            ? "任务已进入队列，轮到后会自动开始生成。"
            : "正在执行试衣生成流程。"

    setPreview({
      status: nextStatus,
      summary,
      lastGeneratedAt: detail.finishedAt || detail.updatedAt || null,
      taskNo: detail.taskNo,
      resultImageUrl: detail.resultImageUrl ? resolveTryOnFileUrl(detail.resultImageUrl) : null,
      failReason: detail.status === "failed" ? summary : null,
      queuePosition: detail.status === "pending" ? detail.queuePosition : null,
      aheadCount: detail.status === "pending" ? detail.aheadCount : null,
    })
  }

  const replacePrimaryAsset = (slot: "model" | "garment", nextAsset: SelectedImageAsset | null) => {
    const setter = slot === "model" ? setModelAsset : setGarmentAsset

    setter((current) => {
      if (current?.previewUrl !== nextAsset?.previewUrl) {
        revokeAssetPreview(current)
      }
      return nextAsset
    })
  }

  const createDialogDraftForNode = useCallback((node: WorkflowNode): WorkflowDialogDraft => {
    if (node.data.binding === "model-asset") {
      return {
        ...emptyDialogDraft,
        asset: modelAsset,
      }
    }

    if (node.data.binding === "garment-asset") {
      return {
        ...emptyDialogDraft,
        asset: garmentAsset,
      }
    }

    if (node.data.binding === "prompt") {
      return {
        ...emptyDialogDraft,
        textValue: formState.prompt,
        garmentType: formState.garmentType,
        fitPriority: formState.fitPriority,
        strength: formState.strength,
      }
    }

    if (node.data.binding === "engine") {
      const normalized = normalizeProviderModelSelection(formState.providerKey, formState.modelKey, providerOptions)
      return {
        ...emptyDialogDraft,
        providerKey: normalized.providerKey,
        modelKey: normalized.modelKey,
      }
    }

    if (node.data.binding === "custom-upload") {
      return {
        ...emptyDialogDraft,
        asset: node.data.config?.asset ?? null,
      }
    }

    if (node.data.binding === "custom-text" || node.data.binding === "custom-output") {
      return {
        ...emptyDialogDraft,
        textValue: node.data.config?.textValue ?? "",
      }
    }

    if (node.data.binding === "custom-model-call") {
      const normalized = normalizeProviderModelSelection(
        node.data.config?.providerKey ?? "",
        node.data.config?.modelKey ?? "",
        providerOptions,
      )

      return {
        ...emptyDialogDraft,
        providerKey: normalized.providerKey,
        modelKey: normalized.modelKey,
      }
    }

    return emptyDialogDraft
  }, [formState, garmentAsset, modelAsset, providerOptions])

  const resetEditorState = (options?: { revokeUnsavedAsset?: boolean }) => {
    if (
      options?.revokeUnsavedAsset &&
      dialogDraft.asset?.previewUrl?.startsWith("blob:") &&
      dialogDraft.asset.previewUrl !== editingPersistedAsset?.previewUrl
    ) {
      revokeAssetPreview(dialogDraft.asset)
    }

    setEditingNodeId(null)
    setDialogMode("edit")
    setDialogDraft(emptyDialogDraft)
  }

  const openNodeEditor = useCallback((nodeId: string) => {
    const node = nodes.find((item) => item.id === nodeId)
    if (!node) {
      return
    }

    setSelectedNodeId(nodeId)
    setDialogMode("edit")
    setDialogDraft(createDialogDraftForNode(node))
    setEditingNodeId(nodeId)
  }, [createDialogDraftForNode, nodes])

  const replaceDraftAsset = (nextAsset: SelectedImageAsset | null) => {
    setDialogDraft((current) => {
      if (
        current.asset?.previewUrl?.startsWith("blob:") &&
        current.asset.previewUrl !== editingPersistedAsset?.previewUrl &&
        current.asset.previewUrl !== nextAsset?.previewUrl
      ) {
        revokeAssetPreview(current.asset)
      }

      return {
        ...current,
        asset: nextAsset,
      }
    })
  }

  async function loadTaskDetailByTaskNo(taskNo: string, fallbackMessage: string, options?: { showErrorToast?: boolean }) {
    stopPolling()

    try {
      let detail: TryOnTaskDetail

      if (!isLoggedIn || isDisabled) {
        detail = await getTryOnPublicTaskDetail(taskNo)
      } else {
        try {
          detail = await getTryOnTaskDetail(taskNo)
        } catch (error) {
          const errorMessage = getErrorMessage(error)

          if (
            errorMessage.includes("请先登录") ||
            errorMessage.includes("当前账号已被禁用") ||
            errorMessage.includes("试衣任务不存在")
          ) {
            detail = await getTryOnPublicTaskDetail(taskNo)
          } else {
            throw error
          }
        }
      }

      applyTaskDetailToForm(detail)
      applyTaskDetailToPreview(detail)

      if (isLoggedIn && !isDisabled && shouldPollTaskStatus(detail.status)) {
        schedulePoll(detail.taskNo)
      }
    } catch (error) {
      const publicMessage = getPublicFailureMessage(getErrorMessage(error), fallbackMessage)

      if (options?.showErrorToast) {
        toast.error(publicMessage)
      }

      setPreview({
        status: "failed",
        summary: publicMessage,
        lastGeneratedAt: null,
        failReason: publicMessage,
        resultImageUrl: null,
      })
    }
  }

  async function pollTask(taskNo: string) {
    try {
      const detail = await getTryOnTaskDetail(taskNo)
      applyTaskDetailToPreview(detail)

      if (detail.status === "succeeded" || detail.status === "failed") {
        await refreshSession()
        return
      }

      schedulePoll(taskNo)
    } catch (error) {
      const errorMessage = getErrorMessage(error)

      if (errorMessage.includes("请先登录")) {
        void refreshSession()
        setPreview({
          status: "failed",
          summary: loginRequiredMessage,
          lastGeneratedAt: null,
          failReason: loginRequiredMessage,
          resultImageUrl: null,
        })
        return
      }

      if (errorMessage.includes("当前账号已被禁用")) {
        void refreshSession()
        setPreview({
          status: "failed",
          summary: disabledAccountMessage,
          lastGeneratedAt: null,
          failReason: disabledAccountMessage,
          resultImageUrl: null,
        })
        return
      }

      const publicMessage = getPublicFailureMessage(errorMessage, genericTaskDetailFailureMessage)

      setPreview((current) => ({
        ...current,
        status: current.status === "idle" ? "queued" : current.status,
        summary: publicMessage === genericTaskDetailFailureMessage ? genericTaskSyncRetryMessage : publicMessage,
        failReason: null,
      }))

      schedulePoll(taskNo)
    }
  }

  async function generateTryOn() {
    if (!isLoggedIn) {
      setSelectedNodeId("trigger")
      setPreview({
        status: "failed",
        summary: loginRequiredMessage,
        lastGeneratedAt: null,
        failReason: loginRequiredMessage,
        resultImageUrl: null,
      })
      void refreshSession()
      return
    }

    if (isDisabled) {
      setSelectedNodeId("trigger")
      setPreview({
        status: "failed",
        summary: disabledAccountMessage,
        lastGeneratedAt: null,
        failReason: disabledAccountMessage,
        resultImageUrl: null,
      })
      void refreshSession()
      return
    }

    if (!modelAsset) {
      setSelectedNodeId("model-asset")
      setPreview({
        status: "failed",
        summary: "请先上传模特图，再开始生成试衣任务。",
        lastGeneratedAt: null,
        failReason: "请先上传模特图，再开始生成试衣任务。",
        resultImageUrl: null,
      })
      return
    }

    if (!garmentAsset) {
      setSelectedNodeId("garment-asset")
      setPreview({
        status: "failed",
        summary: "请先上传服饰图，再开始生成试衣任务。",
        lastGeneratedAt: null,
        failReason: "请先上传服饰图，再开始生成试衣任务。",
        resultImageUrl: null,
      })
      return
    }

    if (!formState.providerKey || !formState.modelKey) {
      setSelectedNodeId("engine")
      setPreview({
        status: "failed",
        summary: "请先选择可用服务商与模型。",
        lastGeneratedAt: null,
        failReason: "请先选择可用服务商与模型。",
        resultImageUrl: null,
      })
      return
    }

    if (!formState.prompt.trim()) {
      setSelectedNodeId("prompt")
      setPreview({
        status: "failed",
        summary: "请先补充提示词与试衣参数。",
        lastGeneratedAt: null,
        failReason: "请先补充提示词与试衣参数。",
        resultImageUrl: null,
      })
      return
    }

    stopPolling()

    try {
      const latestSession = await refreshSession()
      const latestPoints = latestSession.user?.points ?? 0

      if (!latestSession.loggedIn || !latestSession.user) {
        setSelectedNodeId("trigger")
        setPreview({
          status: "failed",
          summary: loginRequiredMessage,
          lastGeneratedAt: null,
          failReason: loginRequiredMessage,
          resultImageUrl: null,
        })
        return
      }

      if (latestSession.isDisabled) {
        setSelectedNodeId("trigger")
        setPreview({
          status: "failed",
          summary: disabledAccountMessage,
          lastGeneratedAt: null,
          failReason: disabledAccountMessage,
          resultImageUrl: null,
        })
        return
      }

      if (latestPoints < taskCostPoints) {
        setSelectedNodeId("output")
        setPreview({
          status: "failed",
          summary: `积分不足（当前 ${latestPoints}，需要 ${taskCostPoints}）`,
          lastGeneratedAt: null,
          failReason: `积分不足（当前 ${latestPoints}，需要 ${taskCostPoints}）`,
          resultImageUrl: null,
        })
        return
      }

      setSelectedNodeId("output")
      setPreview({
        status: "uploading",
        summary: "正在上传模特图和服饰图，请稍候...",
        lastGeneratedAt: null,
        resultImageUrl: null,
        failReason: null,
      })

      const [uploadedModel, uploadedGarment] = await Promise.all([
        resolveSelectedAssetUpload(modelAsset, "model"),
        resolveSelectedAssetUpload(garmentAsset, "garment"),
      ])

      if (!uploadedModel.fileName || !uploadedModel.fileUrl || !uploadedGarment.fileName || !uploadedGarment.fileUrl) {
        throw new Error("历史素材地址缺失，请重新上传模特图和服饰图后再试")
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
        summary: "素材上传完成，正在创建试衣任务并投递队列...",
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
        summary: `任务 ${createdTask.taskNo} 已创建，正在等待处理。`,
        lastGeneratedAt: null,
        taskNo: createdTask.taskNo,
      })

      routeTaskLoadKeyRef.current = `${createdTask.taskNo}::${isLoggedIn ? 1 : 0}::${isDisabled ? 1 : 0}::${catalogState.status}`
      navigate(`/wardrobe/${createdTask.taskNo}`)
      void pollTask(createdTask.taskNo)
      void refreshSession()
    } catch (error) {
      const errorMessage = getErrorMessage(error)

      if (errorMessage.includes("请先登录")) {
        void refreshSession()
      }

      const publicMessage = getPublicFailureMessage(errorMessage, genericTaskCreateFailureMessage)
      setPreview({
        status: "failed",
        summary: publicMessage,
        lastGeneratedAt: null,
        failReason: publicMessage,
        resultImageUrl: null,
      })
    }
  }

  const handleGenerate = () => {
    void generateTryOn()
  }

  const onNodesChange = useMemo<OnNodesChange<WorkflowNode>>(
    () => (changes) => {
      setNodes((current) => applyNodeChanges(changes, current))
    },
    [],
  )

  const handleResetLayout = () => {
    setNodes((current) => layoutWorkflowNodes(current))
  }

  const handleAddNode = (kind: WorkflowNodeTemplateKind) => {
    const nodeId = `custom-${kind}-${customNodeCounterRef.current++}`
    const selectedNode = nodes.find((item) => item.id === selectedNodeId)
    const defaultSourceId = kind === "output" ? "prompt" : "trigger"
    const sourceId = selectedNode && selectedNode.data.kind !== "output" ? selectedNode.id : defaultSourceId
    const customIndex = nodes.filter((node) => !node.data.isCore).length
    const newNode = createCustomNode(nodeId, kind, customIndex)
    const newEdge: Edge = {
      id: `edge-custom-${customEdgeCounterRef.current++}`,
      source: sourceId,
      target: nodeId,
    }

    setNodes((current) => [...current, newNode])
    setEdges((current) => [...current, newEdge])
    setSelectedNodeId(nodeId)
    setDialogMode("create")
    setDialogDraft(createDialogDraftForNode(newNode))
    setEditingNodeId(nodeId)
  }

  const handleDialogSave = () => {
    if (!editingNode) {
      return
    }

    if (editingNode.data.binding === "model-asset") {
      replacePrimaryAsset("model", dialogDraft.asset)
      resetEditorState()
      return
    }

    if (editingNode.data.binding === "garment-asset") {
      replacePrimaryAsset("garment", dialogDraft.asset)
      resetEditorState()
      return
    }

    if (editingNode.data.binding === "prompt") {
      setFormState((current) =>
        normalizeFormSelection(
          {
            ...current,
            prompt: dialogDraft.textValue,
            garmentType: dialogDraft.garmentType,
            fitPriority: dialogDraft.fitPriority,
            strength: dialogDraft.strength,
          },
          providerOptions,
        ),
      )
      resetEditorState()
      return
    }

    if (editingNode.data.binding === "engine") {
      setFormState((current) =>
        normalizeFormSelection(
          {
            ...current,
            providerKey: dialogDraft.providerKey,
            modelKey: dialogDraft.modelKey,
          },
          providerOptions,
        ),
      )
      resetEditorState()
      return
    }

    setNodes((current) =>
      current.map((node) => {
        if (node.id !== editingNode.id) {
          return node
        }

        const previousAsset = node.data.config?.asset ?? null
        if (previousAsset?.previewUrl !== dialogDraft.asset?.previewUrl) {
          revokeAssetPreview(previousAsset)
        }

        const nextConfig: WorkflowNodeConfig =
          node.data.binding === "custom-upload"
            ? { ...node.data.config, asset: dialogDraft.asset }
            : node.data.binding === "custom-model-call"
              ? {
                  ...node.data.config,
                  providerKey: dialogDraft.providerKey,
                  modelKey: dialogDraft.modelKey,
                }
              : {
                  ...node.data.config,
                  textValue: dialogDraft.textValue,
                }

        return {
          ...node,
          data: {
            ...node.data,
            config: nextConfig,
          },
        }
      }),
    )

    resetEditorState()
  }

  useEffect(() => {
    nodesRef.current = nodes
  }, [nodes])

  useEffect(() => {
    let cancelled = false

    void getTryOnProviderOptions()
      .then((response) => {
        if (cancelled) {
          return
        }

        const list = response.list
        if (list.length > 0) {
          setCatalogState({ status: "ready", providers: list })
          setFormState((current) => normalizeFormSelection(current, list))
        } else {
          setCatalogState({ status: "empty" })
        }
      })
      .catch((error) => {
        if (cancelled) {
          return
        }

        setCatalogState({
          status: "error",
          message: error instanceof Error ? error.message : "加载 AI 服务商列表失败",
        })
      })

    return () => {
      cancelled = true
    }
  }, [])

  // 这里通过 routeTaskLoadKeyRef 保证同一条件下只触发一次详情回填，避免重复请求与重复轮询。
  /* eslint-disable react-hooks/exhaustive-deps */
  useEffect(() => {
    if (!routeTaskNo) {
      routeTaskLoadKeyRef.current = null
      return
    }

    if (isSessionLoading || catalogState.status === "loading") {
      return
    }

    const loadKey = `${routeTaskNo}::${isLoggedIn ? 1 : 0}::${isDisabled ? 1 : 0}::${catalogState.status}`
    if (routeTaskLoadKeyRef.current === loadKey) {
      return
    }

    routeTaskLoadKeyRef.current = loadKey
    void loadTaskDetailByTaskNo(routeTaskNo, genericTaskDetailFailureMessage, { showErrorToast: true })
  }, [catalogState.status, isDisabled, isLoggedIn, isSessionLoading, routeTaskNo])
  /* eslint-enable react-hooks/exhaustive-deps */

  useEffect(() => {
    return () => {
      stopPolling()
      revokeAssetPreview(modelAsset)
      revokeAssetPreview(garmentAsset)
      nodesRef.current.forEach((node) => revokeAssetPreview(node.data.config?.asset ?? null))
    }
  }, [garmentAsset, modelAsset])

  useEffect(() => {
    setNodes((current) =>
      current.map((node) => ({
        ...node,
        data: resolveWorkflowNodeData({
          node,
          catalogState,
          providerOptions,
          formState,
          modelAsset,
          garmentAsset,
          preview,
        }),
      })),
    )
  }, [catalogState, formState, garmentAsset, modelAsset, preview, providerOptions])

  useEffect(() => {
    setNodes((current) =>
      current.map((node) =>
        node.selected === (node.id === selectedNodeId)
          ? node
          : {
              ...node,
              selected: node.id === selectedNodeId,
            },
      ),
    )
  }, [selectedNodeId])

  const readinessItems = [
    {
      label: "模特图",
      ready: !!modelAsset,
      detail: modelAsset?.name ?? "待上传",
      nodeId: "model-asset",
    },
    {
      label: "服饰图",
      ready: !!garmentAsset,
      detail: garmentAsset?.name ?? "待上传",
      nodeId: "garment-asset",
    },
    {
      label: "模型调用",
      ready: !!formState.providerKey && !!formState.modelKey,
      detail: currentProvider ? `${currentProvider.label} / ${currentModelOptions.find((item) => item.modelKey === formState.modelKey)?.label ?? "待选择"}` : "待选择",
      nodeId: "engine",
    },
    {
      label: "提示词",
      ready: !!formState.prompt.trim(),
      detail: formState.prompt.trim() ? truncateText(formState.prompt.trim(), 36) : "待填写",
      nodeId: "prompt",
    },
  ]

  const canRunSafely = readinessItems.every((item) => item.ready) && catalogState.status === "ready"
  const interactiveNodes = useMemo(
    () =>
      nodes.map((node) => ({
        ...node,
        data: {
          ...node.data,
          actions: {
            onSelect: setSelectedNodeId,
            onEdit: openNodeEditor,
          },
        },
      })),
    [nodes, openNodeEditor],
  )

  return (
    <div className="space-y-6 pb-8">
      <div className="flex flex-col gap-3 lg:flex-row lg:items-end lg:justify-between">
        <div className="space-y-2">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="secondary">Wardrobe Workflow</Badge>
            <Badge variant="outline">双击节点编辑</Badge>
            <Badge variant="outline">支持新增节点</Badge>
          </div>
          <div>
            <h1 className="text-2xl font-semibold tracking-tight text-foreground">流程式试衣工作台</h1>
            <p className="text-sm text-muted-foreground">
              核心试衣节点已抽象为上传、文本输入、模型调用、输出；扩展节点可继续添加并独立保存配置。
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Button type="button" variant="outline" onClick={() => selectedNode && openNodeEditor(selectedNode.id)} disabled={!selectedNode}>
            <Sparkles className="size-4" />
            配置当前节点
          </Button>
          <Button type="button" onClick={handleGenerate} disabled={isBusy || catalogState.status === "loading"}>
            <WandSparkles className="size-4" />
            {isBusy ? "执行中..." : "生成试衣结果"}
          </Button>
        </div>
      </div>

      <WorkflowEditor
        nodes={interactiveNodes}
        edges={edges}
        onNodesChange={onNodesChange}
        onResetLayout={handleResetLayout}
        onAddNode={handleAddNode}
        nodeTemplates={workflowNodeTemplates}
      />

      <div className="grid gap-6 2xl:grid-cols-[minmax(0,1.1fr)_minmax(360px,0.9fr)]">
        <div className="space-y-6">
          <Card className="rounded-3xl bg-card/78 shadow-[0_16px_40px_rgba(15,23,42,0.05)] backdrop-blur-sm">
            <CardHeader className="pb-3">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                  <CardTitle className="text-base">当前节点</CardTitle>
                  <CardDescription>单击节点查看状态，双击节点直接弹出配置 Dialog。</CardDescription>
                </div>
                {selectedNode ? (
                  <Badge variant={getStatusBadgeVariant(selectedNode.data.status)}>
                    {selectedNode.data.status === "ready"
                      ? "已配置"
                      : selectedNode.data.status === "running"
                        ? "执行中"
                        : selectedNode.data.status === "warning"
                          ? "待补充"
                          : "待开始"}
                  </Badge>
                ) : null}
              </div>
            </CardHeader>
            <CardContent className="space-y-4">
              {selectedNode ? (
                <>
                  <div className="rounded-2xl border border-border bg-muted/15 p-4">
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge variant="outline">{getBindingLabel(selectedNode.data.binding)}</Badge>
                      <Badge variant="secondary">{selectedNode.data.isCore ? "核心节点" : "扩展节点"}</Badge>
                    </div>
                    <h2 className="mt-3 text-lg font-semibold text-foreground">{selectedNode.data.title}</h2>
                    <p className="mt-2 text-sm leading-6 text-muted-foreground">{selectedNode.data.description ?? selectedNode.data.summary}</p>
                    <p className="mt-2 text-sm text-foreground">{selectedNode.data.summary}</p>
                  </div>

                  <div className="grid gap-3 md:grid-cols-2">
                    {readinessItems.map((item) => (
                      <button
                        key={item.label}
                        type="button"
                        className={cn(
                          "rounded-2xl border p-4 text-left transition-colors",
                          item.ready ? "border-primary/25 bg-primary/5" : "border-border bg-muted/10 hover:bg-muted/20",
                        )}
                        onClick={() => setSelectedNodeId(item.nodeId)}
                      >
                        <div className="flex items-center justify-between gap-3">
                          <span className="text-sm font-medium text-foreground">{item.label}</span>
                          <Badge variant={item.ready ? "default" : "outline"}>{item.ready ? "就绪" : "待补充"}</Badge>
                        </div>
                        <p className="mt-2 text-xs leading-5 text-muted-foreground">{item.detail}</p>
                      </button>
                    ))}
                  </div>

                  <div className="flex flex-wrap items-center gap-2">
                    <Button type="button" variant="outline" onClick={() => openNodeEditor(selectedNode.id)}>
                      双击配置当前节点
                    </Button>
                    {selectedNode.id !== "output" ? (
                      <Button type="button" variant="outline" onClick={() => setSelectedNodeId("output")}>
                        查看最终输出
                      </Button>
                    ) : null}
                  </div>
                </>
              ) : null}
            </CardContent>
          </Card>

          <Card className="rounded-3xl bg-card/78 shadow-[0_16px_40px_rgba(15,23,42,0.05)] backdrop-blur-sm">
            <CardHeader className="pb-3">
              <CardTitle className="text-base">执行与扩展说明</CardTitle>
              <CardDescription>当前主链路仍由核心节点驱动，新增的扩展节点已支持本地配置与画布管理。</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="grid gap-3 md:grid-cols-2">
                <StatusItem label="登录态" value={!isLoggedIn ? "未登录" : isDisabled ? "账号已禁用" : "可执行"} />
                <StatusItem label="当前积分" value={`${currentPoints}`} />
                <StatusItem label="核心节点完整度" value={canRunSafely ? "已满足执行条件" : "仍需补全"} />
                <StatusItem label="当前任务" value={preview.taskNo ?? routeTaskNo ?? "未创建"} />
              </div>

              {catalogState.status === "loading" ? (
                <div className="flex items-center gap-2 text-sm text-muted-foreground">
                  <Spinner className="size-4 text-muted-foreground" />
                  正在加载服务商与模型...
                </div>
              ) : null}

              {catalogState.status === "error" ? (
                <div className="rounded-2xl border border-border bg-muted/15 p-4 text-sm text-muted-foreground">
                  {catalogState.message}
                </div>
              ) : null}

              <div className="rounded-2xl border border-dashed border-border bg-muted/10 p-4 text-sm leading-6 text-muted-foreground">
                说明：新增的上传 / 文本 / 模型调用 / 输出节点已经可以添加、布局、双击打开 Dialog 并保存自身配置；当前真正提交试衣任务时，仍使用 6 个核心节点的配置作为主链路输入。
              </div>
            </CardContent>
          </Card>
        </div>

        <PreviewPanel preview={preview} title="最终试衣输出" sticky={false} fullHeight={false} />
      </div>

      <WorkflowNodeConfigDialog
        open={!!editingNodeId}
        node={editingNode}
        definition={editingDefinition}
        mode={dialogMode}
        draft={dialogDraft}
        runtime={{
          catalogState,
          providerOptions,
          preview,
          isBusy,
        }}
        onOpenChange={(open) => {
          if (!open) {
            resetEditorState({ revokeUnsavedAsset: true })
          }
        }}
        onSave={handleDialogSave}
        onGenerate={handleGenerate}
        onOpenTaskRoute={(taskNo) => navigate(`/wardrobe/${taskNo}`)}
        onDraftChange={setDialogDraft}
        onAssetChange={replaceDraftAsset}
        normalizeProviderModelSelection={(providerKey, modelKey) =>
          normalizeProviderModelSelection(providerKey, modelKey, providerOptions)
        }
      />
    </div>
  )
}

function StatusItem({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-2xl border border-border bg-muted/10 p-4">
      <p className="text-xs text-muted-foreground">{label}</p>
      <p className="mt-1 text-sm font-medium text-foreground">{value}</p>
    </div>
  )
}