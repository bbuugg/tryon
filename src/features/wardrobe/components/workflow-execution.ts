import type { Edge } from "@xyflow/react"

import type { TryOnFormState } from "@/features/virtual-try-on/types"

import { getWorkflowNodeDefinition } from "./workflow-node-registry"
import type { WorkflowExecutionCompileResult, WorkflowExecutionIssue, WorkflowExecutionPlan, WorkflowNode, WorkflowValueType } from "./workflow-types"

function trimText(value: string | undefined) {
  return value?.trim() ?? ""
}

function uniqueStrings(values: string[]) {
  return Array.from(new Set(values))
}

function createExecutionIssue(message: string, nodeId?: string): WorkflowExecutionIssue {
  return { message, nodeId }
}

function areValueTypesCompatible(outputs: WorkflowValueType[], inputs: WorkflowValueType[]) {
  return outputs.includes("any") || inputs.includes("any") || outputs.some((type) => inputs.includes(type))
}

function collectReachable(startNodeIds: string[], adjacency: Map<string, string[]>) {
  const reachable = new Set<string>()
  const queue = [...startNodeIds]

  while (queue.length > 0) {
    const currentNodeId = queue.shift()
    if (!currentNodeId || reachable.has(currentNodeId)) {
      continue
    }

    reachable.add(currentNodeId)
    adjacency.get(currentNodeId)?.forEach((nextNodeId) => {
      if (!reachable.has(nextNodeId)) {
        queue.push(nextNodeId)
      }
    })
  }

  return reachable
}

function getCompatibleSourceNodeIds(targetNodeId: string, acceptedTypes: WorkflowValueType[], incoming: Map<string, Edge[]>, nodesById: Map<string, WorkflowNode>) {
  const nodeIncoming = incoming.get(targetNodeId) ?? []

  return uniqueStrings(
    nodeIncoming
      .filter((edge) => {
        const sourceNode = nodesById.get(edge.source)
        if (!sourceNode) {
          return false
        }

        const sourceDefinition = getWorkflowNodeDefinition(sourceNode.data.binding)
        return sourceDefinition.graph.outputs.some((output) => areValueTypesCompatible(output.produces, acceptedTypes))
      })
      .map((edge) => edge.source),
  )
}

function topologicallySort(nodeIds: string[], edges: Edge[]) {
  const scopedNodeIds = new Set(nodeIds)
  const indegree = new Map(nodeIds.map((nodeId) => [nodeId, 0]))
  const adjacency = new Map(nodeIds.map((nodeId) => [nodeId, [] as string[]]))

  edges.forEach((edge) => {
    if (!scopedNodeIds.has(edge.source) || !scopedNodeIds.has(edge.target)) {
      return
    }

    adjacency.get(edge.source)?.push(edge.target)
    indegree.set(edge.target, (indegree.get(edge.target) ?? 0) + 1)
  })

  const queue = nodeIds.filter((nodeId) => (indegree.get(nodeId) ?? 0) === 0)
  const orderedNodeIds: string[] = []

  while (queue.length > 0) {
    const nodeId = queue.shift()
    if (!nodeId) {
      continue
    }

    orderedNodeIds.push(nodeId)
    adjacency.get(nodeId)?.forEach((nextNodeId) => {
      const nextIndegree = (indegree.get(nextNodeId) ?? 0) - 1
      indegree.set(nextNodeId, nextIndegree)
      if (nextIndegree === 0) {
        queue.push(nextNodeId)
      }
    })
  }

  return orderedNodeIds
}

export function compileWorkflowExecutionPlan(nodes: WorkflowNode[], edges: Edge[], formState: TryOnFormState): WorkflowExecutionCompileResult {
  const nodesById = new Map(nodes.map((node) => [node.id, node]))
  const incoming = new Map<string, Edge[]>()
  const outgoingAdjacency = new Map<string, string[]>()
  const incomingAdjacency = new Map<string, string[]>()

  nodes.forEach((node) => {
    incoming.set(node.id, [])
    outgoingAdjacency.set(node.id, [])
    incomingAdjacency.set(node.id, [])
  })

  edges.forEach((edge) => {
    if (!nodesById.has(edge.source) || !nodesById.has(edge.target)) {
      return
    }

    incoming.get(edge.target)?.push(edge)
    outgoingAdjacency.get(edge.source)?.push(edge.target)
    incomingAdjacency.get(edge.target)?.push(edge.source)
  })

  const entryNodeIds = nodes
    .filter((node) => getWorkflowNodeDefinition(node.data.binding).graph.role === "entry")
    .map((node) => node.id)

  const reachableFromEntry = collectReachable(entryNodeIds, outgoingAdjacency)
  const reachesOutput = nodesById.has("output") ? collectReachable(["output"], incomingAdjacency) : new Set<string>()
  const activePathNodeIds = nodes.filter((node) => reachableFromEntry.has(node.id) && reachesOutput.has(node.id)).map((node) => node.id)

  const issues: WorkflowExecutionIssue[] = []

  if (!reachableFromEntry.has("prompt") || !reachesOutput.has("prompt")) {
    issues.push(createExecutionIssue("当前执行路径缺少可达的提示词节点，请确保「文本参数」已接入某个模型节点，并继续连到最终输出。", "prompt"))
  }

  if (!reachableFromEntry.has("output")) {
    issues.push(createExecutionIssue("当前执行路径无法到达最终输出节点，请先把核心链路接回「最终输出」。", "output"))
  }

  if (!reachableFromEntry.has("model-asset")) {
    issues.push(createExecutionIssue("当前执行流程未纳入模特图节点，请确保「上传模特图」仍与流程入口连通。", "model-asset"))
  }

  if (!reachableFromEntry.has("garment-asset")) {
    issues.push(createExecutionIssue("当前执行流程未纳入服饰图节点，请确保「上传服饰图」仍与流程入口连通。", "garment-asset"))
  }

  const modelConfigSourceIds = getCompatibleSourceNodeIds("output", ["render-request"], incoming, nodesById)
    .filter((nodeId) => activePathNodeIds.includes(nodeId))
    .filter((nodeId) => {
      const binding = nodesById.get(nodeId)?.data.binding
      return binding === "engine" || binding === "custom-model-call"
    })

  if (modelConfigSourceIds.length === 0) {
    issues.push(createExecutionIssue("最终输出节点缺少当前执行模型来源，请将「模型调用」或「扩展模型节点」接入最终输出。", "output"))
  }
  if (modelConfigSourceIds.length > 1) {
    issues.push(createExecutionIssue("最终输出节点存在多个模型执行来源。A 阶段暂只支持单一模型来源执行。", "output"))
  }

  const promptContextNodeIds = getCompatibleSourceNodeIds("prompt", ["text"], incoming, nodesById).filter((nodeId) => activePathNodeIds.includes(nodeId))
  const promptSegments = [
    trimText(formState.prompt),
    ...promptContextNodeIds.map((nodeId) => trimText(nodesById.get(nodeId)?.data.config?.textValue)),
  ].filter(Boolean)
  const prompt = promptSegments.join("\n\n")

  if (!prompt) {
    issues.push(createExecutionIssue("当前执行路径上的提示词内容为空，请填写核心提示词或接入扩展文本节点。", "prompt"))
  }

  const modelConfigNodeId = modelConfigSourceIds[0] ?? null
  const modelConfigNode = modelConfigNodeId ? nodesById.get(modelConfigNodeId) : null
  let providerKey = ""
  let modelKey = ""

  if (modelConfigNode?.data.binding === "engine") {
    providerKey = trimText(formState.providerKey)
    modelKey = trimText(formState.modelKey)

    const engineImageSources = getCompatibleSourceNodeIds("engine", ["image"], incoming, nodesById)
    if (!engineImageSources.includes("model-asset") || !engineImageSources.includes("garment-asset")) {
      issues.push(createExecutionIssue("当前执行使用核心模型节点时，仍需将模特图和服饰图都接入「模型调用」节点。", "engine"))
    }

    const enginePromptSources = getCompatibleSourceNodeIds("engine", ["text"], incoming, nodesById)
    if (!enginePromptSources.includes("prompt")) {
      issues.push(createExecutionIssue("当前执行使用核心模型节点时，需要将「文本参数」节点接入「模型调用」节点。", "engine"))
    }
  } else if (modelConfigNode?.data.binding === "custom-model-call") {
    providerKey = trimText(modelConfigNode.data.config?.providerKey)
    modelKey = trimText(modelConfigNode.data.config?.modelKey)

    const customModelImageSources = getCompatibleSourceNodeIds(modelConfigNode.id, ["image"], incoming, nodesById)
    if (!customModelImageSources.includes("model-asset") || !customModelImageSources.includes("garment-asset")) {
      issues.push(createExecutionIssue("当前执行使用扩展模型节点时，仍需将模特图和服饰图都接入该模型节点。", modelConfigNode.id))
    }

    const customModelPromptSources = getCompatibleSourceNodeIds(modelConfigNode.id, ["text"], incoming, nodesById)
    if (!customModelPromptSources.includes("prompt")) {
      issues.push(createExecutionIssue("当前执行使用扩展模型节点时，需要将「文本参数」节点接入该模型节点。", modelConfigNode.id))
    }
  } else if (modelConfigNodeId) {
    issues.push(createExecutionIssue("当前模型来源节点类型暂不支持执行，请改用核心模型节点或扩展模型节点。", modelConfigNodeId))
  }

  if (modelConfigNodeId && (!providerKey || !modelKey)) {
    issues.push(createExecutionIssue("当前执行模型来源尚未配置完整的服务商和模型。", modelConfigNodeId))
  }

  const activeNodeIds = uniqueStrings(
    [...activePathNodeIds, ...(reachableFromEntry.has("model-asset") ? ["model-asset"] : []), ...(reachableFromEntry.has("garment-asset") ? ["garment-asset"] : [])].filter(
      (nodeId) => nodesById.has(nodeId),
    ),
  )
  const orderedNodeIds = topologicallySort(activeNodeIds, edges)

  if (orderedNodeIds.length !== activeNodeIds.length) {
    issues.push(createExecutionIssue("当前执行图无法稳定编译拓扑顺序，请先检查是否仍存在循环或异常连线。"))
  }

  const plan: WorkflowExecutionPlan = {
    activeNodeIds,
    orderedNodeIds,
    promptNodeId: "prompt",
    outputNodeId: "output",
    modelConfigNodeId,
    promptContextNodeIds,
    issues,
    coreInputs:
      issues.length === 0 && modelConfigNodeId
        ? {
            providerKey,
            modelKey,
            prompt,
            promptSegments,
            promptContextNodeIds,
            garmentType: formState.garmentType,
            fitPriority: formState.fitPriority,
            strength: formState.strength,
            modelAssetNodeId: "model-asset",
            garmentAssetNodeId: "garment-asset",
            modelConfigNodeId,
          }
        : null,
  }

  if (issues.length === 0) {
    return {
      ok: true,
      plan,
    }
  }

  return {
    ok: false,
    plan,
    issues,
    primaryIssue: issues[0],
  }
}