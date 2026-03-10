import type { FitPriority, GarmentType, TryOnProviderOption } from "@/features/virtual-try-on/types"

import type { WorkflowTaskDetail } from "../components/workflow-types"

const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL as string | undefined)?.replace(/\/$/, "") ?? ""

type ApiEnvelope<T> = {
	code?: number
	message?: string
	data?: T
}

type UploadFileResponse = {
	assetType: string
	fileName: string
	fileUrl: string
}

type ProviderOptionsResponse = {
	list: TryOnProviderOption[]
}

type SaveWorkflowDefinitionPayload = {
	workflowNo?: string
	name: string
	description?: string
	category?: string
	workflowSnapshotJson: string
	compiledPlanJson: string
}

type SaveWorkflowDefinitionResponse = {
	workflowNo: string
}

type CreateWorkflowRunPayload = {
	workflowNo: string
	prompt: string
	providerKey: string
	modelKey: string
	garmentType: GarmentType
	fitPriority: FitPriority
	strength: number
	modelImageName: string
	modelImageUrl: string
	garmentImageName: string
	garmentImageUrl: string
	workflowSnapshotJson: string
	compiledPlanJson: string
}

type CreateWorkflowRunResponse = {
	workflowNo: string
	taskNo: string
	status: string
	tryOnTaskNo: string
}

type CreateWorkflowTaskPayload = {
	prompt: string
	providerKey: string
	modelKey: string
	garmentType: GarmentType
	fitPriority: FitPriority
	strength: number
	modelImageName: string
	modelImageUrl: string
	garmentImageName: string
	garmentImageUrl: string
	workflowSnapshotJson: string
	compiledPlanJson: string
}

type CreateWorkflowTaskResponse = {
	taskNo: string
	status: string
	tryOnTaskNo: string
}

function buildUrl(path: string) {
	return path.startsWith("http") ? path : `${API_BASE_URL}${path}`
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
	const response = await fetch(buildUrl(path), {
		credentials: "include",
		...init,
	})
	const json = (await response.json()) as ApiEnvelope<T> | T

	if (!response.ok) {
		const message = typeof json === "object" && json && "message" in json ? json.message : "请求失败"
		throw new Error(message || `请求失败(${response.status})`)
	}

	if (typeof json === "object" && json && "code" in json) {
		if ((json.code ?? 0) !== 0) {
			throw new Error(json.message || "请求失败")
		}
		return (json.data ?? {}) as T
	}

	return json as T
}

export async function uploadWorkflowFile(file: File, assetType: "model" | "garment" | "input") {
	const formData = new FormData()
	formData.append("assetType", assetType)
	formData.append("file", file)

	return request<UploadFileResponse>("/api/workflow/file/upload", {
		method: "POST",
		body: formData,
	})
}

export async function getWorkflowProviderOptions() {
	return request<ProviderOptionsResponse>("/api/workflow/provider/options")
}

export async function saveWorkflowDefinition(payload: SaveWorkflowDefinitionPayload) {
	return request<SaveWorkflowDefinitionResponse>("/api/workflow/definition/save", {
		method: "POST",
		headers: {
			"Content-Type": "application/json",
		},
		body: JSON.stringify(payload),
	})
}

export async function createWorkflowRun(payload: CreateWorkflowRunPayload) {
	return request<CreateWorkflowRunResponse>("/api/workflow/run/create", {
		method: "POST",
		headers: {
			"Content-Type": "application/json",
		},
		body: JSON.stringify(payload),
	})
}

export async function getWorkflowRunDetail(taskNo: string) {
	return request<WorkflowTaskDetail>(`/api/workflow/run/detail?taskNo=${encodeURIComponent(taskNo)}`)
	}

export async function getWorkflowPublicRunDetail(taskNo: string) {
	return request<WorkflowTaskDetail>(`/api/workflow/run/public/detail?taskNo=${encodeURIComponent(taskNo)}`)
}

export async function createWorkflowTask(payload: CreateWorkflowTaskPayload) {
	return request<CreateWorkflowTaskResponse>("/api/workflow/task/create", {
		method: "POST",
		headers: {
			"Content-Type": "application/json",
		},
		body: JSON.stringify(payload),
	})
}

export async function getWorkflowTaskDetail(taskNo: string) {
	return request<WorkflowTaskDetail>(`/api/workflow/task/detail?taskNo=${encodeURIComponent(taskNo)}`)
}

export async function getWorkflowPublicTaskDetail(taskNo: string) {
	return request<WorkflowTaskDetail>(`/api/workflow/task/public/detail?taskNo=${encodeURIComponent(taskNo)}`)
}

export function resolveWorkflowFileUrl(fileUrl: string) {
	return buildUrl(fileUrl)
}