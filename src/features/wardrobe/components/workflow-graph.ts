import type { Connection, Edge } from "@xyflow/react"

import { getWorkflowNodeDefinition } from "./workflow-node-registry"
import type { WorkflowGraphValidationIssue, WorkflowGraphValidationResult, WorkflowInputPortDefinition, WorkflowNode, WorkflowOutputPortDefinition, WorkflowValueType } from "./workflow-types"

type WorkflowConnectionLike = Pick<Connection, "source" | "target">

function hasNodeId(value: string | null | undefined): value is string {
  return Boolean(value?.trim())
}

function createConnectionKey(source: string, target: string) {
  return `${source}::${target}`
}

function areValueTypesCompatible(outputs: WorkflowValueType[], inputs: WorkflowValueType[]) {
  return outputs.includes("any") || inputs.includes("any") || outputs.some((type) => inputs.includes(type))
}

function hasCompatiblePort(outputs: WorkflowOutputPortDefinition[], inputs: WorkflowInputPortDefinition[]) {
  return outputs.some((output) => inputs.some((input) => areValueTypesCompatible(output.produces, input.accepts)))
}

function createIssue(issue: Omit<WorkflowGraphValidationIssue, "id">): WorkflowGraphValidationIssue {
  return {
    id: `${issue.code}:${issue.edgeId ?? issue.nodeId ?? issue.message}`,
    ...issue,
  }
}

export function getWorkflowConnectionIssue(connection: WorkflowConnectionLike, nodes: WorkflowNode[], edges: Edge[], options?: { ignoreEdgeId?: string }) {
  if (!hasNodeId(connection.source) || !hasNodeId(connection.target)) {
    return createIssue({ code: "invalid-connection", severity: "error", message: "连线缺少有效的起点或终点。" })
  }

  if (connection.source === connection.target) {
    return createIssue({ code: "invalid-connection", severity: "error", message: "节点不能连接到自己。", nodeId: connection.source })
  }

  const sourceNode = nodes.find((node) => node.id === connection.source)
  const targetNode = nodes.find((node) => node.id === connection.target)

  if (!sourceNode || !targetNode) {
    return createIssue({ code: "invalid-connection", severity: "error", message: "连线关联的节点不存在。" })
  }

  const sourceDefinition = getWorkflowNodeDefinition(sourceNode.data.binding)
  const targetDefinition = getWorkflowNodeDefinition(targetNode.data.binding)

  if (targetDefinition.graph.role === "entry") {
    return createIssue({ code: "invalid-connection", severity: "error", message: `「${targetNode.data.title}」是入口节点，不能接收入线。`, nodeId: targetNode.id })
  }

  if (sourceDefinition.graph.role === "terminal") {
    return createIssue({ code: "invalid-connection", severity: "error", message: `「${sourceNode.data.title}」是输出节点，不能继续向下游连线。`, nodeId: sourceNode.id })
  }

  if (!hasCompatiblePort(sourceDefinition.graph.outputs, targetDefinition.graph.inputs)) {
    return createIssue({
      code: "invalid-connection",
      severity: "error",
      message: `「${sourceNode.data.title}」的输出与「${targetNode.data.title}」的输入类型不兼容。`,
      edgeId: options?.ignoreEdgeId,
      nodeId: targetNode.id,
    })
  }

  const duplicate = edges.some(
    (edge) => edge.id !== options?.ignoreEdgeId && createConnectionKey(edge.source, edge.target) === createConnectionKey(connection.source, connection.target),
  )

  if (duplicate) {
    return createIssue({
      code: "duplicate-edge",
      severity: "error",
      message: `「${sourceNode.data.title}」和「${targetNode.data.title}」之间已经存在相同连线。`,
      nodeId: targetNode.id,
    })
  }

  return null
}

function getCompatibleIncomingCount(port: WorkflowInputPortDefinition, incomingEdges: Edge[], nodesById: Map<string, WorkflowNode>) {
  return incomingEdges.filter((edge) => {
    const sourceNode = nodesById.get(edge.source)
    if (!sourceNode) {
      return false
    }

    const sourceDefinition = getWorkflowNodeDefinition(sourceNode.data.binding)
    return sourceDefinition.graph.outputs.some((output) => areValueTypesCompatible(output.produces, port.accepts))
  }).length
}

function detectCycleIssues(nodes: WorkflowNode[], edges: Edge[]) {
  const adjacency = new Map<string, string[]>()
  nodes.forEach((node) => adjacency.set(node.id, []))
  edges.forEach((edge) => {
    if (adjacency.has(edge.source) && adjacency.has(edge.target)) {
      adjacency.get(edge.source)?.push(edge.target)
    }
  })

  const issues: WorkflowGraphValidationIssue[] = []
  const reported = new Set<string>()
  const visited = new Set<string>()
  const visiting = new Set<string>()

  const walk = (nodeId: string, trail: string[]) => {
    if (visiting.has(nodeId)) {
      const startIndex = trail.indexOf(nodeId)
      const cycleTrail = [...trail.slice(startIndex), nodeId]
      const cycleKey = cycleTrail.join("->")
      if (!reported.has(cycleKey)) {
        reported.add(cycleKey)
        const labels = cycleTrail.map((id) => nodes.find((node) => node.id === id)?.data.title ?? id)
        issues.push(createIssue({ code: "cycle", severity: "error", message: `检测到循环依赖：${labels.join(" → ")}`, nodeId }))
      }
      return
    }

    if (visited.has(nodeId)) {
      return
    }

    visiting.add(nodeId)
    adjacency.get(nodeId)?.forEach((nextId) => walk(nextId, [...trail, nodeId]))
    visiting.delete(nodeId)
    visited.add(nodeId)
  }

  nodes.forEach((node) => walk(node.id, []))
  return issues
}

export function validateWorkflowGraph(nodes: WorkflowNode[], edges: Edge[]): WorkflowGraphValidationResult {
  const issues: WorkflowGraphValidationIssue[] = []
  const nodesById = new Map(nodes.map((node) => [node.id, node]))
  const incoming = new Map<string, Edge[]>()
  const outgoing = new Map<string, Edge[]>()

  nodes.forEach((node) => {
    incoming.set(node.id, [])
    outgoing.set(node.id, [])
  })

  edges.forEach((edge) => {
    incoming.get(edge.target)?.push(edge)
    outgoing.get(edge.source)?.push(edge)

    const issue = getWorkflowConnectionIssue({ source: edge.source, target: edge.target }, nodes, edges, { ignoreEdgeId: edge.id })
    if (issue) {
      issues.push({ ...issue, edgeId: edge.id })
    }
  })

  issues.push(...detectCycleIssues(nodes, edges))

  const entryNodeIds = nodes
    .filter((node) => getWorkflowNodeDefinition(node.data.binding).graph.role === "entry")
    .map((node) => node.id)

  const reachable = new Set<string>()
  const queue = [...entryNodeIds]
  while (queue.length > 0) {
    const nodeId = queue.shift()
    if (!nodeId || reachable.has(nodeId)) {
      continue
    }

    reachable.add(nodeId)
    outgoing.get(nodeId)?.forEach((edge) => {
      if (!reachable.has(edge.target)) {
        queue.push(edge.target)
      }
    })
  }

  nodes.forEach((node) => {
    const definition = getWorkflowNodeDefinition(node.data.binding)
    const nodeIncoming = incoming.get(node.id) ?? []
    const nodeOutgoing = outgoing.get(node.id) ?? []

    definition.graph.inputs.forEach((port) => {
      const minimum = port.minConnections ?? (port.required ? 1 : 0)
      if (minimum <= 0) {
        return
      }

      const compatibleIncoming = getCompatibleIncomingCount(port, nodeIncoming, nodesById)
      if (compatibleIncoming < minimum) {
        issues.push(
          createIssue({
            code: "missing-required-input",
            severity: node.data.isCore ? "error" : "warning",
            message: `「${node.data.title}」缺少输入「${port.label}」，当前需要 ${minimum} 条兼容连线。`,
            nodeId: node.id,
          }),
        )
      }
    })

    if (definition.graph.role !== "entry" && nodeIncoming.length === 0) {
      issues.push(
        createIssue({
          code: "disconnected-node",
          severity: node.data.isCore ? "error" : "warning",
          message: `「${node.data.title}」没有上游连接。`,
          nodeId: node.id,
        }),
      )
    }

    if (definition.graph.role === "processing" && nodeOutgoing.length === 0) {
      issues.push(
        createIssue({
          code: "dangling-node",
          severity: node.data.isCore ? "error" : "warning",
          message: `「${node.data.title}」没有下游连接。`,
          nodeId: node.id,
        }),
      )
    }

    if (node.id === "output" && !reachable.has(node.id)) {
      issues.push(
        createIssue({
          code: "unreachable-output",
          severity: "error",
          message: "最终输出节点当前无法从流程入口到达。",
          nodeId: node.id,
        }),
      )
    }
  })

  const uniqueIssues = Array.from(new Map(issues.map((issue) => [issue.id, issue])).values())
  const blockingIssues = uniqueIssues.filter((issue) => issue.severity === "error")
  const warnings = uniqueIssues.filter((issue) => issue.severity === "warning")

  return {
    issues: uniqueIssues,
    blockingIssues,
    warnings,
    isValid: blockingIssues.length === 0,
  }
}