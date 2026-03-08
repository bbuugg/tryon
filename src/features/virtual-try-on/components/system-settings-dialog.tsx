import { useCallback, useEffect, useState } from "react"
import { CheckCircle2, LoaderCircle, Plus, Save, ShieldCheck, Trash2 } from "lucide-react"
import { toast } from "sonner"

import {
  deleteTryOnModel,
  deleteTryOnProvider,
  getTryOnModelManageList,
  getTryOnProviderManageList,
  saveTryOnModel,
  saveTryOnProvider,
} from "@/features/virtual-try-on/api/try-on"
import type { TryOnModelManageItem, TryOnProviderManageItem } from "@/features/virtual-try-on/types"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Spinner } from "@/components/ui/spinner"
import { Textarea } from "@/components/ui/textarea"

const NEW_PROVIDER_VALUE = "__new_provider__"
const NEW_MODEL_VALUE = "__new_model__"

type SystemSettingsDialogProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
}

type ProviderFormState = {
  id: number
  providerKey: string
  providerName: string
  description: string
  status: string
  sort: string
  configJson: string
}

type ModelFormState = {
  id: number
  providerId: number
  modelKey: string
  modelName: string
  description: string
  capability: string
  status: string
  isDefault: string
  sort: string
  configJson: string
}

type DeleteConfirmState = {
  target: "provider" | "model"
  id: number
  name: string
}

function createEmptyProviderForm(): ProviderFormState {
  return {
    id: 0,
    providerKey: "",
    providerName: "",
    description: "",
    status: "1",
    sort: "0",
    configJson: "",
  }
}

function createProviderForm(item?: TryOnProviderManageItem | null): ProviderFormState {
  if (!item) {
    return createEmptyProviderForm()
  }

  return {
    id: item.id,
    providerKey: item.providerKey,
    providerName: item.providerName,
    description: item.description,
    status: String(item.status),
    sort: String(item.sort),
    configJson: item.configJson,
  }
}

function createEmptyModelForm(providerId = 0): ModelFormState {
  return {
    id: 0,
    providerId,
    modelKey: "",
    modelName: "",
    description: "",
    capability: "image-edit",
    status: "1",
    isDefault: "0",
    sort: "0",
    configJson: "",
  }
}

function createModelForm(item?: TryOnModelManageItem | null, providerId = 0): ModelFormState {
  if (!item) {
    return createEmptyModelForm(providerId)
  }

  return {
    id: item.id,
    providerId: item.providerId,
    modelKey: item.modelKey,
    modelName: item.modelName,
    description: item.description,
    capability: item.capability,
    status: String(item.status),
    isDefault: String(item.isDefault),
    sort: String(item.sort),
    configJson: item.configJson,
  }
}

function parseInteger(value: string) {
  const parsed = Number.parseInt(value, 10)
  return Number.isNaN(parsed) ? 0 : parsed
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <label className="grid min-w-0 gap-1.5">
      <span className="text-xs font-medium text-muted-foreground">{label}</span>
      {children}
    </label>
  )
}

export function SystemSettingsDialog({ open, onOpenChange }: SystemSettingsDialogProps) {
  const [providers, setProviders] = useState<TryOnProviderManageItem[]>([])
  const [models, setModels] = useState<TryOnModelManageItem[]>([])
  const [selectedProviderId, setSelectedProviderId] = useState<number | null>(null)
  const [selectedModelId, setSelectedModelId] = useState<number | null>(null)
  const [providerForm, setProviderForm] = useState<ProviderFormState>(createEmptyProviderForm)
  const [modelForm, setModelForm] = useState<ModelFormState>(createEmptyModelForm)
  const [providerError, setProviderError] = useState<string | null>(null)
  const [modelError, setModelError] = useState<string | null>(null)
  const [providerFeedback, setProviderFeedback] = useState<string | null>(null)
  const [modelFeedback, setModelFeedback] = useState<string | null>(null)
  const [isLoadingProviders, setIsLoadingProviders] = useState(false)
  const [isLoadingModels, setIsLoadingModels] = useState(false)
  const [isSavingProvider, setIsSavingProvider] = useState(false)
  const [isSavingModel, setIsSavingModel] = useState(false)
  const [isDeletingProvider, setIsDeletingProvider] = useState(false)
  const [isDeletingModel, setIsDeletingModel] = useState(false)
  const [deleteConfirmState, setDeleteConfirmState] = useState<DeleteConfirmState | null>(null)

  const effectiveProviderId = selectedProviderId ?? providerForm.id ?? 0
  const canEditModel = effectiveProviderId > 0
  const hasPersistedProvider = providerForm.id > 0
  const hasPersistedModel = modelForm.id > 0
  const selectedProvider = providers.find((item) => item.id === selectedProviderId) ?? null
  const isDeleteConfirmOpen = deleteConfirmState !== null
  const isDeleteConfirmSubmitting = isDeletingProvider || isDeletingModel

  const loadProviders = useCallback(async (preferredProviderId?: number) => {
    setIsLoadingProviders(true)
    setProviderError(null)

    try {
      const response = await getTryOnProviderManageList()
      const nextProviders = response.list ?? []
      const preferredProvider =
        nextProviders.find((item) => item.id === preferredProviderId) ?? nextProviders[0] ?? null

      setProviders(nextProviders)
      setSelectedProviderId(preferredProvider?.id ?? null)
      setProviderForm(createProviderForm(preferredProvider))
      setModels([])
      setSelectedModelId(null)
      setModelForm(createEmptyModelForm(preferredProvider?.id ?? 0))
    } catch (error) {
      setProviders([])
      setSelectedProviderId(null)
      setProviderForm(createEmptyProviderForm())
      setModels([])
      setSelectedModelId(null)
      setModelForm(createEmptyModelForm())
      setProviderError(error instanceof Error ? error.message : "读取服务商配置失败，请稍后重试")
    } finally {
      setIsLoadingProviders(false)
    }
  }, [])

  const loadModels = useCallback(async (providerId: number, preferredModelId?: number) => {
    if (providerId <= 0) {
      setModels([])
      setSelectedModelId(null)
      setModelForm(createEmptyModelForm())
      return
    }

    setIsLoadingModels(true)
    setModelError(null)

    try {
      const response = await getTryOnModelManageList(providerId)
      const nextModels = response.list ?? []
      const preferredModel =
        nextModels.find((item) => item.id === preferredModelId) ?? nextModels[0] ?? null

      setModels(nextModels)
      setSelectedModelId(preferredModel?.id ?? null)
      setModelForm(createModelForm(preferredModel, providerId))
    } catch (error) {
      setModels([])
      setSelectedModelId(null)
      setModelForm(createEmptyModelForm(providerId))
      setModelError(error instanceof Error ? error.message : "读取模型配置失败，请稍后重试")
    } finally {
      setIsLoadingModels(false)
    }
  }, [])

  useEffect(() => {
    if (!open) {
      return
    }

    setProviderFeedback(null)
    setModelFeedback(null)
    void loadProviders()
  }, [loadProviders, open])

  useEffect(() => {
    if (!open || !selectedProviderId) {
      if (!selectedProviderId) {
        setModels([])
        setSelectedModelId(null)
        setModelForm(createEmptyModelForm())
      }
      return
    }

    void loadModels(selectedProviderId)
  }, [loadModels, open, selectedProviderId])

  const handleProviderSelect = (value: string) => {
    setProviderError(null)
    setProviderFeedback(null)
    setModelError(null)
    setModelFeedback(null)

    if (value === NEW_PROVIDER_VALUE) {
      setSelectedProviderId(null)
      setProviderForm(createEmptyProviderForm())
      setModels([])
      setSelectedModelId(null)
      setModelForm(createEmptyModelForm())
      return
    }

    const nextProviderId = Number(value)
    const nextProvider = providers.find((item) => item.id === nextProviderId) ?? null
    setSelectedProviderId(nextProviderId)
    setProviderForm(createProviderForm(nextProvider))
    setModels([])
    setSelectedModelId(null)
    setModelForm(createEmptyModelForm(nextProviderId))
  }

  const handleModelSelect = (value: string) => {
    setModelError(null)
    setModelFeedback(null)

    if (value === NEW_MODEL_VALUE) {
      setSelectedModelId(null)
      setModelForm(createEmptyModelForm(effectiveProviderId))
      return
    }

    const nextModelId = Number(value)
    const nextModel = models.find((item) => item.id === nextModelId) ?? null
    setSelectedModelId(nextModelId)
    setModelForm(createModelForm(nextModel, effectiveProviderId))
  }

  const handleSaveProvider = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setIsSavingProvider(true)
    setProviderError(null)
    setProviderFeedback(null)

    try {
      const response = await saveTryOnProvider({
        id: providerForm.id > 0 ? providerForm.id : undefined,
        providerKey: providerForm.providerKey.trim(),
        providerName: providerForm.providerName.trim(),
        description: providerForm.description.trim(),
        status: parseInteger(providerForm.status),
        sort: parseInteger(providerForm.sort),
        configJson: providerForm.configJson.trim(),
      })

      const successMessage = providerForm.id > 0 ? "服务商配置已更新" : "服务商配置已创建"
      setProviderFeedback(successMessage)
      toast.success(successMessage)
      await loadProviders(response.id)
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : "保存服务商配置失败，请稍后重试"
      setProviderError(errorMessage)
      toast.error(errorMessage)
    } finally {
      setIsSavingProvider(false)
    }
  }

  const handleSaveModel = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!canEditModel) {
      setModelError("请先保存服务商，再继续配置模型")
      return
    }

    setIsSavingModel(true)
    setModelError(null)
    setModelFeedback(null)

    try {
      const response = await saveTryOnModel({
        id: modelForm.id > 0 ? modelForm.id : undefined,
        providerId: effectiveProviderId,
        modelKey: modelForm.modelKey.trim(),
        modelName: modelForm.modelName.trim(),
        description: modelForm.description.trim(),
        capability: modelForm.capability.trim(),
        status: parseInteger(modelForm.status),
        isDefault: parseInteger(modelForm.isDefault),
        sort: parseInteger(modelForm.sort),
        configJson: modelForm.configJson.trim(),
      })

      const successMessage = modelForm.id > 0 ? "模型配置已更新" : "模型配置已创建"
      setModelFeedback(successMessage)
      toast.success(successMessage)
      await loadModels(effectiveProviderId, response.id)
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : "保存模型配置失败，请稍后重试"
      setModelError(errorMessage)
      toast.error(errorMessage)
    } finally {
      setIsSavingModel(false)
    }
  }

  const handleDeleteProvider = () => {
    if (!hasPersistedProvider) {
      setProviderError("请先选择已保存的服务商")
      return
    }

    setDeleteConfirmState({
      target: "provider",
      id: providerForm.id,
      name: providerForm.providerName || providerForm.providerKey,
    })
  }

  const handleDeleteModel = () => {
    if (!hasPersistedModel) {
      setModelError("请先选择已保存的模型")
      return
    }

    setDeleteConfirmState({
      target: "model",
      id: modelForm.id,
      name: modelForm.modelName || modelForm.modelKey,
    })
  }

  const handleDeleteConfirmOpenChange = (nextOpen: boolean) => {
    if (isDeleteConfirmSubmitting) {
      return
    }
    if (!nextOpen) {
      setDeleteConfirmState(null)
    }
  }

  const handleConfirmDelete = async () => {
    if (!deleteConfirmState) {
      return
    }

    if (deleteConfirmState.target === "provider") {
      setIsDeletingProvider(true)
      setProviderError(null)
      setProviderFeedback(null)
      setModelError(null)
      setModelFeedback(null)

      try {
        await deleteTryOnProvider(deleteConfirmState.id)
        setDeleteConfirmState(null)
        const successMessage = "服务商已删除"
        setProviderFeedback(successMessage)
        toast.success(successMessage)
        await loadProviders()
      } catch (error) {
        const errorMessage = error instanceof Error ? error.message : "删除服务商失败，请稍后重试"
        setProviderError(errorMessage)
        toast.error(errorMessage)
      } finally {
        setIsDeletingProvider(false)
      }
      return
    }

    setIsDeletingModel(true)
    setModelError(null)
    setModelFeedback(null)

    try {
      await deleteTryOnModel(deleteConfirmState.id)
      setDeleteConfirmState(null)
      const successMessage = "模型已删除"
      setModelFeedback(successMessage)
      toast.success(successMessage)
      await loadModels(effectiveProviderId)
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : "删除模型失败，请稍后重试"
      setModelError(errorMessage)
      toast.error(errorMessage)
    } finally {
      setIsDeletingModel(false)
    }
  }

  return (
    <>
	      <Dialog open={open} onOpenChange={onOpenChange}>
	        <DialogContent className="flex max-h-[min(88vh,960px)] max-w-[82rem] flex-col overflow-hidden border-0 p-0 sm:max-w-[82rem]">
          <DialogHeader className="border-b border-border/60 px-6 py-5 pr-14">
            <div className="flex items-center gap-2">
              <DialogTitle>系统设置</DialogTitle>
              <Badge variant="secondary" className="bg-primary/10 text-primary">
                <ShieldCheck className="size-3.5" />
                Root only
              </Badge>
            </div>
            <DialogDescription>
              使用本地 provider/model 管理接口维护服务商与模型配置。新建模型前请先保存对应服务商。
            </DialogDescription>
          </DialogHeader>

          <div className="grid min-h-0 flex-1 gap-4 overflow-y-auto px-6 pb-6 lg:grid-cols-2">
            <Card className="min-w-0 flex min-h-0 flex-col ring-1 ring-foreground/8">
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  服务商配置
                  {selectedProvider?.hasAdapter ? (
                    <Badge variant="secondary" className="bg-emerald-500/10 text-emerald-600">
                      已接入适配器
                    </Badge>
                  ) : null}
                </CardTitle>
                <CardDescription>维护 providerKey、名称、状态、排序和 JSON 扩展配置。</CardDescription>
              </CardHeader>
              <CardContent className="min-w-0 min-h-0 flex-1 overflow-y-auto pr-1">
                <form id="provider-settings-form" className="grid min-w-0 gap-4" onSubmit={handleSaveProvider}>
                  <Field label="服务商">
                    <Select value={selectedProviderId ? String(selectedProviderId) : NEW_PROVIDER_VALUE} onValueChange={handleProviderSelect}>
                      <SelectTrigger className="min-w-0 w-full overflow-hidden">
                        <SelectValue className="min-w-0" placeholder="选择服务商" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value={NEW_PROVIDER_VALUE}>
                          <span className="inline-flex items-center gap-2">
                            <Plus className="size-3.5" />
                            新建服务商
                          </span>
                        </SelectItem>
                        {providers.map((item) => (
                          <SelectItem key={item.id} value={String(item.id)}>
                            <span className="block min-w-0 truncate" title={`${item.providerName} · ${item.providerKey}`}>
                              {item.providerName} · {item.providerKey}
                            </span>
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </Field>

                  <div className="grid min-w-0 gap-4 sm:grid-cols-2">
                    <Field label="providerKey">
                      <Input
                        required
                        value={providerForm.providerKey}
                        onChange={(event) =>
                          setProviderForm((current) => ({ ...current, providerKey: event.target.value }))
                        }
                      />
                    </Field>
                    <Field label="providerName">
                      <Input
                        required
                        value={providerForm.providerName}
                        onChange={(event) =>
                          setProviderForm((current) => ({ ...current, providerName: event.target.value }))
                        }
                      />
                    </Field>
                  </div>

                  <div className="grid min-w-0 gap-4 sm:grid-cols-2">
                    <Field label="状态">
                      <Select
                        value={providerForm.status}
                        onValueChange={(value) => setProviderForm((current) => ({ ...current, status: value }))}
                      >
                        <SelectTrigger className="min-w-0 w-full">
                          <SelectValue className="min-w-0" placeholder="选择状态" />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="1">启用</SelectItem>
                          <SelectItem value="0">禁用</SelectItem>
                        </SelectContent>
                      </Select>
                    </Field>
                    <Field label="排序 sort">
                      <Input
                        type="number"
                        value={providerForm.sort}
                        onChange={(event) =>
                          setProviderForm((current) => ({ ...current, sort: event.target.value }))
                        }
                      />
                    </Field>
                  </div>

                  <Field label="描述">
                    <Textarea
                      rows={3}
                      value={providerForm.description}
                      onChange={(event) =>
                        setProviderForm((current) => ({ ...current, description: event.target.value }))
                      }
                    />
                  </Field>

                  <Field label="configJson">
                    <Textarea
                      rows={6}
                      placeholder='例如：{"baseURL":"https://..."}'
                      value={providerForm.configJson}
                      onChange={(event) =>
                        setProviderForm((current) => ({ ...current, configJson: event.target.value }))
                      }
                    />
                  </Field>

                  {providerError ? <p className="text-sm text-destructive">{providerError}</p> : null}
                  {providerFeedback ? (
                    <p className="inline-flex items-center gap-2 text-sm text-emerald-600">
                      <CheckCircle2 className="size-4" />
                      {providerFeedback}
                    </p>
                  ) : null}
                </form>
              </CardContent>
              <CardFooter className="border-border/60 bg-background/80 backdrop-blur-sm">
                <div className="flex w-full flex-wrap justify-end gap-2">
                  <Button
                    type="button"
                    variant="destructive"
                    className="rounded-xl"
                    disabled={!hasPersistedProvider || isSavingProvider || isDeletingProvider || isLoadingProviders}
                    onClick={handleDeleteProvider}
                  >
                    {isDeletingProvider ? <LoaderCircle className="size-4 animate-spin" /> : <Trash2 className="size-4" />}
                    删除服务商
                  </Button>
                  <Button
                    type="submit"
                    form="provider-settings-form"
                    className="rounded-xl"
                    disabled={isSavingProvider || isDeletingProvider || isLoadingProviders}
                  >
                    {isSavingProvider ? <LoaderCircle className="size-4 animate-spin" /> : <Save className="size-4" />}
                    保存服务商
                  </Button>
                </div>
              </CardFooter>
            </Card>

            <Card className="min-w-0 flex min-h-0 flex-col ring-1 ring-foreground/8">
              <CardHeader>
                <CardTitle>模型配置</CardTitle>
                <CardDescription>为选中的服务商维护模型标识、默认模型、能力描述和 JSON 扩展配置。</CardDescription>
              </CardHeader>
              <CardContent className="min-w-0 min-h-0 flex-1 overflow-y-auto pr-1">
                <form id="model-settings-form" className="grid min-w-0 gap-4" onSubmit={handleSaveModel}>
                  <Field label="模型">
                    <Select
                      disabled={!canEditModel || isLoadingModels}
                      value={selectedModelId ? String(selectedModelId) : NEW_MODEL_VALUE}
                      onValueChange={handleModelSelect}
                    >
                      <SelectTrigger className="min-w-0 w-full overflow-hidden">
                        <SelectValue className="min-w-0" placeholder={canEditModel ? "选择模型" : "请先保存服务商"} />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value={NEW_MODEL_VALUE}>
                          <span className="inline-flex items-center gap-2">
                            <Plus className="size-3.5" />
                            新建模型
                          </span>
                        </SelectItem>
                        {models.map((item) => (
                          <SelectItem key={item.id} value={String(item.id)}>
                            <span className="block min-w-0 truncate" title={`${item.modelName} · ${item.modelKey}`}>
                              {item.modelName} · {item.modelKey}
                            </span>
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </Field>

                  {!canEditModel ? (
                    <p className="rounded-xl bg-muted/60 px-3 py-2 text-sm text-muted-foreground">
                      请先保存服务商，再为该服务商创建或编辑模型。
                    </p>
                  ) : null}

                  <div className="grid min-w-0 gap-4 sm:grid-cols-2">
                    <Field label="modelKey">
                      <Input
                        required
                        disabled={!canEditModel}
                        value={modelForm.modelKey}
                        onChange={(event) =>
                          setModelForm((current) => ({ ...current, modelKey: event.target.value }))
                        }
                      />
                    </Field>
                    <Field label="modelName">
                      <Input
                        required
                        disabled={!canEditModel}
                        value={modelForm.modelName}
                        onChange={(event) =>
                          setModelForm((current) => ({ ...current, modelName: event.target.value }))
                        }
                      />
                    </Field>
                  </div>

                  <div className="grid min-w-0 gap-4 sm:grid-cols-2">
                    <Field label="能力 capability">
                      <Input
                        disabled={!canEditModel}
                        value={modelForm.capability}
                        onChange={(event) =>
                          setModelForm((current) => ({ ...current, capability: event.target.value }))
                        }
                      />
                    </Field>
                    <Field label="排序 sort">
                      <Input
                        type="number"
                        disabled={!canEditModel}
                        value={modelForm.sort}
                        onChange={(event) =>
                          setModelForm((current) => ({ ...current, sort: event.target.value }))
                        }
                      />
                    </Field>
                  </div>

                  <div className="grid min-w-0 gap-4 sm:grid-cols-2">
                    <Field label="状态">
                      <Select
                        disabled={!canEditModel}
                        value={modelForm.status}
                        onValueChange={(value) => setModelForm((current) => ({ ...current, status: value }))}
                      >
                        <SelectTrigger className="min-w-0 w-full">
                          <SelectValue className="min-w-0" placeholder="选择状态" />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="1">启用</SelectItem>
                          <SelectItem value="0">禁用</SelectItem>
                        </SelectContent>
                      </Select>
                    </Field>
                    <Field label="默认模型">
                      <Select
                        disabled={!canEditModel}
                        value={modelForm.isDefault}
                        onValueChange={(value) => setModelForm((current) => ({ ...current, isDefault: value }))}
                      >
                        <SelectTrigger className="min-w-0 w-full">
                          <SelectValue className="min-w-0" placeholder="选择默认状态" />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="1">是</SelectItem>
                          <SelectItem value="0">否</SelectItem>
                        </SelectContent>
                      </Select>
                    </Field>
                  </div>

                  <Field label="描述">
                    <Textarea
                      rows={3}
                      disabled={!canEditModel}
                      value={modelForm.description}
                      onChange={(event) =>
                        setModelForm((current) => ({ ...current, description: event.target.value }))
                      }
                    />
                  </Field>

                  <Field label="configJson">
                    <Textarea
                      rows={6}
                      disabled={!canEditModel}
                      placeholder='例如：{"model":"gpt-image-1"}'
                      value={modelForm.configJson}
                      onChange={(event) =>
                        setModelForm((current) => ({ ...current, configJson: event.target.value }))
                      }
                    />
                  </Field>

                  {isLoadingModels ? (
                    <p className="inline-flex items-center gap-2 text-sm text-muted-foreground">
                      <Spinner className="size-4 text-muted-foreground" />
                      正在读取模型配置...
                    </p>
                  ) : null}
                  {modelError ? <p className="text-sm text-destructive">{modelError}</p> : null}
                  {modelFeedback ? (
                    <p className="inline-flex items-center gap-2 text-sm text-emerald-600">
                      <CheckCircle2 className="size-4" />
                      {modelFeedback}
                    </p>
                  ) : null}
                </form>
              </CardContent>
              <CardFooter className="border-border/60 bg-background/80 backdrop-blur-sm">
                <div className="flex w-full flex-wrap justify-end gap-2">
                  <Button
                    type="button"
                    variant="destructive"
                    className="rounded-xl"
                    disabled={!canEditModel || !hasPersistedModel || isSavingModel || isDeletingModel || isLoadingModels}
                    onClick={handleDeleteModel}
                  >
                    {isDeletingModel ? <LoaderCircle className="size-4 animate-spin" /> : <Trash2 className="size-4" />}
                    删除模型
                  </Button>
                  <Button
                    type="submit"
                    form="model-settings-form"
                    className="rounded-xl"
                    disabled={!canEditModel || isSavingModel || isDeletingModel}
                  >
                    {isSavingModel ? <LoaderCircle className="size-4 animate-spin" /> : <Save className="size-4" />}
                    保存模型
                  </Button>
                </div>
              </CardFooter>
            </Card>
          </div>
        </DialogContent>
      </Dialog>

      <Dialog open={isDeleteConfirmOpen} onOpenChange={handleDeleteConfirmOpenChange}>
        <DialogContent className="max-w-md" showCloseButton={!isDeleteConfirmSubmitting}>
          <DialogHeader>
            <DialogTitle>
              {deleteConfirmState?.target === "provider" ? "确认删除服务商？" : "确认删除模型？"}
            </DialogTitle>
            <DialogDescription>
              {deleteConfirmState?.target === "provider"
                ? `删除服务商“${deleteConfirmState.name}”后将无法继续在设置中使用它。若该服务商下仍有模型，系统会阻止删除。`
                : `删除模型“${deleteConfirmState?.name ?? ""}”后，它会从当前服务商配置中移除。请确认是否继续。`}
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => setDeleteConfirmState(null)}
              disabled={isDeleteConfirmSubmitting}
            >
              取消
            </Button>
            <Button
              type="button"
              variant="destructive"
              onClick={handleConfirmDelete}
              disabled={isDeleteConfirmSubmitting}
            >
              {isDeleteConfirmSubmitting ? <LoaderCircle className="size-4 animate-spin" /> : <Trash2 className="size-4" />}
              确认删除
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}