import { useEffect, useRef, useState } from "react"

import { ThreePanelWorkspace } from "@/app/layout/three-panel-workspace"

import { fitPriorityLabels, garmentTypeLabels, tryOnPresets } from "../data/mock"
import type {
  PreviewState,
  SelectedImageAsset,
  TryOnFormState,
  TryOnPreset,
} from "../types"
import { PreviewPanel } from "./preview-panel"
import { TryOnForm } from "./try-on-form"
import { TryOnSidebar } from "./try-on-sidebar"

const defaultPreset = tryOnPresets[0]

const initialFormState: TryOnFormState = {
  prompt: defaultPreset.prompt,
  garmentType: defaultPreset.garmentType,
  fitPriority: defaultPreset.fitPriority,
  strength: defaultPreset.strength,
}

export function VirtualTryOnPage() {
  const [formState, setFormState] = useState(initialFormState)
  const [modelAsset, setModelAsset] = useState<SelectedImageAsset | null>(null)
  const [garmentAsset, setGarmentAsset] = useState<SelectedImageAsset | null>(null)
  const [preview, setPreview] = useState<PreviewState>({
    status: "idle",
    summary: "上传素材后即可开始试穿。当前版本已经具备三栏工作区和本地预览能力。",
    lastGeneratedAt: null,
  })
  const [history, setHistory] = useState<string[]>([])
  const timeoutRef = useRef<number | null>(null)

  useEffect(() => {
    return () => {
      if (timeoutRef.current) {
        window.clearTimeout(timeoutRef.current)
      }

      if (modelAsset) {
        URL.revokeObjectURL(modelAsset.previewUrl)
      }

      if (garmentAsset) {
        URL.revokeObjectURL(garmentAsset.previewUrl)
      }
    }
  }, [garmentAsset, modelAsset])

  const handleFormChange = (patch: Partial<TryOnFormState>) => {
    setFormState((current) => ({ ...current, ...patch }))
  }

  const handleApplyPreset = (preset: TryOnPreset) => {
    setFormState({
      prompt: preset.prompt,
      garmentType: preset.garmentType,
      fitPriority: preset.fitPriority,
      strength: preset.strength,
    })
  }

  const handleAssetChange = (slot: "model" | "garment", file: File | null) => {
    const setAsset = slot === "model" ? setModelAsset : setGarmentAsset

    setAsset((previous) => {
      if (previous) {
        URL.revokeObjectURL(previous.previewUrl)
      }

      return file
        ? {
            name: file.name,
            previewUrl: URL.createObjectURL(file),
          }
        : null
    })
  }

  const handleGenerate = () => {
    if (!modelAsset || !garmentAsset || !formState.prompt.trim()) {
      return
    }

    if (timeoutRef.current) {
      window.clearTimeout(timeoutRef.current)
    }

    setPreview({
      status: "generating",
      summary: "正在根据模特图、服装图与提示词生成试穿效果，请稍候...",
      lastGeneratedAt: null,
    })

    timeoutRef.current = window.setTimeout(() => {
      const generatedAt = new Date().toLocaleTimeString("zh-CN", {
        hour: "2-digit",
        minute: "2-digit",
      })

      setPreview({
        status: "ready",
        summary: `已生成首版试穿预览：以${garmentTypeLabels[formState.garmentType]}为目标服装，采用${fitPriorityLabels[formState.fitPriority]}策略，并以 ${formState.strength}% 的强度保留服装轮廓与纹理。下一步可以接入真实模型 API 输出结果图。`,
        lastGeneratedAt: generatedAt,
      })

      setHistory((current) => [
        `${generatedAt} · ${modelAsset.name} × ${garmentAsset.name}`,
        ...current,
      ].slice(0, 5))
    }, 1100)
  }

  return (
    <ThreePanelWorkspace
      sidebar={<TryOnSidebar />}
      main={
        <div className="mx-auto w-full xl:mx-0 xl:max-w-[560px] 2xl:max-w-[600px]">
          <TryOnForm
            formState={formState}
            modelAsset={modelAsset}
            garmentAsset={garmentAsset}
            isGenerating={preview.status === "generating"}
            onChange={handleFormChange}
            onAssetChange={handleAssetChange}
            onApplyPreset={handleApplyPreset}
            onGenerate={handleGenerate}
          />
        </div>
      }
      aside={
        <PreviewPanel
          formState={formState}
          modelAsset={modelAsset}
          garmentAsset={garmentAsset}
          preview={preview}
          history={history}
        />
      }
    />
  )
}