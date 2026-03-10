import type { Edge } from "@xyflow/react"

import type { SelectedImageAsset } from "@/features/virtual-try-on/types"

import { createBaseNodes, getWorkflowNodeDefinition, resolveWorkflowNodeTitle } from "./workflow-node-registry"
import type {
	WorkflowAssetSnapshot,
	WorkflowEdgeSnapshot,
	WorkflowNode,
	WorkflowNodeConfig,
	WorkflowNodeConfigSnapshot,
	WorkflowSnapshot,
} from "./workflow-types"

function serializeAsset(asset: SelectedImageAsset | null | undefined): WorkflowAssetSnapshot | null {
	if (!asset) {
		return null
	}

	const fileUrl = asset.uploadedFileUrl ?? (asset.previewUrl.startsWith("blob:") ? "" : asset.previewUrl)
	if (!fileUrl) {
		return null
	}

	return {
		name: asset.name,
		fileUrl,
		sourceFileName: asset.sourceFileName,
		uploadedFileName: asset.uploadedFileName ?? asset.name,
		uploadedFileUrl: asset.uploadedFileUrl ?? fileUrl,
	}
}

function restoreAsset(asset: WorkflowAssetSnapshot | null | undefined, resolveFileUrl: (fileUrl: string) => string): SelectedImageAsset | null {
	if (!asset?.fileUrl) {
		return null
	}

	return {
		name: asset.name || asset.uploadedFileName || "已上传图片",
		previewUrl: resolveFileUrl(asset.fileUrl),
		sourceFileName: asset.sourceFileName,
		uploadedFileName: asset.uploadedFileName ?? asset.name,
		uploadedFileUrl: asset.uploadedFileUrl ?? asset.fileUrl,
	}
}

function serializeNodeConfig(config: WorkflowNodeConfig | undefined): WorkflowNodeConfigSnapshot | undefined {
	if (!config) {
		return undefined
	}

	return {
		...config,
		asset: serializeAsset(config.asset),
	}
}

function restoreNodeConfig(config: WorkflowNodeConfigSnapshot | undefined, resolveFileUrl: (fileUrl: string) => string): WorkflowNodeConfig | undefined {
	if (!config) {
		return undefined
	}

	return {
		...config,
		asset: restoreAsset(config.asset, resolveFileUrl),
	}
}

export function serializeWorkflowSnapshot(args: {
	formState: WorkflowSnapshot["formState"]
	modelAsset: SelectedImageAsset | null
	garmentAsset: SelectedImageAsset | null
	nodes: WorkflowNode[]
	edges: Edge[]
	selectedNodeId?: string | null
	customNodeCounter: number
	customEdgeCounter: number
}): WorkflowSnapshot {
	return {
		version: 1,
		formState: args.formState,
		modelAsset: serializeAsset(args.modelAsset),
		garmentAsset: serializeAsset(args.garmentAsset),
		nodes: args.nodes.map((node) => ({
			id: node.id,
			type: "step",
			position: node.position,
			data: {
				binding: node.data.binding,
				kind: node.data.kind,
				isCore: node.data.isCore,
				config: serializeNodeConfig(node.data.config),
			},
		})),
		edges: args.edges.map((edge) => ({
			id: edge.id,
			source: edge.source,
			target: edge.target,
			sourceHandle: edge.sourceHandle,
			targetHandle: edge.targetHandle,
		} satisfies WorkflowEdgeSnapshot)),
		selectedNodeId: args.selectedNodeId ?? undefined,
		customNodeCounter: args.customNodeCounter,
		customEdgeCounter: args.customEdgeCounter,
	}
}

export function parseWorkflowSnapshot(snapshotJson: string | null | undefined): WorkflowSnapshot | null {
	if (!snapshotJson?.trim()) {
		return null
	}

	try {
		const parsed = JSON.parse(snapshotJson) as WorkflowSnapshot
		if (!parsed || typeof parsed !== "object" || !Array.isArray(parsed.nodes) || !Array.isArray(parsed.edges)) {
			return null
		}
		return parsed
	} catch {
		return null
	}
}

export function restorePrimaryAsset(snapshotAsset: WorkflowAssetSnapshot | null | undefined, resolveFileUrl: (fileUrl: string) => string) {
	return restoreAsset(snapshotAsset, resolveFileUrl)
}

export function restoreWorkflowNodes(snapshot: WorkflowSnapshot, resolveFileUrl: (fileUrl: string) => string): WorkflowNode[] {
	const baseNodes = createBaseNodes()
	const baseNodeMap = new Map(baseNodes.map((node) => [node.id, node]))
	const restored: WorkflowNode[] = snapshot.nodes.map((snap) => {
		const definition = getWorkflowNodeDefinition(snap.data.binding)
		const baseNode = baseNodeMap.get(snap.id)
		const config = restoreNodeConfig(snap.data.config, resolveFileUrl)

		return {
			id: snap.id,
			type: "step",
			deletable: baseNode?.deletable ?? false,
			position: snap.position ?? baseNode?.position ?? { x: 0, y: 0 },
			data: {
				kind: definition.kind,
				binding: snap.data.binding,
				title: resolveWorkflowNodeTitle(snap.data.binding, config),
				summary: definition.description,
				hint: definition.hint,
				status: "idle",
				description: definition.description,
				isCore: definition.isCore,
				config,
			},
		} satisfies WorkflowNode
	})

	for (const baseNode of baseNodes) {
		if (!restored.some((node) => node.id === baseNode.id)) {
			restored.push({
				...baseNode,
				deletable: baseNode.deletable ?? false,
			})
		}
	}

	return restored
}

export function restoreWorkflowEdges(snapshot: WorkflowSnapshot): Edge[] {
	return snapshot.edges.map((edge) => ({
		id: edge.id,
		source: edge.source,
		target: edge.target,
		sourceHandle: edge.sourceHandle ?? null,
		targetHandle: edge.targetHandle ?? null,
	}))
}

function extractMaxNumericSuffix(values: string[], prefix: string) {
	let maxValue = 0
	for (const value of values) {
		if (!value.startsWith(prefix)) {
			continue
		}

		const matched = value.match(/([0-9]+)$/)
		if (!matched) {
			continue
		}

		const numberPart = Number.parseInt(matched[1], 10)
		if (Number.isFinite(numberPart)) {
			maxValue = Math.max(maxValue, numberPart)
		}
	}
	return maxValue
}

export function deriveCustomNodeCounter(snapshot: WorkflowSnapshot) {
	const derived = extractMaxNumericSuffix(snapshot.nodes.map((node) => node.id), "custom-")
	return Math.max(snapshot.customNodeCounter || 1, derived + 1)
}

export function deriveCustomEdgeCounter(snapshot: WorkflowSnapshot) {
	const derived = extractMaxNumericSuffix(snapshot.edges.map((edge) => edge.id), "edge-custom-")
	return Math.max(snapshot.customEdgeCounter || 1, derived + 1)
}