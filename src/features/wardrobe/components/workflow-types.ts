import type { Node } from "@xyflow/react"

import type {
  FitPriority,
  GarmentType,
  PreviewState,
  ProviderCatalogState,
  SelectedImageAsset,
  TryOnFormState,
  TryOnProviderOption,
  TryOnTaskDetail,
} from "@/features/virtual-try-on/types"

export type WorkflowNodeKind = "trigger" | "upload" | "text-input" | "model-call" | "output"

export type WorkflowNodeBinding =
  | "trigger"
  | "model-asset"
  | "garment-asset"
  | "engine"
  | "prompt"
  | "output"
  | "custom-upload"
  | "custom-text"
  | "custom-model-call"
  | "custom-output"

export type WorkflowNodeTemplateKind = Exclude<WorkflowNodeKind, "trigger">

export type WorkflowNodeStatus = "idle" | "ready" | "warning" | "running"

export type WorkflowDialogMode = "create" | "edit"

export type WorkflowValueType = "control" | "image" | "text" | "model-config" | "render-request" | "render-result" | "any"

export type WorkflowGraphRole = "entry" | "processing" | "terminal"

export type WorkflowInputPortDefinition = {
  id: string
  label: string
  description?: string
  accepts: WorkflowValueType[]
  required?: boolean
  multiple?: boolean
  minConnections?: number
}

export type WorkflowOutputPortDefinition = {
  id: string
  label: string
  description?: string
  produces: WorkflowValueType[]
}

export type WorkflowNodeGraphSpec = {
  role: WorkflowGraphRole
  inputs: WorkflowInputPortDefinition[]
  outputs: WorkflowOutputPortDefinition[]
}

export type WorkflowGraphValidationSeverity = "error" | "warning"

export type WorkflowGraphValidationCode =
  | "invalid-connection"
  | "duplicate-edge"
  | "cycle"
  | "missing-required-input"
  | "disconnected-node"
  | "dangling-node"
  | "unreachable-output"

export type WorkflowGraphValidationIssue = {
  id: string
  severity: WorkflowGraphValidationSeverity
  code: WorkflowGraphValidationCode
  message: string
  nodeId?: string
  edgeId?: string
}

export type WorkflowGraphValidationResult = {
  issues: WorkflowGraphValidationIssue[]
  blockingIssues: WorkflowGraphValidationIssue[]
  warnings: WorkflowGraphValidationIssue[]
  isValid: boolean
}

export type WorkflowExecutionPhase = "idle" | "uploading-assets" | "creating-task" | "polling" | "succeeded" | "failed"

export type WorkflowExecutionIssue = {
  nodeId?: string
  message: string
}

export type WorkflowCoreExecutionInputs = {
  providerKey: string
  modelKey: string
  prompt: string
  promptSegments: string[]
  promptContextNodeIds: string[]
  garmentType: GarmentType
  fitPriority: FitPriority
  strength: number
  modelAssetNodeId: string
  garmentAssetNodeId: string
  modelConfigNodeId: string
}

export type WorkflowExecutionPlan = {
  activeNodeIds: string[]
  orderedNodeIds: string[]
  promptNodeId: string
  outputNodeId: string
  modelConfigNodeId: string | null
  promptContextNodeIds: string[]
  issues: WorkflowExecutionIssue[]
  coreInputs: WorkflowCoreExecutionInputs | null
}

export type WorkflowAssetSnapshot = {
	name: string
	fileUrl: string
	sourceFileName?: string
	uploadedFileName?: string
	uploadedFileUrl?: string
}

export type WorkflowNodeConfigSnapshot = Omit<WorkflowNodeConfig, "asset"> & {
	asset?: WorkflowAssetSnapshot | null
}

export type WorkflowNodeSnapshot = {
	id: string
	type: "step"
	position: {
		x: number
		y: number
	}
	data: {
		binding: WorkflowNodeBinding
		kind: WorkflowNodeKind
		isCore?: boolean
		config?: WorkflowNodeConfigSnapshot
	}
}

export type WorkflowEdgeSnapshot = {
	id: string
	source: string
	target: string
	sourceHandle?: string | null
	targetHandle?: string | null
}

export type WorkflowSnapshot = {
	version: number
	formState: TryOnFormState
	modelAsset: WorkflowAssetSnapshot | null
	garmentAsset: WorkflowAssetSnapshot | null
	nodes: WorkflowNodeSnapshot[]
	edges: WorkflowEdgeSnapshot[]
	selectedNodeId?: string
	customNodeCounter: number
	customEdgeCounter: number
}

export type WorkflowCompiledPlanSnapshot = WorkflowExecutionPlan

export type WorkflowRunTaskItem = {
	taskKey: string
	displayName: string
	binding: string
	taskType: string
	status: string
	sortOrder: number
	predecessorTaskKeys: string[]
	successorTaskKeys: string[]
	tryOnTaskNo: string
}

export type WorkflowTaskDetail = TryOnTaskDetail & {
	tryOnTaskNo: string
	workflowNo: string
	workflowName: string
	workflowSnapshotJson: string
	compiledPlanJson: string
	runTasks: WorkflowRunTaskItem[]
}

export type WorkflowExecutionCompileResult =
  | {
      ok: true
      plan: WorkflowExecutionPlan
    }
  | {
      ok: false
      plan: WorkflowExecutionPlan
      issues: WorkflowExecutionIssue[]
      primaryIssue: WorkflowExecutionIssue
    }

export type WorkflowExecutionNodeState = {
  status: WorkflowNodeStatus
  summary?: string
  hint?: string
}

export type WorkflowNodeConfig = {
  displayName?: string
  asset?: SelectedImageAsset | null
  textValue?: string
  providerKey?: string
  modelKey?: string
}

export type WorkflowDialogDraft = {
  displayName: string
  asset: SelectedImageAsset | null
  textValue: string
  providerKey: string
  modelKey: string
  garmentType: GarmentType
  fitPriority: FitPriority
  strength: number
}

export type WorkflowNodeActions = {
  onSelect?: (nodeId: string) => void
  onEdit?: (nodeId: string) => void
}

export type WorkflowDialogFieldKey = keyof WorkflowDialogDraft

export type WorkflowDialogSummaryValueSource =
  | "garment-type-label"
  | "fit-priority-label"
  | "strength"
  | "prompt-text"
  | "provider-label"
  | "model-label"
  | "preview-summary"
  | "preview-task-no"
  | "preview-updated-at"

export type WorkflowDialogField =
  | {
      id: string
      type: "info"
      text: string
    }
  | {
      id: string
      type: "file-upload"
      label: string
      accept?: string
      description?: string
    }
  | {
      id: string
      type: "preset-models"
      label: string
    }
  | {
      id: string
      type: "asset-preview"
      emptyText: string
    }
  | {
      id: string
      type: "textarea"
      key: "textValue"
      label: string
      placeholder?: string
      description?: string
      minHeightClassName?: string
    }
  | {
      id: string
      type: "prompt-presets"
      label: string
    }
  | {
      id: string
      type: "select"
      key: "providerKey" | "modelKey" | "garmentType" | "fitPriority"
      label: string
      placeholder?: string
      optionsSource: "provider" | "model" | "garmentType" | "fitPriority"
    }
  | {
      id: string
      type: "slider"
      key: "strength"
      label: string
      min: number
      max: number
      step: number
    }
  | {
      id: string
      type: "summary"
      title: string
      description?: string
      items: Array<{
        label: string
        source: WorkflowDialogSummaryValueSource
        fallback?: string
        maxLength?: number
      }>
    }
  | {
      id: string
      type: "output-info"
    }
  | {
      id: string
      type: "output-actions"
    }
  | {
      id: string
      type: "output-preview"
      emptyText: string
    }

export type WorkflowDialogSection = {
  id: string
  layout: "full" | "main" | "aside"
  surface?: "none" | "panel"
  fields: WorkflowDialogField[]
}

export type WorkflowNodeDefinition = {
  binding: WorkflowNodeBinding
  kind: WorkflowNodeKind
  title: string
  shortLabel: string
  hint: string
  description: string
  isCore: boolean
  template?: WorkflowNodeTemplate
  defaultConfig?: WorkflowNodeConfig
  graph: WorkflowNodeGraphSpec
  dialog: {
    editable: boolean
    sections: WorkflowDialogSection[]
  }
}

export type WorkflowDialogRuntime = {
  catalogState: ProviderCatalogState
  providerOptions: TryOnProviderOption[]
  preview: PreviewState
  isBusy: boolean
}

export type WorkflowNodeData = {
  kind: WorkflowNodeKind
  binding: WorkflowNodeBinding
  title: string
  summary: string
  hint?: string
  status: WorkflowNodeStatus
  description?: string
  isCore?: boolean
  config?: WorkflowNodeConfig
  actions?: WorkflowNodeActions
}

export type WorkflowNodeTemplate = {
  kind: WorkflowNodeTemplateKind
  label: string
  description: string
}

export type WorkflowNode = Node<WorkflowNodeData, "step">