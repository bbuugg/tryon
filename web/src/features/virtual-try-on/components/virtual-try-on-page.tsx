import {LoaderCircle, Trash2} from "lucide-react"
import {useEffect, useRef, useState} from "react"
import {useNavigate, useParams} from "react-router"
import {toast} from "sonner"

import {ThreePanelWorkspace} from "@/app/layout/three-panel-workspace"
import {Button} from "@/components/ui/button"
import {Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle} from "@/components/ui/dialog"
import {Spinner} from "@/components/ui/spinner"
import {useSessionStore} from "@/features/auth/store/session-store"

import type {UserImage} from "../api/image"

import {
    createTryOnTask,
    deleteTryOnTask,
    getTryOnProviderOptions,
    getTryOnPublicTaskDetail,
    getTryOnTaskDetail,
    getTryOnTaskList,
    resolveTryOnFileUrl,
    updateTryOnTaskPublic,
    uploadTryOnFile,
} from "../api/try-on"
import {tryOnPresets, presetModelOptions} from "../data/mock"
import type {
    PreviewState,
    ProviderCatalogState,
    SelectedImageAsset,
    TryOnFormState,
    TryOnPreset,
    TryOnPresetModel,
    TryOnProviderOption,
    TryOnTaskDetail,
    TryOnTaskListItem,
} from "../types"
import {ImageGalleryDialog} from "./ImageGalleryDialog"
import {HistoryPanel, PreviewPanel} from "./preview-panel"
import {TryOnForm} from "./try-on-form"

const defaultPreset = tryOnPresets[0]
const loginRequiredMessage = "请先登录后再上传素材并生成试衣效果。"
const taskCostPoints = 100
const defaultHistoryPageSize = 5
const genericTryOnFailureMessage = "试衣生成失败，请稍后重试。"
const genericHistoryDetailFailureMessage = "读取历史任务详情失败，请稍后重试。"
const genericTaskDetailFailureMessage = "获取任务详情失败，请稍后重试。"
const genericTaskCreateFailureMessage = "创建试衣任务失败，请稍后重试。"
const genericTaskSyncRetryMessage = "任务状态同步中，正在自动重试。"
const disabledAccountMessage = "当前账号已被禁用，如有需要请联系管理员。"
const initialPreviewState: PreviewState = {
    status: "idle",
    summary: "上传素材后即可开始试衣。创建任务后会进入队列等待处理。",
    lastGeneratedAt: null,
}

function shouldPollTaskStatus(status: TryOnTaskDetail["status"]) {
    return status === "pending" || status === "processing"
}

const initialFormState: TryOnFormState = {
    prompt: defaultPreset.prompt,
    providerKey: "",
    modelKey: "",
    garmentType: defaultPreset.garmentType,
    fitPriority: defaultPreset.fitPriority,
    strength: defaultPreset.strength,
}

function revokeAssetPreview(asset: SelectedImageAsset | null) {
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
        return {...formState, providerKey: "", modelKey: ""}
    }
    const provider =
        providerOptions.find((item) => item.providerKey === formState.providerKey) ?? providerOptions[0]
    const model =
        provider!.models.find((item) => item.modelKey === formState.modelKey) ?? provider!.models[0]

    return {
        ...formState,
        providerKey: provider!.providerKey,
        modelKey: model?.modelKey ?? "",
    }
}

function getErrorMessage(error: unknown) {
    return error instanceof Error ? error.message.trim() : ""
}

export function VirtualTryOnPage() {
    const {taskNo: routeTaskNoParam} = useParams()
    const navigate = useNavigate()
    const {sessionUser, isLoggedIn, isDisabled, isSessionLoading, refreshSession} = useSessionStore()
    const routeTaskNo = routeTaskNoParam?.trim() ?? ""
    const [formState, setFormState] = useState(initialFormState)
    const [catalogState, setCatalogState] = useState<ProviderCatalogState>({status: "loading"})
    const [modelAsset, setModelAsset] = useState<SelectedImageAsset | null>(null)
    const [garmentAsset, setGarmentAsset] = useState<SelectedImageAsset | null>(null)
    const [preview, setPreview] = useState<PreviewState>(initialPreviewState)
    const [history, setHistory] = useState<TryOnTaskListItem[]>([])
    const [historyPagination, setHistoryPagination] = useState({
        page: 1,
        pageSize: defaultHistoryPageSize,
        total: 0,
    })
    const [isHistoryLoading, setIsHistoryLoading] = useState(false)
    const [pendingDeleteTask, setPendingDeleteTask] = useState<TryOnTaskListItem | null>(null)
    const [isDeletingTask, setIsDeletingTask] = useState(false)
    const [gallerySlot, setGallerySlot] = useState<"model" | "garment" | null>(null)
    const pollTimerRef = useRef<number | null>(null)
    const historyRequestRef = useRef(0)
    const routeTaskLoadKeyRef = useRef<string | null>(null)

    const providerOptions = catalogState.status === "ready" ? catalogState.providers : []
    const currentProvider =
        providerOptions.find((item) => item.providerKey === formState.providerKey) ?? providerOptions[0]
    const currentModelOptions = currentProvider?.models ?? []
    const currentPoints = sessionUser?.points ?? 0
    const insufficientPointsMessage = `积分不足（当前 ${currentPoints}，需要 ${taskCostPoints}）`

    const getPublicFailureMessage = (rawMessage: string | null | undefined, fallback: string) => {
        const message = rawMessage?.trim() ?? ""

        return message || fallback
    }

    const resetPreviewState = () => {
        setPreview(initialPreviewState)
    }

    const applyTaskDetailToForm = (detail: TryOnTaskDetail) => {
        setFormState((current) =>
            {
                const nextState = {
                    ...current,
                    prompt: detail.prompt,
                    providerKey: detail.providerKey,
                    modelKey: detail.modelKey,
                    garmentType: detail.garmentType,
                    fitPriority: detail.fitPriority,
                    strength: detail.strength,
                }

                return providerOptions.length > 0
                    ? normalizeFormSelection(nextState, providerOptions)
                    : nextState
            },
        )

        setModelAsset((previous) => {
            revokeAssetPreview(previous)
            return createHistoryAsset(detail.modelImageName, detail.modelImageUrl)
        })

        setGarmentAsset((previous) => {
            revokeAssetPreview(previous)
            return createHistoryAsset(detail.garmentImageName, detail.garmentImageUrl)
        })
    }

    const resetHistory = () => {
        historyRequestRef.current += 1
        setHistory([])
        setHistoryPagination({
            page: 1,
            pageSize: defaultHistoryPageSize,
            total: 0,
        })
        setIsHistoryLoading(false)
    }

    const updateHistoryPublicState = (taskNo: string, isPublic: boolean) => {
        setHistory((current) =>
            current.map((item) => (item.taskNo === taskNo ? {...item, isPublic} : item)),
        )
    }

    async function doLoadHistory(targetPage = historyPagination.page) {
        const requestId = ++historyRequestRef.current
        const safePage = Math.max(1, targetPage)

        setIsHistoryLoading(true)

        try {
            const response = await getTryOnTaskList(safePage, historyPagination.pageSize)

            if (requestId !== historyRequestRef.current) {
                return
            }

            const totalPages = Math.max(1, Math.ceil(response.total / Math.max(response.pageSize, 1)))

            if (response.total > 0 && response.list.length === 0 && safePage > totalPages) {
                const fallbackResponse = await getTryOnTaskList(totalPages, response.pageSize)

                if (requestId !== historyRequestRef.current) {
                    return
                }

                setHistory(fallbackResponse.list)
                setHistoryPagination({
                    page: fallbackResponse.page,
                    pageSize: fallbackResponse.pageSize,
                    total: fallbackResponse.total,
                })
                return
            }

            setHistory(response.list)
            setHistoryPagination({
                page: response.page,
                pageSize: response.pageSize,
                total: response.total,
            })
	        } catch {
            if (requestId !== historyRequestRef.current) {
                return
            }

            setHistory([])
            setHistoryPagination((current) => ({
                ...current,
                page: safePage,
                total: 0,
            }))
        } finally {
            if (requestId === historyRequestRef.current) {
                setIsHistoryLoading(false)
            }
        }
    }

    async function loadHistory(targetPage = historyPagination.page) {
        if (!isLoggedIn || isDisabled) {
            resetHistory()
            return
        }

        await doLoadHistory(targetPage)
    }

    async function refreshHistory(page = historyPagination.page) {
        await loadHistory(page)
    }

    useEffect(() => {
        let cancelled = false

        void getTryOnProviderOptions()
            .then((response) => {
                if (cancelled) {
                    return
                }

                const list = response.list
                if (list.length > 0) {
                    setCatalogState({status: "ready", providers: list})
                    setFormState((current) => normalizeFormSelection(current, list))
                } else {
                    setCatalogState({status: "empty"})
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

    // 这里刻意只在登录态/禁用态/页码切换时触发历史加载，避免把不稳定函数引用纳入依赖后导致重复请求。
    /* eslint-disable react-hooks/exhaustive-deps */
    useEffect(() => {
        if (isSessionLoading) {
            return
        }

        if (!isLoggedIn || isDisabled) {
            resetHistory()
            return
        }

        void loadHistory(historyPagination.page)

        return () => {
            historyRequestRef.current += 1
        }
    }, [isDisabled, isLoggedIn, isSessionLoading])
    /* eslint-enable react-hooks/exhaustive-deps */

    // 这里通过 routeTaskLoadKeyRef 控制同一条件下只加载一次任务详情，因此有意保持依赖最小集合。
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
        void loadTaskDetailByTaskNo(routeTaskNo, genericTaskDetailFailureMessage, {showErrorToast: true})
    }, [catalogState.status, isDisabled, isLoggedIn, isSessionLoading, routeTaskNo])
    /* eslint-enable react-hooks/exhaustive-deps */

    useEffect(() => {
        return () => {
            if (pollTimerRef.current) {
                window.clearTimeout(pollTimerRef.current)
            }
        }
    }, [])

    useEffect(() => {
        const previewUrl = modelAsset?.previewUrl

        return () => {
            if (previewUrl?.startsWith("blob:")) {
                URL.revokeObjectURL(previewUrl)
            }
        }
    }, [modelAsset?.previewUrl])

    useEffect(() => {
        const previewUrl = garmentAsset?.previewUrl

        return () => {
            if (previewUrl?.startsWith("blob:")) {
                URL.revokeObjectURL(previewUrl)
            }
        }
    }, [garmentAsset?.previewUrl])

    const handleFormChange = (patch: Partial<TryOnFormState>) => {
        setFormState((current) => normalizeFormSelection({...current, ...patch}, providerOptions))
    }

    const applyPreset = (preset: TryOnPreset) => {
        setFormState((current) =>
            normalizeFormSelection(
                {
                    ...current,
                    prompt: preset.prompt,
                    garmentType: preset.garmentType,
                    fitPriority: preset.fitPriority,
                    strength: preset.strength,
                },
                providerOptions,
            ),
        )
    }

    const handleApplyPreset = (preset: TryOnPreset) => {
        applyPreset(preset)
    }

    const handleSelectPresetModel = (preset: TryOnPresetModel) => {
        setModelAsset((previous) => {
            revokeAssetPreview(previous)
            return createPresetModelAsset(preset)
        })
    }

    const handleAssetChange = (slot: "model" | "garment", file: File | null) => {
        const setAsset = slot === "model" ? setModelAsset : setGarmentAsset

        setAsset((previous) => {
            revokeAssetPreview(previous)

            return file
                ? {
                    file,
                    name: file.name,
                    previewUrl: URL.createObjectURL(file),
                }
                : null
        })
    }

	const schedulePoll = (taskNo: string) => {
        if (pollTimerRef.current) {
            window.clearTimeout(pollTimerRef.current)
        }

        pollTimerRef.current = window.setTimeout(() => {
			void pollTask(taskNo)
        }, 1500)
    }

    const handleHistoryRefresh = () => {
        if (!isLoggedIn) {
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

        void refreshHistory()
    }

    const handleHistoryPageChange = (page: number) => {
        if (page === historyPagination.page || isHistoryLoading) {
            return
        }

        if (!isLoggedIn) {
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

        void loadHistory(page)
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

    const stopPolling = () => {
        if (pollTimerRef.current) {
            window.clearTimeout(pollTimerRef.current)
            pollTimerRef.current = null
        }
    }

    const loadTaskDetailByTaskNo = async (
        taskNo: string,
        fallbackMessage: string,
        options?: {showErrorToast?: boolean},
    ) => {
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
            const publicMessage = getPublicFailureMessage(
                getErrorMessage(error),
                fallbackMessage,
            )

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

    const loadHistoryDetail = async (entry: TryOnTaskListItem) => {
        await loadTaskDetailByTaskNo(entry.taskNo, genericHistoryDetailFailureMessage)
    }

    const handleHistorySelect = (entry: TryOnTaskListItem) => {
        if (!isLoggedIn) {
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

        if (routeTaskNo === entry.taskNo) {
            void loadHistoryDetail(entry)
            return
        }

        void navigate(`/try-on/${encodeURIComponent(entry.taskNo)}`)
    }

    const handleHistoryShare = async (entry: TryOnTaskListItem) => {
        try {
            const shareUrl = new URL(`/try-on/${encodeURIComponent(entry.taskNo)}`, window.location.origin).toString()
            await navigator.clipboard.writeText(shareUrl)
            toast.success("分享链接已复制")
        } catch {
            toast.error("复制分享链接失败，请稍后重试")
        }
    }

    const handleHistoryTogglePublic = async (entry: TryOnTaskListItem, nextIsPublic: boolean) => {
        try {
            const response = await updateTryOnTaskPublic({
                taskNo: entry.taskNo,
                isPublic: nextIsPublic ? 1 : 0,
            })

            updateHistoryPublicState(entry.taskNo, response.isPublic)
            toast.success(nextIsPublic ? "已开启公开分享" : "已关闭公开分享")
        } catch (error) {
            toast.error(
                getPublicFailureMessage(
                    getErrorMessage(error),
                    nextIsPublic ? "开启公开分享失败，请稍后重试。" : "关闭公开分享失败，请稍后重试。",
                ),
            )
        }
    }

    const handleHistoryDelete = async () => {
        if (!pendingDeleteTask) {
            return
        }

        const deletingTaskNo = pendingDeleteTask.taskNo
        const isDeletingActiveTask = routeTaskNo === deletingTaskNo || preview.taskNo === deletingTaskNo
        const shouldResumePolling = isDeletingActiveTask && (preview.status === "queued" || preview.status === "generating")

        if (isDeletingActiveTask) {
            stopPolling()
        }

        setIsDeletingTask(true)

        try {
            await deleteTryOnTask(deletingTaskNo)

            if (isDeletingActiveTask) {
                routeTaskLoadKeyRef.current = null
                resetPreviewState()
                void navigate("/try-on")
            }

            setPendingDeleteTask(null)
            await refreshHistory(historyPagination.page)
            toast.success("历史记录已删除")
        } catch (error) {
            if (shouldResumePolling) {
                schedulePoll(deletingTaskNo)
            }

            toast.error(
                getPublicFailureMessage(
                    getErrorMessage(error),
                    "删除历史记录失败，请稍后重试。",
                ),
            )
        } finally {
            setIsDeletingTask(false)
        }
    }

	const pollTask = async (taskNo: string) => {
        try {
			const detail = await getTryOnTaskDetail(taskNo)
            applyTaskDetailToPreview(detail)

            if (detail.status === "succeeded" || detail.status === "failed") {
	                await Promise.all([refreshHistory(), refreshSession()])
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

            const publicMessage = getPublicFailureMessage(
                errorMessage,
                genericTaskDetailFailureMessage,
            )

            setPreview((current) => ({
                ...current,
                status: current.status === "idle" ? "queued" : current.status,
                summary: publicMessage === genericTaskDetailFailureMessage ? genericTaskSyncRetryMessage : publicMessage,
                failReason: null,
            }))
			schedulePoll(taskNo)
        }
    }

    const generateTryOn = async () => {
        if (!isLoggedIn) {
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

        if (!modelAsset || !garmentAsset || !formState.prompt.trim()) {
            return
        }

        if (pollTimerRef.current) {
            window.clearTimeout(pollTimerRef.current)
        }

        try {
	            const latestSession = await refreshSession()
	            const latestPoints = latestSession.user?.points ?? 0

	            if (!latestSession.loggedIn || !latestSession.user) {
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
	                setPreview({
	                    status: "failed",
	                    summary: `积分不足（当前 ${latestPoints}，需要 ${taskCostPoints}）`,
	                    lastGeneratedAt: null,
	                    failReason: `积分不足（当前 ${latestPoints}，需要 ${taskCostPoints}）`,
	                    resultImageUrl: null,
	                })
	                return
	            }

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

	            await Promise.all([refreshHistory(1), refreshSession()])
			void pollTask(createdTask.taskNo)
        } catch (error) {
            const errorMessage = getErrorMessage(error)

            if (errorMessage.includes("请先登录")) {
                void refreshSession()
            }

            const publicMessage = getPublicFailureMessage(
                errorMessage,
                genericTaskCreateFailureMessage,
            )

            setPreview({
                status: "failed",
                summary: publicMessage,
                lastGeneratedAt: null,
                failReason: publicMessage,
                resultImageUrl: null,
            })
        }
    }

    const handleSelectGalleryImage = (slot: "model" | "garment", image: UserImage) => {
        const asset: SelectedImageAsset = {
            name: image.title || image.fileName,
            previewUrl: image.fileUrl,
            uploadedFileName: image.fileName,
            uploadedFileUrl: image.fileUrl,
        }
        if (slot === "model") {
            revokeAssetPreview(modelAsset)
            setModelAsset(asset)
        } else {
            revokeAssetPreview(garmentAsset)
            setGarmentAsset(asset)
        }
    }

    const handleGenerate = () => {
        if (!isLoggedIn) {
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

        void generateTryOn()
    }

    const isBusy = preview.status === "uploading" || preview.status === "queued" || preview.status === "generating"
    const submitLabel =
        preview.status === "uploading"
            ? "正在上传素材..."
            : preview.status === "queued"
                ? "队列排队中..."
                : preview.status === "generating"
                    ? "正在生成中..."
                    : isDisabled
                        ? "当前账号已禁用"
                    : "生成试衣效果"
    const footerStatusMessage =
        isSessionLoading
            ? "正在同步登录态..."
            : !isLoggedIn
                ? "请先登录后上传模特图、服饰图，并生成个人试衣记录。"
                : isDisabled
                    ? disabledAccountMessage
                : currentPoints < taskCostPoints
                    ? insufficientPointsMessage
                    : preview.status === "failed"
                        ? preview.summary
                        : "先上传两张素材图，再生成首版 AI 试衣预览。"

    return (
        <>
            <ThreePanelWorkspace
                main={
                    <div className="mx-auto w-full space-y-4 xl:mx-0 xl:max-w-[560px] 2xl:max-w-[600px]">
                        <TryOnForm
                            formState={formState}
                            catalogState={catalogState}
                            providerOptions={providerOptions}
                            modelOptions={currentModelOptions}
                            modelAsset={modelAsset}
                            garmentAsset={garmentAsset}
                            isLoggedIn={isLoggedIn}
                            isDisabled={isDisabled}
                            isSessionLoading={isSessionLoading}
                            isGenerating={isBusy}
                            submitLabel={submitLabel}
                            statusMessage={footerStatusMessage}
                            onChange={handleFormChange}
                            onAssetChange={handleAssetChange}
                            onOpenGallery={(slot) => setGallerySlot(slot)}
                            onApplyPreset={handleApplyPreset}
                            onGenerate={handleGenerate}
                        />
                        <HistoryPanel
                            history={history}
                            activeTaskNo={preview.taskNo ?? null}
                            currentPage={historyPagination.page}
                            pageSize={historyPagination.pageSize}
                            total={historyPagination.total}
                            isLoading={isHistoryLoading}
                            emptyText={
                                isSessionLoading
                                    ? (
                                        <span className="inline-flex items-center gap-2">
                                            <Spinner className="size-3.5 text-muted-foreground" />
                                            <span>正在同步登录状态...</span>
                                        </span>
                                    )
                                    : isHistoryLoading
                                        ? (
                                            <span className="inline-flex items-center gap-2">
                                                <Spinner className="size-3.5 text-muted-foreground" />
                                                <span>正在加载历史记录...</span>
                                            </span>
                                        )
                                        : isDisabled
                                            ? "当前账号已被禁用，暂不可查看个人试衣记录。"
                                        : isLoggedIn
                                            ? "生成后会在这里沉淀试衣版本记录。"
                                            : "登录后可查看你的个人试衣记录。"
                            }
                            onSelect={handleHistorySelect}
                            onShare={handleHistoryShare}
                            onTogglePublic={handleHistoryTogglePublic}
                            onDelete={(entry) => setPendingDeleteTask(entry)}
                            onRefresh={handleHistoryRefresh}
                            onPageChange={handleHistoryPageChange}
                            deletingTaskNo={isDeletingTask ? pendingDeleteTask?.taskNo ?? null : null}
                        />
                    </div>
                }
                aside={<PreviewPanel preview={preview}/>}
            />

            <Dialog open={!!pendingDeleteTask} onOpenChange={(open) => (!open && !isDeletingTask ? setPendingDeleteTask(null) : undefined)}>
                <DialogContent className="max-w-md" showCloseButton={!isDeletingTask}>
                    <DialogHeader>
                        <DialogTitle>确认删除这条历史记录？</DialogTitle>
                        <DialogDescription>
                            {pendingDeleteTask ? `删除任务 ${pendingDeleteTask.taskNo} 后，它会从“最近记录”和“我的作品”中移除。如果当前正在查看该任务，还会自动退出详情页。` : "请确认是否继续。"}
                        </DialogDescription>
                    </DialogHeader>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => setPendingDeleteTask(null)} disabled={isDeletingTask}>
                            取消
                        </Button>
                        <Button type="button" variant="destructive" onClick={() => void handleHistoryDelete()} disabled={isDeletingTask}>
                            {isDeletingTask ? <LoaderCircle className="size-4 animate-spin" /> : <Trash2 className="size-4" />}
                            确认删除
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
            <ImageGalleryDialog
                open={gallerySlot !== null}
                imageType={gallerySlot === "model" ? "model" : "garment"}
                onClose={() => setGallerySlot(null)}
                onSelect={(image) => {
                    if (gallerySlot) handleSelectGalleryImage(gallerySlot, image)
                    setGallerySlot(null)
                }}
                presetOptions={gallerySlot === "model" ? presetModelOptions : []}
                onSelectPreset={gallerySlot === "model" ? (preset) => {
                    handleSelectPresetModel(preset)
                    setGallerySlot(null)
                } : undefined}
            />
        </>
    )
}