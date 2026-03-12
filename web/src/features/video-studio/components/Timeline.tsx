import { useEffect, useMemo, useRef, useState } from "react"
import { cn } from "@/lib/utils"
import type { VideoShot, VideoAsset } from "../types"
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle } from "@/components/ui/alert-dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Clock, Scissors, SquarePlus, X } from "lucide-react"
import { resolveVideoFileUrl } from "../api/video"

interface TimelineProps {
	shots: VideoShot[]
	activeShotId: string
	totalDurationMs: number
	characters: VideoAsset[]
	scenes: VideoAsset[]
	onShotSelect: (shotId: string) => void
	onAddShot: () => void
	onShotUpdate: (shotId: string, patch: Partial<VideoShot>) => void
	onShotsBatchUpdate: (shots: VideoShot[]) => void
	onShotDelete: (shotId: string) => void
}

export function Timeline({
	shots,
	activeShotId,
	totalDurationMs,
	characters,
	scenes,
	onShotSelect,
	onAddShot,
	onShotUpdate,
	onShotsBatchUpdate,
	onShotDelete,
}: TimelineProps) {
	const containerRef = useRef<HTMLDivElement>(null)
	const [zoom, setZoom] = useState(1) // pixels per ms
	const [currentTimeMs, setCurrentTimeMs] = useState(0)
	const dragStateRef = useRef<{
		shotId: string
		mode: "move" | "resize"
		startX: number
		startFrameMs: number
		startDurationMs: number
	} | null>(null)
	const [pendingDeleteShotId, setPendingDeleteShotId] = useState<string | null>(null)

	const minDurationMs = 500
	const trackPadding = 16

	// Pixel scaling
	const pxPerMs = 0.1 * zoom // default 100ms = 10px

	const sortedShots = useMemo(() => {
		return [...shots].sort((a, b) => a.frameMs - b.frameMs)
	}, [shots])

	// Scroll active shot into view when activeShotId changes
	useEffect(() => {
		const container = containerRef.current
		if (!container) return
		const activeShot = shots.find(s => s.shotId === activeShotId)
		if (!activeShot) return
		const shotLeft = trackPadding + activeShot.frameMs * pxPerMs
		const shotRight = shotLeft + activeShot.durationMs * pxPerMs
		const { scrollLeft, clientWidth } = container
		if (shotLeft < scrollLeft) {
			container.scrollTo({ left: shotLeft - trackPadding, behavior: "smooth" })
		} else if (shotRight > scrollLeft + clientWidth) {
			container.scrollTo({ left: shotRight - clientWidth + trackPadding, behavior: "smooth" })
		}
	}, [activeShotId])

	function formatMs(value: number) {
		const totalSeconds = Math.floor(value / 1000)
		const minutes = String(Math.floor(totalSeconds / 60)).padStart(2, "0")
		const seconds = String(totalSeconds % 60).padStart(2, "0")
		const tenths = Math.floor((value % 1000) / 100)
		return `${minutes}:${seconds}.${tenths}`
	}

	// Render time ruler
	const rulerTicks = useMemo(() => {
		const ticks = []
		const stepMs = 5000 / zoom // every 5 seconds at zoom 1
		for (let i = 0; i <= totalDurationMs + 10000; i += stepMs) {
			ticks.push(i)
		}
		return ticks
	}, [totalDurationMs, zoom])

	useEffect(() => {
		const handleMove = (event: MouseEvent) => {
			const drag = dragStateRef.current
			if (!drag) return
			event.preventDefault()

			const deltaMs = (event.clientX - drag.startX) / pxPerMs

			if (drag.mode === "move") {
				const nextFrameMs = Math.max(0, Math.round(drag.startFrameMs + deltaMs))
				onShotUpdate(drag.shotId, { frameMs: nextFrameMs })
				setCurrentTimeMs(nextFrameMs)
				return
			}

			const nextDurationMs = Math.max(minDurationMs, Math.round(drag.startDurationMs + deltaMs))
			onShotUpdate(drag.shotId, { durationMs: nextDurationMs })
		}

		const handleUp = () => {
			dragStateRef.current = null
		}

		window.addEventListener("mousemove", handleMove)
		window.addEventListener("mouseup", handleUp)
		return () => {
			window.removeEventListener("mousemove", handleMove)
			window.removeEventListener("mouseup", handleUp)
		}
	}, [onShotUpdate, pxPerMs])

	const applySequentialLayout = () => {
		let cursor = 0
		const nextShots = sortedShots.map((shot) => {
			const nextShot = { ...shot, frameMs: cursor }
			cursor += Math.max(minDurationMs, shot.durationMs)
			return nextShot
		})
		onShotsBatchUpdate(nextShots)
	}

	const applyEvenDuration = () => {
		if (sortedShots.length === 0) return
		const perShot = Math.max(minDurationMs, Math.floor(totalDurationMs / sortedShots.length))
		let cursor = 0
		const nextShots = sortedShots.map((shot) => {
			const nextShot = { ...shot, frameMs: cursor, durationMs: perShot }
			cursor += perShot
			return nextShot
		})
		onShotsBatchUpdate(nextShots)
	}

	const getShotPreviewUrl = (shot: VideoShot) => {
		if (shot.snapshotImageUrl) return resolveVideoFileUrl(shot.snapshotImageUrl)
		const scene = scenes.find((item) => item.assetNo === shot.sceneNo)
		if (scene?.coverImageUrl) return resolveVideoFileUrl(scene.coverImageUrl)
		const primaryCharacterNo = shot.characterNos?.[0]
		const char = characters.find((item) => item.assetNo === primaryCharacterNo)
		return char?.coverImageUrl ? resolveVideoFileUrl(char.coverImageUrl) : ""
	}

	return (
		<>
			{/* Toolbar */}
			<div className="flex items-center justify-between px-1">
				<div className="flex items-center gap-3">
					{/* Timecode */}
					<div className="flex items-center gap-1.5 text-primary font-mono text-sm font-bold bg-primary/5 px-2.5 py-1 rounded-md border border-primary/10">
						<Clock className="size-3.5" />
						{formatMs(currentTimeMs)}
					</div>
					{/* Zoom */}
					<div className="flex items-center gap-1 p-0.5 bg-muted/40 rounded-md border border-border/20">
						<button
							onClick={() => setZoom(z => Math.max(0.2, z - 0.2))}
							className="size-6 rounded bg-background shadow-sm hover:bg-muted font-bold text-sm transition-all active:scale-95"
						>−</button>
						<span className="text-[10px] font-bold text-muted-foreground px-1.5 tabular-nums">{zoom.toFixed(1)}x</span>
						<button
							onClick={() => setZoom(z => Math.min(5, z + 0.2))}
							className="size-6 rounded bg-background shadow-sm hover:bg-muted font-bold text-sm transition-all active:scale-95"
						>+</button>
					</div>
					{/* Layout tools */}
					<div className="h-4 w-px bg-border/40" />
					<div className="flex items-center gap-1.5">
						<Button
							variant="ghost"
							size="sm"
							onClick={applySequentialLayout}
							className="h-7 px-2 text-[10px] text-muted-foreground hover:text-foreground"
						>
							顺序排列
						</Button>
						<Button
							variant="ghost"
							size="sm"
							onClick={applyEvenDuration}
							className="h-7 px-2 text-[10px] text-muted-foreground hover:text-foreground"
						>
							均分时长
						</Button>
					</div>
				</div>
				<Button
					type="button"
					variant="outline"
					onClick={onAddShot}
				>
					<SquarePlus className="size-3.5" />
					添加镜头
				</Button>
			</div>

			<div
				ref={containerRef}
				className="relative h-80 overflow-x-auto overflow-y-hidden rounded-2xl border border-border/20 bg-background/50 backdrop-blur-xl shadow-xl shadow-primary/5 custom-scrollbar"
			>
				{/* Ruler */}
				<div className="sticky top-0 z-20 h-8 border-b border-border/40 bg-background/80 backdrop-blur-md">
					<div
						className="relative h-full"
						style={{ minWidth: "100%", width: (totalDurationMs + 5000) * pxPerMs + trackPadding * 2 }}
						onClick={(e) => {
							if (containerRef.current) {
								const rect = containerRef.current.getBoundingClientRect()
								const x = e.clientX - rect.left + containerRef.current.scrollLeft - trackPadding
								setCurrentTimeMs(Math.max(0, Math.floor(x / pxPerMs)))
							}
						}}
					>
						{rulerTicks.map(ms => (
							<div
								key={ms}
								className="absolute top-0 flex flex-col items-center"
								style={{ left: trackPadding + ms * pxPerMs }}
							>
								<div className="h-2 w-px bg-muted-foreground/40" />
								<span className="text-[10px] text-muted-foreground/60 mt-1">{formatMs(ms)}</span>
							</div>
						))}
					</div>
				</div>

				{/* Playhead */}
				<div
					className="absolute top-0 bottom-0 z-30 w-px bg-primary shadow-[0_0_8px_rgba(var(--primary),0.5)] pointer-events-none"
					style={{ left: trackPadding + currentTimeMs * pxPerMs }}
				>
					<div className="absolute -top-1 -left-1.5 size-3 rounded-full bg-primary shadow-lg" />
				</div>

				{/* Tracks */}
				<div
					className="relative p-4 pt-10"
					style={{ minWidth: "100%", width: (totalDurationMs + 5000) * pxPerMs + trackPadding * 2, minHeight: "100%" }}
				>
					{/* Video Track Label */}
					<div className="-mt-6 mb-2 flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-wider text-muted-foreground/40">
						<Scissors className="size-3" />
						Video
					</div>

					{/* Shots */}
					<div className="relative h-28 mb-4">
						{sortedShots.map((shot) => (
							<div
								key={shot.shotId}
								className={cn(
									"absolute top-0 h-full rounded-lg border flex flex-col overflow-hidden transition-all group cursor-grab select-none",
									activeShotId === shot.shotId
										? "border-primary bg-primary/10 shadow-[0_0_12px_rgba(var(--primary),0.2)] ring-2 ring-primary/20 z-10"
										: "border-border/60 bg-background hover:border-primary/40 hover:bg-muted/40",
									shot.snapshotStatus === "pending" && "border-amber-400/80 shadow-[0_0_8px_rgba(251,191,36,0.35)]",
									shot.snapshotStatus === "succeeded" && "border-emerald-400/80 shadow-[0_0_8px_rgba(52,211,153,0.35)]",
									shot.snapshotStatus === "failed" && "border-rose-400/80 shadow-[0_0_8px_rgba(244,63,94,0.35)]"
								)}
								style={{
									left: shot.frameMs * pxPerMs,
									width: shot.durationMs * pxPerMs,
									minWidth: "40px"
								}}
								onClick={(e) => {
									e.stopPropagation()
									onShotSelect(shot.shotId)
									setCurrentTimeMs(shot.frameMs)
								}}
								onMouseDown={(e) => {
									if ((e.target as HTMLElement).dataset?.slot === "resize-handle") return
									e.stopPropagation()
									dragStateRef.current = {
										shotId: shot.shotId,
										mode: "move",
										startX: e.clientX,
										startFrameMs: shot.frameMs,
										startDurationMs: shot.durationMs,
									}
								}}
							>
								<div className="flex h-5 items-center justify-between px-2 bg-muted/30 border-b border-border/20 text-[10px] font-medium truncate">
									<span>{shot.name}</span>
									<span className="text-muted-foreground/60">{shot.durationMs}ms</span>
								</div>

								<div className="flex-1 relative overflow-hidden">
									{getShotPreviewUrl(shot) && (
										shot.snapshotStatus === "succeeded" ? (
											<video
												src={getShotPreviewUrl(shot)}
												className="absolute inset-0 w-full h-full object-cover opacity-60 group-hover:opacity-100 transition-opacity"
												muted
												loop
												playsInline
												onMouseEnter={e => (e.currentTarget as HTMLVideoElement).play()}
												onMouseLeave={e => (e.currentTarget as HTMLVideoElement).pause()}
											/>
										) : (
											<img
												src={getShotPreviewUrl(shot)}
												className="absolute inset-0 w-full h-full object-cover opacity-60 group-hover:opacity-100 transition-opacity"
												alt=""
											/>
										)
									)}
									<div className="absolute inset-0 bg-gradient-to-b from-transparent to-background/20" />

									<div className="absolute bottom-1 left-2">
										<Badge variant="outline" className="scale-75 origin-left py-0 h-4 border-muted-foreground/20 bg-background/40 backdrop-blur-sm">
											{shot.shotId}
										</Badge>
									</div>
								</div>

								<button
									type="button"
									data-slot="resize-handle"
									className="absolute right-0 top-0 h-full w-2 cursor-ew-resize bg-gradient-to-l from-primary/30 to-transparent opacity-0 group-hover:opacity-100 transition-opacity"
									onMouseDown={(e) => {
										e.stopPropagation()
										dragStateRef.current = {
											shotId: shot.shotId,
											mode: "resize",
											startX: e.clientX,
											startFrameMs: shot.frameMs,
											startDurationMs: shot.durationMs,
										}
									}}
								/>
								<button
									type="button"
									className="absolute right-2 top-2 size-5 rounded-full bg-black/50 text-white flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity"
									onClick={(e) => {
										e.stopPropagation()
										setPendingDeleteShotId(shot.shotId)
									}}
									aria-label="删除镜头"
								>
									<X className="size-3" />
								</button>
							</div>
						))}
					</div>

					{/* Audio / Narration Track Placeholder */}
					<div className="sticky left-0 z-10 mb-2 flex items-center gap-2 text-[10px] font-bold uppercase tracking-wider text-muted-foreground/50">
						Narration Track
					</div>
					<div className="h-12 rounded-lg border border-dashed border-border/40 bg-muted/5 flex items-center justify-center">
						<span className="text-[10px] text-muted-foreground/30">根据镜头文案自动生成的音频流将显示在此处</span>
					</div>
				</div>
			</div>

			<AlertDialog open={!!pendingDeleteShotId} onOpenChange={(open) => { if (!open) setPendingDeleteShotId(null) }}>
				<AlertDialogContent>
					<AlertDialogHeader>
						<AlertDialogTitle>删除镜头</AlertDialogTitle>
						<AlertDialogDescription>确定要删除该镜头吗？此操作不可撤销。</AlertDialogDescription>
					</AlertDialogHeader>
					<AlertDialogFooter>
						<AlertDialogCancel>取消</AlertDialogCancel>
						<AlertDialogAction onClick={() => { if (pendingDeleteShotId) { onShotDelete(pendingDeleteShotId); setPendingDeleteShotId(null) } }}>删除</AlertDialogAction>
					</AlertDialogFooter>
				</AlertDialogContent>
			</AlertDialog>
		</>
	)
}
