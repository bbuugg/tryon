import { applyNodeChanges, type Edge, type OnNodesChange } from "@xyflow/react"
import {
  ImagePlus,
  Sparkles,
  WandSparkles,
} from "lucide-react"
import { useEffect, useMemo, useRef, useState } from "react"
import { useNavigate, useParams } from "react-router"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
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
  fitPriorityOptions,
  garmentTypeLabels,
  garmentTypeOptions,
  presetModelOptions,
  tryOnPresets,
} from "@/features/virtual-try-on/data/mock"
import { PreviewPanel } from "@/features/virtual-try-on/components/preview-panel"
import type {
  FitPriority,
  GarmentType,
  PreviewState,
  ProviderCatalogState,
  SelectedImageAsset,
  TryOnFormState,
  TryOnPresetModel,
  TryOnProviderOption,
  TryOnTaskDetail,
} from "@/features/virtual-try-on/types"

import { WorkflowEditor } from "./workflow-editor"
import type {
  WorkflowNode,
  WorkflowNodeBinding,
  WorkflowNodeConfig,
  WorkflowNodeData,
  WorkflowNodeStatus,
  WorkflowNodeTemplate,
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

const workflowNodeTemplates: WorkflowNodeTemplate[] = [
  {
    kind: "upload",
    label: "上传节点",
    description: "添加额外图片输入节点，可独立保存扩展素材。",
  },
  {
    kind: "text-input",
    label: "文本输入节点",
    description: "添加额外文本配置节点，适合补充说明、备注或提示词。",
  },
  {
    kind: "model-call",
    label: "模型调用节点",
    description: "添加扩展模型选择节点，保存独立 provider / model 配置。",
  },
  {
    kind: "output",
    label: "输出节点",
    description: "添加扩展输出终点，可保存说明文本或用于后续扩展。",
  },
]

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

type WorkflowDialogDraft = {
  asset: SelectedImageAsset | null
  textValue: string
  providerKey: string
  modelKey: string
  garmentType: GarmentType
  fitPriority: FitPriority
  strength: number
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

const coreNodePositions: Record<string, { x: number; y: number }> = {
  trigger: { x: 40, y: 170 },
  "model-asset": { x: 300, y: 40 },
  "garment-asset": { x: 300, y: 300 },
  engine: { x: 620, y: 170 },
  prompt: { x: 930, y: 170 },
  output: { x: 1240, y: 170 },
}

const coreEdgeDefinitions: Edge[] = [
  { id: "edge-trigger-model", source: "trigger", target: "model-asset" },
  { id: "edge-trigger-garment", source: "trigger", target: "garment-asset" },
  { id: "edge-model-engine", source: "model-asset", target: "engine" },
  { id: "edge-garment-engine", source: "garment-asset", target: "engine" },
  { id: "edge-engine-prompt", source: "engine", target: "prompt" },
  { id: "edge-prompt-output", source: "prompt", target: "output" },
]

const coreNodeDefinitions: Array<{
  id: string
  title: string
  kind: WorkflowNodeData["kind"]
  binding: WorkflowNodeBinding
  hint: string
  description: string
}> = [
  {
    id: "trigger",
    title: "开始试衣流程",
    kind: "trigger",
    binding: "trigger",
    hint: "流程入口",
    description: "流程从这里开始，下游核心节点用于完成试衣主链路。",
  },
  {
    id: "model-asset",
    title: "上传模特图",
    kind: "upload",
    binding: "model-asset",
    hint: "核心输入",
    description: "双击上传模特图，也可以直接选择项目内置的预设模特图。",
  },
  {
    id: "garment-asset",
    title: "上传服饰图",
    kind: "upload",
    binding: "garment-asset",
    hint: "核心输入",
    description: "双击上传服饰图，作为本次试衣任务的服装素材。",
  },
  {
    id: "engine",
    title: "模型调用",
    kind: "model-call",
    binding: "engine",
    hint: "核心配置",
    description: "选择 AI 服务商与模型，决定本次试衣任务的执行引擎。",
  },
  {
    id: "prompt",
    title: "文本参数",
    kind: "text-input",
    binding: "prompt",
    hint: "核心配置",
    description: "填写提示词并配置服饰类型、风格优先级和融合强度。",
  },
  {
    id: "output",
    title: "最终输出",
    kind: "output",
    binding: "output",
    hint: "最终结果",
    description: "展示试衣执行状态、任务编号和最终结果图。",
  },
]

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

function createPresetModelAsset(preset: TryOnPresetModel): SelectedImageAsset {
  return {
    name: preset.title,
    previewUrl: preset.previewUrl,
    sourceFileName: preset.fileName,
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

function getBindingLabel(binding: WorkflowNodeBinding) {
  switch (binding) {
    case "trigger":
      return "流程入口"
    case "model-asset":
      return "模特素材"
    case "garment-asset":
      return "服饰素材"
    case "engine":
      return "模型调用"
    case "prompt":
      return "提示词与参数"
    case "output":
      return "最终输出"
    case "custom-upload":
      return "扩展上传"
    case "custom-text":
      return "扩展文本"
    case "custom-model-call":
      return "扩展模型调用"
    case "custom-output":
      return "扩展输出"
  }
}

function getStatusBadgeVariant(status: WorkflowNodeStatus): "secondary" | "outline" | "default" {
  if (status === "ready") return "default"
  if (status === "warning") return "outline"
  return "secondary"
}

function getTemplateBinding(kind: WorkflowNodeTemplateKind): WorkflowNodeBinding {
  if (kind === "upload") return "custom-upload"
  if (kind === "text-input") return "custom-text"
  if (kind === "model-call") return "custom-model-call"
  return "custom-output"
}

function createBaseNodes(): WorkflowNode[] {
  return coreNodeDefinitions.map((definition) => ({
    id: definition.id,
    type: "step",
    position: coreNodePositions[definition.id] ?? { x: 0, y: 0 },
    data: {
      kind: definition.kind,
      binding: definition.binding,
      title: definition.title,
      summary: definition.description,
      hint: definition.hint,
      status: "idle",
      description: definition.description,
      isCore: true,
    },
  }))
}

function getCustomNodePosition(index: number) {
  return {
    x: 300 + (index % 3) * 320,
    y: 520 + Math.floor(index / 3) * 220,
  }
}

function layoutWorkflowNodes(nodes: WorkflowNode[]) {
  let customIndex = 0

  return nodes.map((node) => {
    if (node.data.isCore) {
      return {
        ...node,
        position: coreNodePositions[node.id] ?? node.position,
      }
    }

    const position = getCustomNodePosition(customIndex)
    customIndex += 1
    return {
      ...node,
      position,
    }
  })
}

function createCustomNode(id: string, kind: WorkflowNodeTemplateKind, customIndex: number): WorkflowNode {
  const binding = getTemplateBinding(kind)
  const titleMap: Record<WorkflowNodeTemplateKind, string> = {
    upload: "扩展上传节点",
    "text-input": "扩展文本节点",
    "model-call": "扩展模型节点",
    output: "扩展输出节点",
  }

  const descriptionMap: Record<WorkflowNodeBinding, string> = {
    trigger: "",
    "model-asset": "",
    "garment-asset": "",
    engine: "",
    prompt: "",
    output: "",
    "custom-upload": "保存一张额外素材图，当前仅作为扩展节点展示与配置。",
    "custom-text": "保存一段扩展文本，适合备注、风格补充或后续流程扩展。",
    "custom-model-call": "保存一组独立模型配置，当前不参与试衣主链路执行。",
    "custom-output": "保存额外输出说明，适合作为后续流程终点或扩展结果槽位。",
  }

  const config: WorkflowNodeConfig =
    binding === "custom-upload"
      ? { asset: null }
      : binding === "custom-model-call"
        ? { providerKey: "", modelKey: "" }
        : { textValue: "" }

  return {
    id,
    type: "step",
    position: getCustomNodePosition(customIndex),
    data: {
      kind,
      binding,
      title: titleMap[kind],
      summary: descriptionMap[binding],
      hint: "扩展节点",
      status: "idle",
      description: descriptionMap[binding],
      isCore: false,
      config,
    },
  }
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

  function createDialogDraftForNode(node: WorkflowNode): WorkflowDialogDraft {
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
  }

  const resetEditorState = (options?: { revokeUnsavedAsset?: boolean }) => {
    if (
      options?.revokeUnsavedAsset &&
      dialogDraft.asset?.previewUrl?.startsWith("blob:") &&
      dialogDraft.asset.previewUrl !== editingPersistedAsset?.previewUrl
    ) {
      revokeAssetPreview(dialogDraft.asset)
    }

    setEditingNodeId(null)
    setDialogDraft(emptyDialogDraft)
  }

  const openNodeEditor = (nodeId: string) => {
    const node = nodes.find((item) => item.id === nodeId)
    if (!node) {
      return
    }

    setSelectedNodeId(nodeId)
    setDialogDraft(createDialogDraftForNode(node))
    setEditingNodeId(nodeId)
  }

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
    const newEdge: Edge = {
      id: `edge-custom-${customEdgeCounterRef.current++}`,
      source: sourceId,
      target: nodeId,
    }

    setNodes((current) => {
      const customIndex = current.filter((node) => !node.data.isCore).length
      return [...current, createCustomNode(nodeId, kind, customIndex)]
    })
    setEdges((current) => [...current, newEdge])
    setSelectedNodeId(nodeId)
    setDialogDraft(createDialogDraftForNode(createCustomNode(nodeId, kind, 0)))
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

  const renderDialogBody = () => {
    if (!editingNode) {
      return null
    }

    const binding = editingNode.data.binding
    const dialogModelOptions =
      providerOptions.find((item) => item.providerKey === dialogDraft.providerKey)?.models ?? []

    if (binding === "trigger") {
      return (
        <div className="rounded-2xl border border-dashed border-border bg-muted/20 p-4 text-sm text-muted-foreground">
          这是流程入口节点，本身无需配置。请双击下游节点完成素材上传、文本输入、模型选择与输出查看。
        </div>
      )
    }

    if (binding === "model-asset" || binding === "garment-asset" || binding === "custom-upload") {
      const isModelAsset = binding === "model-asset"

      return (
        <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_300px]">
          <div className="space-y-5">
            <div className="space-y-2">
              <label className="text-sm font-medium text-foreground">上传图片</label>
              <Input
                type="file"
                accept="image/*"
                onChange={(event) => {
                  const file = event.currentTarget.files?.[0] ?? null
                  replaceDraftAsset(
                    file
                      ? {
                          file,
                          name: file.name,
                          previewUrl: URL.createObjectURL(file),
                        }
                      : null,
                  )
                  event.currentTarget.value = ""
                }}
              />
              <p className="text-xs text-muted-foreground">支持 JPG / PNG / WebP，图片越清晰生成效果越稳定。</p>
            </div>

            {isModelAsset ? (
              <div className="space-y-2">
                <label className="text-sm font-medium text-foreground">快捷预设模特</label>
                <div className="grid gap-2 sm:grid-cols-3">
                  {presetModelOptions.map((preset) => (
                    <Button
                      key={preset.id}
                      type="button"
                      variant="outline"
                      className="h-auto justify-start px-3 py-2 text-left"
                      onClick={() => replaceDraftAsset(createPresetModelAsset(preset))}
                    >
                      <span className="line-clamp-2">{preset.title}</span>
                    </Button>
                  ))}
                </div>
              </div>
            ) : null}
          </div>

          <AssetPreviewCard asset={dialogDraft.asset} emptyText="上传后会在这里显示当前节点素材预览。" />
        </div>
      )
    }

    if (binding === "prompt") {
      return (
        <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
          <div className="space-y-5">
            <div className="space-y-2">
              <label className="text-sm font-medium text-foreground">提示词</label>
              <Textarea
                className="min-h-32"
                value={dialogDraft.textValue}
                onChange={(event) => setDialogDraft((current) => ({ ...current, textValue: event.target.value }))}
                placeholder="描述希望的试衣效果、风格和保真要求。"
              />
            </div>

            <div className="space-y-2">
              <label className="text-sm font-medium text-foreground">快捷预设</label>
              <div className="grid gap-2 sm:grid-cols-2">
                {tryOnPresets.map((preset) => (
                  <Button
                    key={preset.id}
                    type="button"
                    variant="outline"
                    className="h-auto justify-start px-3 py-2 text-left"
                    onClick={() =>
                      setDialogDraft((current) => ({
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

            <div className="grid gap-4 md:grid-cols-2">
              <div className="space-y-2">
                <label className="text-sm font-medium text-foreground">服饰类型</label>
                <Select
                  value={dialogDraft.garmentType}
                  onValueChange={(value) => setDialogDraft((current) => ({ ...current, garmentType: value as GarmentType }))}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue placeholder="选择服饰类型" />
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

              <div className="space-y-2">
                <label className="text-sm font-medium text-foreground">风格优先级</label>
                <Select
                  value={dialogDraft.fitPriority}
                  onValueChange={(value) => setDialogDraft((current) => ({ ...current, fitPriority: value as FitPriority }))}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue placeholder="选择优先级" />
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

            <div className="space-y-3 rounded-2xl border border-border bg-muted/15 p-4">
              <div className="flex items-center justify-between gap-3">
                <label className="text-sm font-medium text-foreground">融合强度</label>
                <span className="text-sm font-medium text-primary">{dialogDraft.strength}</span>
              </div>
              <Slider
                min={0}
                max={100}
                step={1}
                value={[dialogDraft.strength]}
                onValueChange={(value) =>
                  setDialogDraft((current) => ({ ...current, strength: Math.max(0, Math.min(100, value[0] ?? current.strength)) }))
                }
              />
            </div>
          </div>

          <div className="space-y-3 rounded-2xl border border-border bg-muted/15 p-4">
            <p className="text-sm font-medium text-foreground">当前参数摘要</p>
            <InfoRow label="服饰类型" value={garmentTypeLabels[dialogDraft.garmentType]} />
            <InfoRow label="风格优先级" value={fitPriorityLabels[dialogDraft.fitPriority]} />
            <InfoRow label="融合强度" value={String(dialogDraft.strength)} />
            <InfoRow label="提示词" value={dialogDraft.textValue.trim() ? truncateText(dialogDraft.textValue.trim(), 72) : "未填写"} />
          </div>
        </div>
      )
    }

    if (binding === "custom-text" || binding === "custom-output") {
      return (
        <div className="space-y-3">
          <label className="text-sm font-medium text-foreground">{binding === "custom-output" ? "输出说明" : "文本内容"}</label>
          <Textarea
            className="min-h-40"
            value={dialogDraft.textValue}
            onChange={(event) => setDialogDraft((current) => ({ ...current, textValue: event.target.value }))}
            placeholder={binding === "custom-output" ? "说明该输出节点承载的结果或用途。" : "填写扩展文本内容。"}
          />
          <p className="text-xs text-muted-foreground">
            该扩展节点当前先保存本地配置，不参与试衣任务主链路执行，可作为后续能力扩展的占位节点。
          </p>
        </div>
      )
    }

    if (binding === "engine" || binding === "custom-model-call") {
      if (catalogState.status === "loading") {
        return (
          <div className="flex items-center gap-2 rounded-2xl border border-border bg-muted/20 p-4 text-sm text-muted-foreground">
            <Spinner className="size-4 text-muted-foreground" />
            正在加载模型列表...
          </div>
        )
      }

      if (catalogState.status === "error") {
        return (
          <div className="rounded-2xl border border-border bg-muted/20 p-4 text-sm text-muted-foreground">
            {catalogState.message}
          </div>
        )
      }

      if (catalogState.status === "empty") {
        return (
          <div className="rounded-2xl border border-border bg-muted/20 p-4 text-sm text-muted-foreground">
            当前没有可用模型，请先在系统设置中完成配置。
          </div>
        )
      }

      return (
        <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_280px]">
          <div className="space-y-4">
            <div className="space-y-2">
              <label className="text-sm font-medium text-foreground">服务商</label>
              <Select
                value={dialogDraft.providerKey || undefined}
                onValueChange={(value) => {
                  const normalized = normalizeProviderModelSelection(value, "", providerOptions)
                  setDialogDraft((current) => ({
                    ...current,
                    providerKey: normalized.providerKey,
                    modelKey: normalized.modelKey,
                  }))
                }}
              >
                <SelectTrigger className="w-full">
                  <SelectValue placeholder="选择服务商" />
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

            <div className="space-y-2">
              <label className="text-sm font-medium text-foreground">模型</label>
              <Select
                value={dialogDraft.modelKey || undefined}
                onValueChange={(value) => setDialogDraft((current) => ({ ...current, modelKey: value }))}
              >
                <SelectTrigger className="w-full">
                  <SelectValue placeholder="选择模型" />
                </SelectTrigger>
                <SelectContent>
                  {dialogModelOptions.map((option) => (
                    <SelectItem key={option.modelKey} value={option.modelKey}>
                      {option.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>

          <div className="space-y-3 rounded-2xl border border-border bg-muted/15 p-4">
            <p className="text-sm font-medium text-foreground">当前模型说明</p>
            <InfoRow
              label="服务商"
              value={providerOptions.find((item) => item.providerKey === dialogDraft.providerKey)?.label ?? "未选择"}
            />
            <InfoRow
              label="模型"
              value={dialogModelOptions.find((item) => item.modelKey === dialogDraft.modelKey)?.label ?? "未选择"}
            />
            {binding === "custom-model-call" ? (
              <p className="text-xs leading-5 text-muted-foreground">
                扩展模型节点当前只保存配置，不参与主链路执行，后续可以继续把它接入真正的多分支流程。
              </p>
            ) : null}
          </div>
        </div>
      )
    }

    if (binding === "output") {
      return (
        <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
          <div className="space-y-4">
            <div className="rounded-2xl border border-border bg-muted/15 p-4">
              <div className="space-y-2">
                <InfoRow label="当前状态" value={preview.summary} />
                <InfoRow label="任务编号" value={preview.taskNo ?? "尚未创建任务"} />
                <InfoRow
                  label="最后更新"
                  value={preview.lastGeneratedAt ? new Date(preview.lastGeneratedAt).toLocaleString() : "暂无"}
                />
              </div>
            </div>

            <div className="flex flex-wrap gap-2">
              <Button type="button" onClick={handleGenerate} disabled={isBusy || catalogState.status === "loading"}>
                <WandSparkles className="size-4" />
                {isBusy ? "正在执行..." : "重新生成"}
              </Button>
              {preview.taskNo ? (
                <Button type="button" variant="outline" onClick={() => navigate(`/wardrobe/${preview.taskNo}`)}>
                  打开任务路由
                </Button>
              ) : null}
            </div>
          </div>

          <AssetPreviewCard
            asset={preview.resultImageUrl ? { name: "试衣结果", previewUrl: preview.resultImageUrl } : null}
            emptyText="生成成功后，这里会显示当前任务的试衣结果图。"
          />
        </div>
      )
    }

    return null
  }

  const dialogIsEditable =
    editingNode?.data.binding !== "trigger" &&
    editingNode?.data.binding !== "output"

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
        nodes={nodes}
        edges={edges}
        onNodesChange={onNodesChange}
        onSelectNode={setSelectedNodeId}
        onNodeDoubleClick={openNodeEditor}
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

      <Dialog open={!!editingNodeId} onOpenChange={(open) => !open && resetEditorState({ revokeUnsavedAsset: true })}>
        <DialogContent className="w-[min(94vw,1040px)] max-w-[1040px]">
          <DialogHeader>
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="outline">{editingNode ? getBindingLabel(editingNode.data.binding) : "节点配置"}</Badge>
              {editingNode ? <Badge variant="secondary">{editingNode.data.isCore ? "核心节点" : "扩展节点"}</Badge> : null}
            </div>
            <DialogTitle>{editingNode?.data.title ?? "节点配置"}</DialogTitle>
            <DialogDescription>{editingNode?.data.description ?? editingNode?.data.summary}</DialogDescription>
          </DialogHeader>

          {renderDialogBody()}

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => resetEditorState({ revokeUnsavedAsset: true })}>
              取消
            </Button>
            {dialogIsEditable ? (
              <Button type="button" onClick={handleDialogSave}>
                保存配置
              </Button>
            ) : (
              <Button type="button" onClick={() => resetEditorState()}>
                关闭
              </Button>
            )}
          </DialogFooter>
        </DialogContent>
      </Dialog>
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

function InfoRow({ label, value }: { label: string; value: string }) {
  return (
    <div className="space-y-1">
      <p className="text-xs text-muted-foreground">{label}</p>
      <p className="text-sm leading-6 text-foreground">{value}</p>
    </div>
  )
}

function AssetPreviewCard({
  asset,
  emptyText,
}: {
  asset: Pick<SelectedImageAsset, "name" | "previewUrl"> | null
  emptyText: string
}) {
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