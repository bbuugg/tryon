import { useEffect, useState } from "react"
import { Coins, ImageIcon, Loader2 } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { cn } from "@/lib/utils"

import { listMyImages, listPublicImages, type UserImage } from "../api/image"
import type { TryOnPresetModel } from "../types"

type Tab = "my" | "public" | "preset"

type Props = {
  open: boolean
  imageType: string
  onClose: () => void
  onSelect: (image: UserImage) => void
  onSelectPreset?: (preset: TryOnPresetModel) => void
  presetOptions?: TryOnPresetModel[]
}

export function ImageGalleryDialog({ open, imageType, onClose, onSelect, onSelectPreset, presetOptions = [] }: Props) {
  const hasPresets = presetOptions.length > 0 && !!onSelectPreset
  const [tab, setTab] = useState<Tab>("my")
  const [images, setImages] = useState<UserImage[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(false)
  const [selected, setSelected] = useState<UserImage | null>(null)
  const [selectedPreset, setSelectedPreset] = useState<TryOnPresetModel | null>(null)

  useEffect(() => {
    if (!open) return
    const initialTab: Tab = hasPresets ? "preset" : "my"
    setTab(initialTab)
    setPage(1)
    setSelected(null)
    setSelectedPreset(null)
    if (initialTab !== "preset") load(initialTab, 1)
  }, [open, imageType])

  async function load(t: "my" | "public", p: number) {
    setLoading(true)
    try {
      const res = t === "my"
        ? await listMyImages(imageType, p, 20)
        : await listPublicImages(imageType, p, 20)
      setImages(res.list ?? [])
      setTotal(res.total ?? 0)
      setPage(p)
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : "加载图库失败")
    } finally {
      setLoading(false)
    }
  }

  function switchTab(t: Tab) {
    setTab(t)
    setPage(1)
    setSelected(null)
    setSelectedPreset(null)
    if (t !== "preset") load(t, 1)
  }

  function handleConfirm() {
    if (tab === "preset") {
      if (!selectedPreset || !onSelectPreset) return
      onSelectPreset(selectedPreset)
      onClose()
      return
    }
    if (!selected) return
    onSelect(selected)
    onClose()
  }

  const totalPages = Math.ceil(total / 20)
  const typeLabel = imageType === "model" ? "模特图" : "服饰图"
  const canConfirm = tab === "preset" ? !!selectedPreset : !!selected

  return (
    <Dialog open={open} onOpenChange={(o) => { if (!o) onClose() }}>
      <DialogContent className="max-w-3xl h-[80vh] flex flex-col">
        <DialogHeader>
          <DialogTitle>选择{typeLabel}</DialogTitle>
          <DialogDescription>
            从我的上传记录或公开图库中选择一张图片
          </DialogDescription>
        </DialogHeader>

        <div className="flex gap-1 border-b mb-1">
          {hasPresets && (
            <button
              type="button"
              onClick={() => switchTab("preset")}
              className={cn(
                "px-4 py-2 text-sm font-medium border-b-2 -mb-px transition-colors",
                tab === "preset"
                  ? "border-primary text-primary"
                  : "border-transparent text-muted-foreground hover:text-foreground"
              )}
            >
              预设模特
            </button>
          )}
          <button
            type="button"
            onClick={() => switchTab("my")}
            className={cn(
              "px-4 py-2 text-sm font-medium border-b-2 -mb-px transition-colors",
              tab === "my"
                ? "border-primary text-primary"
                : "border-transparent text-muted-foreground hover:text-foreground"
            )}
          >
            我的图库
          </button>
          <button
            type="button"
            onClick={() => switchTab("public")}
            className={cn(
              "px-4 py-2 text-sm font-medium border-b-2 -mb-px transition-colors",
              tab === "public"
                ? "border-primary text-primary"
                : "border-transparent text-muted-foreground hover:text-foreground"
            )}
          >
            公开图库
          </button>
        </div>

        <div className="flex-1 overflow-y-auto min-h-0">
        {tab === "preset" ? (
          <div className="grid grid-cols-3 sm:grid-cols-4 md:grid-cols-5 gap-3 py-1 pr-1">
            {presetOptions.map((preset) => (
              <button
                key={preset.id}
                type="button"
                onClick={() => setSelectedPreset(preset)}
                className={cn(
                  "relative rounded-lg overflow-hidden border-2 transition-all aspect-[3/4] bg-muted",
                  selectedPreset?.id === preset.id
                    ? "border-primary shadow-md shadow-primary/20"
                    : "border-transparent hover:border-primary/40"
                )}
              >
                <img src={preset.previewUrl} alt={preset.title} className="w-full h-full object-cover" />
                <div className="absolute bottom-0 left-0 right-0 bg-black/60 px-1.5 py-1">
                  <p className="text-white text-[10px] truncate">{preset.title}</p>
                </div>
                {selectedPreset?.id === preset.id && (
                  <div className="absolute inset-0 ring-2 ring-primary ring-inset rounded-lg pointer-events-none" />
                )}
              </button>
            ))}
          </div>
        ) : loading ? (
          <div className="flex items-center justify-center h-64">
            <Loader2 className="size-6 animate-spin text-muted-foreground" />
          </div>
        ) : images.length === 0 ? (
          <div className="flex flex-col items-center justify-center h-64 text-muted-foreground gap-2">
            <ImageIcon className="size-10 opacity-30" />
            <span className="text-sm">{tab === "my" ? "你还没有上传过图片" : "暂无公开图片"}</span>
          </div>
        ) : (
          <div className="grid grid-cols-3 sm:grid-cols-4 md:grid-cols-5 gap-3 py-1 pr-1">
            {images.map((img) => (
              <button
                key={img.imageNo}
                type="button"
                onClick={() => setSelected(img)}
                className={cn(
                  "relative rounded-lg overflow-hidden border-2 transition-all aspect-[3/4] bg-muted",
                  selected?.imageNo === img.imageNo
                    ? "border-primary shadow-md shadow-primary/20"
                    : "border-transparent hover:border-primary/40"
                )}
              >
                <img src={img.fileUrl} alt={img.title} className="w-full h-full object-cover" />
                <div className="absolute bottom-0 left-0 right-0 bg-black/60 px-1.5 py-1">
                  <p className="text-white text-[10px] truncate">{img.title}</p>
                  {tab === "public" && (
                    <div className="flex items-center gap-0.5 mt-0.5">
                      <Coins className="size-2.5 text-amber-400" />
                      <span className="text-amber-400 text-[10px] font-bold">
                        {img.pointsCost > 0 ? img.pointsCost : "免费"}
                      </span>
                    </div>
                  )}
                </div>
                {selected?.imageNo === img.imageNo && (
                  <div className="absolute inset-0 ring-2 ring-primary ring-inset rounded-lg pointer-events-none" />
                )}
              </button>
            ))}
          </div>
        )}
        </div>

        {tab !== "preset" && totalPages > 1 && (
          <div className="flex items-center justify-center gap-2 pt-2">
            <Button type="button" variant="outline" disabled={page <= 1} onClick={() => load(tab as "my" | "public", page - 1)}>上一页</Button>
            <span className="text-sm text-muted-foreground">{page} / {totalPages}</span>
            <Button type="button" variant="outline" disabled={page >= totalPages} onClick={() => load(tab as "my" | "public", page + 1)}>下一页</Button>
          </div>
        )}

        <div className="flex justify-end gap-2 pt-2 border-t">
          <Button type="button" variant="outline" onClick={onClose}>取消</Button>
          <Button type="button" disabled={!canConfirm} onClick={handleConfirm}>
            {tab === "preset"
              ? (selectedPreset ? `使用 ${selectedPreset.title}` : "请选择预设")
              : selected
                ? `使用此图${tab === "public" && selected.pointsCost > 0 ? `（${selected.pointsCost} 积分）` : ""}`
                : "请选择图片"}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  )
}
