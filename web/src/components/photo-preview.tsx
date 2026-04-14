import type { ReactElement } from "react"

import { RotateCw, X, ZoomIn, ZoomOut } from "lucide-react"
import { PhotoProvider, PhotoView } from "react-photo-view"

import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"

type PhotoPreviewProps = {
  src: string
  children: ReactElement
  className?: string
  maskOpacity?: number
  photoClosable?: boolean
}

const PREVIEW_SCALE_STEP = 0.5

export function PhotoPreview({
  src,
  children,
  className,
  maskOpacity = 0.96,
  photoClosable = false,
}: PhotoPreviewProps) {
  return (
    <PhotoProvider
      className={cn("app-photo-preview", className)}
      maskOpacity={maskOpacity}
      photoClosable={photoClosable}
      toolbarRender={({ scale, onScale, rotate, onRotate, onClose }) => (
        <div className="pointer-events-auto absolute left-1/2 top-3 z-20 flex -translate-x-1/2 items-center gap-1 rounded-full border border-white/12 bg-black/50 p-1.5 shadow-[0_10px_30px_rgba(0,0,0,0.28)] backdrop-blur-md">
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            className="rounded-full border-0 bg-transparent text-white/88 shadow-none hover:bg-white/12 hover:text-white"
            onClick={(event) => {
              event.stopPropagation()
              onScale(clampPreviewScale(scale - PREVIEW_SCALE_STEP))
            }}
            aria-label="缩小预览"
          >
            <ZoomOut className="size-4" />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            className="rounded-full border-0 bg-transparent text-white/88 shadow-none hover:bg-white/12 hover:text-white"
            onClick={(event) => {
              event.stopPropagation()
              onScale(clampPreviewScale(scale + PREVIEW_SCALE_STEP))
            }}
            aria-label="放大预览"
          >
            <ZoomIn className="size-4" />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            className="rounded-full border-0 bg-transparent text-white/88 shadow-none hover:bg-white/12 hover:text-white"
            onClick={(event) => {
              event.stopPropagation()
              onRotate(rotate + 90)
            }}
            aria-label="顺时针旋转 90 度"
          >
            <RotateCw className="size-4" />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="rounded-full border-0 bg-transparent px-3 text-white/88 shadow-none hover:bg-white/12 hover:text-white"
            onClick={(event) => {
              event.stopPropagation()
              onScale(1)
              onRotate(0)
            }}
          >
            重置
          </Button>
          <div className="mx-1 h-5 w-px bg-white/12" />
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            className="rounded-full border-0 bg-transparent text-white/88 shadow-none hover:bg-white/12 hover:text-white"
            onClick={(event) => {
              event.stopPropagation()
              onClose(event)
            }}
            aria-label="关闭预览"
          >
            <X className="size-4" />
          </Button>
        </div>
      )}
    >
      <PhotoView src={src}>{children}</PhotoView>
    </PhotoProvider>
  )
}

function clampPreviewScale(scale: number) {
  return Math.min(6, Math.max(1, Number(scale.toFixed(2))))
}