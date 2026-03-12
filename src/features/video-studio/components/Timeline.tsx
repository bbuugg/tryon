import { useRef, useState, useMemo } from "react"
import { cn } from "@/lib/utils"
import type { VideoShot } from "../types"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Clock, Scissors, SquarePlus } from "lucide-react"

interface TimelineProps {
	shots: VideoShot[]
	activeShotId: string
	totalDurationMs: number
	onShotSelect: (shotId: string) => void
	onAddShot: () => void
}

export function Timeline({
	shots,
	activeShotId,
	totalDurationMs,
	onShotSelect,
	onAddShot,
}: TimelineProps) {
	const containerRef = useRef<HTMLDivElement>(null)
	const [zoom, setZoom] = useState(1) // pixels per ms
	const [currentTimeMs, setCurrentTimeMs] = useState(0)

	// Pixel scaling
	const pxPerMs = 0.1 * zoom // default 100ms = 10px

	const sortedShots = useMemo(() => {
		return [...shots].sort((a, b) => a.frameMs - b.frameMs)
	}, [shots])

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

	return (
		<div className="flex flex-col gap-3">
			<div className="flex items-center justify-between px-3">
				<div className="flex items-center gap-6">
					<div className="flex items-center gap-3 text-primary font-mono text-xl font-bold bg-primary/5 px-3 py-1 rounded-lg border border-primary/10 shadow-inner">
						<Clock className="size-5" />
						{formatMs(currentTimeMs)}
					</div>
					<div className="flex items-center gap-2 p-1 bg-muted/30 rounded-lg border border-border/10">
						<button 
							onClick={() => setZoom(z => Math.max(0.2, z - 0.2))}
							className="size-7 rounded-md bg-background shadow-sm hover:bg-muted font-bold transition-all active:scale-95"
						>-</button>
						<span className="text-[10px] uppercase font-bold text-muted-foreground px-2 tracking-widest">Zoom {zoom.toFixed(1)}x</span>
						<button 
							onClick={() => setZoom(z => Math.min(5, z + 0.2))}
							className="size-7 rounded-md bg-background shadow-sm hover:bg-muted font-bold transition-all active:scale-95"
						>+</button>
					</div>
				</div>
				<Button
					variant="ghost"
					size="sm"
					onClick={onAddShot}
					className="h-9 px-4 gap-2 text-xs font-bold text-primary bg-primary/5 hover:bg-primary/10 rounded-full border border-primary/20 transition-all active:scale-95"
				>
					<SquarePlus className="size-4" />
					添加新镜头
				</Button>
			</div>

			<div 
				ref={containerRef}
				className="relative h-72 overflow-x-auto overflow-y-hidden rounded-2xl border-none bg-background/50 backdrop-blur-xl shadow-2xl shadow-primary/5 custom-scrollbar"
			>
				{/* Ruler */}
				<div className="sticky top-0 z-20 h-8 border-b border-border/40 bg-background/80 backdrop-blur-md">
					<div 
						className="relative h-full"
						style={{ width: (totalDurationMs + 5000) * pxPerMs }}
					>
						{rulerTicks.map(ms => (
							<div 
								key={ms}
								className="absolute top-0 flex flex-col items-center"
								style={{ left: ms * pxPerMs }}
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
					style={{ left: currentTimeMs * pxPerMs }}
				>
					<div className="absolute -top-1 -left-1.5 size-3 rounded-full bg-primary shadow-lg" />
				</div>

				{/* Tracks */}
				<div 
					className="relative p-4 pt-10"
					style={{ width: (totalDurationMs + 5000) * pxPerMs, minHeight: "100%" }}
					onClick={(e) => {
						if (containerRef.current) {
							const rect = containerRef.current.getBoundingClientRect()
							const x = e.clientX - rect.left + containerRef.current.scrollLeft
							setCurrentTimeMs(Math.max(0, Math.floor(x / pxPerMs)))
						}
					}}
				>
					{/* Video Track Label */}
					<div className="sticky left-0 z-10 -mt-6 mb-2 flex items-center gap-2 text-[10px] font-bold uppercase tracking-wider text-muted-foreground/50">
						<Scissors className="size-3" />
						Video Track
					</div>

					{/* Shots */}
					<div className="relative h-24 mb-6">
						{sortedShots.map((shot) => (
							<div
								key={shot.shotId}
								className={cn(
									"absolute top-0 h-full rounded-lg border flex flex-col overflow-hidden transition-all group",
									activeShotId === shot.shotId 
										? "border-primary bg-primary/10 shadow-[0_0_12px_rgba(var(--primary),0.2)] ring-2 ring-primary/20 z-10" 
										: "border-border/60 bg-background hover:border-primary/40 hover:bg-muted/40"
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
							>
								<div className="flex h-5 items-center justify-between px-2 bg-muted/30 border-b border-border/20 text-[10px] font-medium truncate">
									<span>{shot.name}</span>
									<span className="text-muted-foreground/60">{shot.durationMs}ms</span>
								</div>
								
								<div className="flex-1 relative overflow-hidden">
									{shot.snapshotImageUrl && (
										<img 
											src={shot.snapshotImageUrl} 
											className="absolute inset-0 w-full h-full object-cover opacity-60 group-hover:opacity-100 transition-opacity" 
											alt="" 
										/>
									)}
									<div className="absolute inset-0 bg-gradient-to-b from-transparent to-background/20" />
									
									<div className="absolute bottom-1 left-2">
										<Badge variant="outline" className="scale-75 origin-left py-0 h-4 border-muted-foreground/20 bg-background/40 backdrop-blur-sm">
											{shot.shotId}
										</Badge>
									</div>
								</div>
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
		</div>
	)
}
