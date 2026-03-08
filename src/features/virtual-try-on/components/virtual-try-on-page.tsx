import {useEffect, useRef, useState} from "react"
import {useLocation} from "react-router"

import {createPassportLoginUrl} from "@/app/navigation"
import {ThreePanelWorkspace} from "@/app/layout/three-panel-workspace"
import {Spinner} from "@/components/ui/spinner"
import {acceptAgreement} from "@/features/auth/api/session"
import {useSessionStore} from "@/features/auth/store/session-store"

import {
    createTryOnTask,
    getTryOnProviderOptions,
    getTryOnTaskDetail,
    getTryOnTaskList,
    resolveTryOnFileUrl,
    uploadTryOnFile,
} from "../api/try-on"
import {tryOnPresets} from "../data/mock"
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
import {AgreementConsentDialog} from "./agreement-consent-dialog"
import {HistoryPanel, PreviewPanel} from "./preview-panel"
import {TryOnForm} from "./try-on-form"

const defaultPreset = tryOnPresets[0]
const loginRequiredMessage = "请先登录后再上传素材并生成试穿效果。"
const taskCostPoints = 100
const defaultHistoryPageSize = 5
const genericTryOnFailureMessage = "试穿生成失败，请稍后重试。"
const genericHistoryDetailFailureMessage = "读取历史任务详情失败，请稍后重试。"
const genericTaskDetailFailureMessage = "获取任务详情失败，请稍后重试。"
const genericTaskCreateFailureMessage = "创建试穿任务失败，请稍后重试。"
const genericTaskSyncRetryMessage = "任务状态同步中，正在自动重试。"
const disabledAccountMessage = "当前账号已被禁用，如有需要请联系管理员。"
const agreementRequiredMessage = "使用 AI 试衣功能前，请先阅读并同意隐私政策与免责声明。"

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

function isAgreementRequiredError(message: string | null | undefined) {
    return (message ?? "").includes("请先阅读并同意隐私政策与免责声明")
}

export function VirtualTryOnPage() {
    const {pathname, search, hash} = useLocation()
    const redirectURI = `${pathname}${search}${hash}` || "/try-on"
    const loginUrl = createPassportLoginUrl(redirectURI)
    const {sessionUser, isLoggedIn, isDisabled, hasAcceptedAgreement, isSessionLoading, refreshSession} = useSessionStore()
    const [formState, setFormState] = useState(initialFormState)
    const [catalogState, setCatalogState] = useState<ProviderCatalogState>({status: "loading"})
    const [modelAsset, setModelAsset] = useState<SelectedImageAsset | null>(null)
    const [garmentAsset, setGarmentAsset] = useState<SelectedImageAsset | null>(null)
    const [preview, setPreview] = useState<PreviewState>({
        status: "idle",
        summary: "上传素材后即可开始试穿。创建任务后会进入队列等待处理。",
        lastGeneratedAt: null,
    })
    const [history, setHistory] = useState<TryOnTaskListItem[]>([])
    const [historyPagination, setHistoryPagination] = useState({
        page: 1,
        pageSize: defaultHistoryPageSize,
        total: 0,
    })
    const [isHistoryLoading, setIsHistoryLoading] = useState(false)
    const [isAgreementDialogOpen, setIsAgreementDialogOpen] = useState(false)
    const [agreementError, setAgreementError] = useState<string | null>(null)
    const [isAcceptingAgreement, setIsAcceptingAgreement] = useState(false)
    const pollTimerRef = useRef<number | null>(null)
    const historyRequestRef = useRef(0)
    const pendingAgreementActionRef = useRef<null | (() => void | Promise<void>)>(null)

    const providerOptions = catalogState.status === "ready" ? catalogState.providers : []
    const currentProvider =
        providerOptions.find((item) => item.providerKey === formState.providerKey) ?? providerOptions[0]
    const currentModelOptions = currentProvider?.models ?? []
    const currentPoints = sessionUser?.points ?? 0
    const insufficientPointsMessage = `积分不足（当前 ${currentPoints}，需要 ${taskCostPoints}）`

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

        if (isAgreementRequiredError(message)) {
            return agreementRequiredMessage
        }

        if (message.includes("积分不足")) {
            return insufficientPointsMessage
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
        setFormState((current) =>
            normalizeFormSelection(
                {
                    ...current,
                    prompt: detail.prompt,
                    providerKey: detail.providerKey,
                    modelKey: detail.modelKey,
                    garmentType: detail.garmentType,
                    fitPriority: detail.fitPriority,
                    strength: detail.strength,
                },
                providerOptions,
            ),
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

    const openAgreementDialog = (action?: () => void | Promise<void>) => {
        pendingAgreementActionRef.current = action ?? null
        setAgreementError(null)
        setIsAgreementDialogOpen(true)
    }

    const handleAgreementDialogOpenChange = (open: boolean) => {
        if (!open) {
            pendingAgreementActionRef.current = null
            setAgreementError(null)
        }
        setIsAgreementDialogOpen(open)
    }

    const handleAcceptAgreement = async () => {
        setIsAcceptingAgreement(true)
        setAgreementError(null)

        try {
            await acceptAgreement()
            const nextSession = await refreshSession()

            if (!nextSession.loggedIn || !nextSession.user) {
                setAgreementError(loginRequiredMessage)
                return
            }

            if (nextSession.isDisabled) {
                pendingAgreementActionRef.current = null
                setIsAgreementDialogOpen(false)
                setPreview({
                    status: "failed",
                    summary: disabledAccountMessage,
                    lastGeneratedAt: null,
                    failReason: disabledAccountMessage,
                    resultImageUrl: null,
                })
                return
            }

            if (!nextSession.hasAcceptedAgreement) {
                setAgreementError("协议状态同步失败，请稍后重试。")
                return
            }

            const pendingAction = pendingAgreementActionRef.current
            pendingAgreementActionRef.current = null
            setIsAgreementDialogOpen(false)
            setAgreementError(null)

            if (pendingAction) {
                await pendingAction()
            }
        } catch (error) {
            const message = getErrorMessage(error) || "同意协议失败，请稍后重试。"

            if (message.includes("请先登录") || message.includes("当前账号已被禁用")) {
                void refreshSession()
            }

            setAgreementError(getPublicFailureMessage(message, "同意协议失败，请稍后重试。"))
        } finally {
            setIsAcceptingAgreement(false)
        }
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
        } catch (error) {
            if (requestId !== historyRequestRef.current) {
                return
            }

            if (isAgreementRequiredError(getErrorMessage(error))) {
                void refreshSession()
                openAgreementDialog(() => doLoadHistory(safePage))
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
        if (!isLoggedIn || isDisabled || !hasAcceptedAgreement) {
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

    useEffect(() => {
        if (isSessionLoading) {
            return
        }

        if (!isLoggedIn || isDisabled || !hasAcceptedAgreement) {
            resetHistory()
            return
        }

        void loadHistory(historyPagination.page)

        return () => {
            historyRequestRef.current += 1
        }
    }, [hasAcceptedAgreement, isDisabled, isLoggedIn, isSessionLoading])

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
        if (isLoggedIn && !isDisabled && !isSessionLoading && !hasAcceptedAgreement) {
            openAgreementDialog(() => applyPreset(preset))
            return
        }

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

        if (!hasAcceptedAgreement) {
            openAgreementDialog(() => doLoadHistory(historyPagination.page))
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

        if (!hasAcceptedAgreement) {
            openAgreementDialog(() => doLoadHistory(page))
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
                    ? detail.resultSummary || "试穿结果已生成，可查看大图细节。"
                    : detail.status === "pending"
	                        ? "任务已进入队列，轮到后会自动开始生成。"
                        : "正在执行试穿生成流程。"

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

    const loadHistoryDetail = async (entry: TryOnTaskListItem) => {
        if (!isLoggedIn) {
            setPreview({
                status: "failed",
                summary: loginRequiredMessage,
                lastGeneratedAt: null,
                failReason: loginRequiredMessage,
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

        if (pollTimerRef.current) {
            window.clearTimeout(pollTimerRef.current)
            pollTimerRef.current = null
        }

        try {
			const detail = await getTryOnTaskDetail(entry.taskNo)
            applyTaskDetailToForm(detail)
            applyTaskDetailToPreview(detail)
        } catch (error) {
            if (isAgreementRequiredError(getErrorMessage(error))) {
                void refreshSession()
                openAgreementDialog(() => loadHistoryDetail(entry))
                return
            }

            const publicMessage = getPublicFailureMessage(
                getErrorMessage(error),
                genericHistoryDetailFailureMessage,
            )

            setPreview({
                status: "failed",
                summary: publicMessage,
                lastGeneratedAt: null,
                failReason: publicMessage,
            })
        }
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

        if (!hasAcceptedAgreement) {
            openAgreementDialog(() => loadHistoryDetail(entry))
            return
        }

        void loadHistoryDetail(entry)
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

            if (isAgreementRequiredError(errorMessage)) {
                void refreshSession()
                setPreview((current) => ({
                    ...current,
                    summary: agreementRequiredMessage,
                    failReason: null,
                }))
                openAgreementDialog(() => pollTask(taskNo))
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

            if (!latestSession.hasAcceptedAgreement) {
                openAgreementDialog(() => generateTryOn())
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
                summary: "素材上传完成，正在创建试穿任务并投递队列...",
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

            if (isAgreementRequiredError(errorMessage)) {
                void refreshSession()
                openAgreementDialog(() => generateTryOn())
                setPreview({
                    status: "failed",
                    summary: agreementRequiredMessage,
                    lastGeneratedAt: null,
                    failReason: agreementRequiredMessage,
                    resultImageUrl: null,
                })
                return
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

        if (!hasAcceptedAgreement) {
            openAgreementDialog(() => generateTryOn())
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
                    : "生成试穿效果"
    const footerStatusMessage =
        isSessionLoading
            ? "正在同步登录态..."
            : !isLoggedIn
                ? "请先登录后上传模特图、服饰图，并生成个人试穿记录。"
                : isDisabled
                    ? disabledAccountMessage
                    : !hasAcceptedAgreement
                        ? agreementRequiredMessage
                : currentPoints < taskCostPoints
                    ? insufficientPointsMessage
                    : preview.status === "failed"
                        ? preview.summary
                        : "先上传两张素材图，再生成首版 AI 试穿预览。"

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
                            hasAcceptedAgreement={hasAcceptedAgreement}
                            isSessionLoading={isSessionLoading}
                            isGenerating={isBusy}
                            loginUrl={loginUrl}
                            submitLabel={submitLabel}
                            statusMessage={footerStatusMessage}
                            onChange={handleFormChange}
                            onAssetChange={handleAssetChange}
                            onSelectPresetModel={handleSelectPresetModel}
                            onApplyPreset={handleApplyPreset}
                            onGenerate={handleGenerate}
                            onRequireAgreement={() => openAgreementDialog()}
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
                                            ? "当前账号已被禁用，暂不可查看个人试穿记录。"
                                        : isLoggedIn && !hasAcceptedAgreement
                                            ? "同意隐私政策与免责声明后可查看你的个人试穿记录。"
                                        : isLoggedIn
                                            ? "生成后会在这里沉淀试穿版本记录。"
                                            : "登录后可查看你的个人试穿记录。"
                            }
                            onSelect={handleHistorySelect}
                            onRefresh={handleHistoryRefresh}
                            onPageChange={handleHistoryPageChange}
                        />
                    </div>
                }
                aside={<PreviewPanel preview={preview}/>}
            />
            <AgreementConsentDialog
                open={isAgreementDialogOpen}
                isSubmitting={isAcceptingAgreement}
                error={agreementError}
                onOpenChange={handleAgreementDialogOpenChange}
                onAccept={handleAcceptAgreement}
            />
        </>
    )
}