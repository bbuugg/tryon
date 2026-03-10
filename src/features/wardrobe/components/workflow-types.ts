import type { Node } from "@xyflow/react"

import type { SelectedImageAsset } from "@/features/virtual-try-on/types"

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

export type WorkflowNodeConfig = {
  asset?: SelectedImageAsset | null
  textValue?: string
  providerKey?: string
  modelKey?: string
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
}

export type WorkflowNodeTemplate = {
  kind: WorkflowNodeTemplateKind
  label: string
  description: string
}

export type WorkflowNode = Node<WorkflowNodeData, "step">