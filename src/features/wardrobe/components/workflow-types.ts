import type { Node } from "@xyflow/react"

import type {
  FitPriority,
  GarmentType,
  PreviewState,
  ProviderCatalogState,
  SelectedImageAsset,
  TryOnProviderOption,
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

export type WorkflowNodeConfig = {
  asset?: SelectedImageAsset | null
  textValue?: string
  providerKey?: string
  modelKey?: string
}

export type WorkflowDialogDraft = {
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