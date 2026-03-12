import { getWorkflowNodeDefinition } from "./workflow-node-registry"
import type { WorkflowCompiledPlanSnapshot, WorkflowGraphValidationResult, WorkflowNodeBinding, WorkflowNodeSnapshot, WorkflowSnapshot } from "./workflow-types"

function resolveLangGraphNodeType(binding: WorkflowNodeBinding) {
  switch (binding) {
    case "trigger":
      return "entry"
    case "model-asset":
    case "garment-asset":
    case "custom-upload":
      return "input"
    case "prompt":
    case "custom-text":
      return "text"
    case "engine":
    case "custom-model-call":
      return "model"
    case "output":
    case "custom-output":
      return "terminal"
  }
}

function resolveNodeConfig(snapshot: WorkflowSnapshot, node: WorkflowNodeSnapshot) {
  const displayName = node.data.config?.displayName

  switch (node.data.binding) {
    case "model-asset":
      return { displayName, asset: snapshot.modelAsset }
    case "garment-asset":
      return { displayName, asset: snapshot.garmentAsset }
    case "prompt":
      return {
        displayName,
        textValue: snapshot.formState.prompt,
        garmentType: snapshot.formState.garmentType,
        fitPriority: snapshot.formState.fitPriority,
        strength: snapshot.formState.strength,
      }
    case "engine":
      return {
        displayName,
        providerKey: snapshot.formState.providerKey,
        modelKey: snapshot.formState.modelKey,
      }
    default:
      return node.data.config ?? null
  }
}

export function buildLangGraphCompatibleJson(args: {
  snapshot: WorkflowSnapshot
  compiledPlan: WorkflowCompiledPlanSnapshot
  validation: WorkflowGraphValidationResult
}) {
  const { snapshot, compiledPlan, validation } = args
  const orderedNodeIds = compiledPlan.orderedNodeIds.length > 0 ? compiledPlan.orderedNodeIds : snapshot.nodes.map((node) => node.id)
  const orderMap = new Map(orderedNodeIds.map((nodeId, index) => [nodeId, index]))
  const entryPoint = snapshot.nodes.find((node) => getWorkflowNodeDefinition(node.data.binding).graph.role === "entry")?.id ?? null
  const finishPoint = snapshot.nodes.find((node) => node.id === "output")?.id ?? snapshot.nodes.find((node) => getWorkflowNodeDefinition(node.data.binding).graph.role === "terminal")?.id ?? null

  const nodes = [...snapshot.nodes]
    .sort((left, right) => (orderMap.get(left.id) ?? Number.MAX_SAFE_INTEGER) - (orderMap.get(right.id) ?? Number.MAX_SAFE_INTEGER))
    .map((node) => {
      const definition = getWorkflowNodeDefinition(node.data.binding)

      return {
        id: node.id,
        title: definition.title,
        binding: node.data.binding,
        kind: node.data.kind,
        role: definition.graph.role,
        langgraph_node_type: resolveLangGraphNodeType(node.data.binding),
        is_core: Boolean(node.data.isCore),
        position: node.position,
        config: resolveNodeConfig(snapshot, node),
        inputs: definition.graph.inputs,
        outputs: definition.graph.outputs,
      }
    })

  return {
    dialect: "augment.langgraph.compatible/v1",
    exported_at: new Date().toISOString(),
    entry_point: entryPoint,
    finish_point: finishPoint,
    state_schema: {
      input: {
        model_asset: "image | null",
        garment_asset: "image | null",
        prompt: "string",
        prompt_contexts: "string[]",
        provider_key: "string",
        model_key: "string",
        garment_type: "string",
        fit_priority: "string",
        strength: "number",
      },
      runtime: {
        active_node_ids: "string[]",
        ordered_node_ids: "string[]",
        result_image_url: "string | null",
        summary: "string | null",
      },
    },
    nodes,
    edges: snapshot.edges.map((edge) => ({ source: edge.source, target: edge.target })),
    operations: [
      ...nodes.map((node) => ({ type: "add_node", id: node.id, langgraph_node_type: node.langgraph_node_type })),
      ...snapshot.edges.map((edge) => ({ type: "add_edge", source: edge.source, target: edge.target })),
      ...(entryPoint ? [{ type: "set_entry_point", node: entryPoint as string }] : []),
      ...(finishPoint ? [{ type: "set_finish_point", node: finishPoint as string }] : []),
    ],
    validation: {
      is_valid: validation.isValid,
      issues: validation.issues,
    },
    execution_plan: compiledPlan,
    snapshot,
  }
}