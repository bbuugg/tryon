import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { MonitorPlay } from "lucide-react"
import { resolveVideoFileUrl } from "../api/video"
import type { VideoProjectDetail, VideoShot, VideoAsset } from "../types"
import { videoLensLabels } from "../data/mock"
import { cn } from "@/lib/utils"

interface PreviewMonitorProps {
	project: VideoProjectDetail
	activeShot: VideoShot | null
	characters: VideoAsset[]
	scenes: VideoAsset[]
}

export function PreviewMonitor({
	project,
	activeShot,
	characters,
	scenes,
}: PreviewMonitorProps) {
	const formatMs = (value: number) => {
		const totalSeconds = Math.floor(value / 1000)
		const minutes = String(Math.floor(totalSeconds / 60)).padStart(2, "0")
		const seconds = String(totalSeconds % 60).padStart(2, "0")
		const tenths = Math.floor((value % 1000) / 100)
		return `${minutes}:${seconds}.${tenths}`
	}

	const getPreviewUrl = () => {
		if (!activeShot) return ""
		if (activeShot.snapshotImageUrl) return resolveVideoFileUrl(activeShot.snapshotImageUrl)
		
		const scene = scenes.find(s => s.assetNo === activeShot.sceneNo)
		if (scene?.coverImageUrl) return resolveVideoFileUrl(scene.coverImageUrl)
		
		const char = characters.find(c => c.assetNo === activeShot.characterNo)
		if (char?.coverImageUrl) return resolveVideoFileUrl(char.coverImageUrl)
		
		return ""
	}

	const previewUrl = getPreviewUrl()

	return (
		<Card className="border border-border/60 bg-black/5 shadow-inner">
			<CardHeader className="py-3 px-4 flex flex-row items-center justify-between border-b border-border/40">
				<div>
					<CardTitle className="text-sm flex items-center gap-2">
						<MonitorPlay className="size-4 text-primary" />
						节目监视器 (Program)
					</CardTitle>
					<CardDescription className="text-[10px] mt-0.5">
						{project.name} · {project.aspectRatio} · {formatMs(project.totalDurationMs)}
					</CardDescription>
				</div>
				{activeShot && (
					<Badge variant="secondary" className="font-mono text-[10px]">
						{formatMs(activeShot.frameMs)} / {activeShot.shotId}
					</Badge>
				)}
			</CardHeader>
			<CardContent className="p-4 bg-muted/20">
				<div 
					className={cn(
						"relative mx-auto overflow-hidden rounded-xl bg-black border border-white/5 shadow-2xl transition-all duration-300 group",
						project.aspectRatio === "16:9" ? "aspect-video" : project.aspectRatio === "9:16" ? "aspect-[9/16] max-h-[500px]" : "aspect-square"
					)}
				>
					{previewUrl ? (
						<img 
							src={previewUrl} 
							alt="Preview" 
							className="h-full w-full object-cover animate-in fade-in duration-500" 
						/>
					) : (
						<div className="absolute inset-0 flex flex-col items-center justify-center gap-4 text-muted-foreground/40 pb-8">
							<div className="size-16 rounded-full border-2 border-dashed border-muted-foreground/20 flex items-center justify-center">
								<MonitorPlay className="size-8" />
							</div>
							<p className="text-[10px] max-w-[200px] text-center">生成快照后在此预览渲染效果</p>
						</div>
					)}

					{/* Overlay Info */}
					{activeShot && (
						<div className="absolute bottom-4 left-4 right-4 opacity-0 group-hover:opacity-100 transition-opacity">
							<div className="flex items-center gap-2 bg-black/60 backdrop-blur-md p-2 rounded-lg border border-white/10">
								<div className="flex-1">
									<p className="text-[10px] font-bold text-white/90">{activeShot.name}</p>
									<p className="text-[8px] text-white/40">{videoLensLabels[activeShot.lens]} · {activeShot.cameraMovement}</p>
								</div>
								<Badge variant="outline" className="text-[10px] border-white/20 text-white/60">
									{activeShot.snapshotStatus}
								</Badge>
							</div>
						</div>
					)}
				</div>

				<div className="mt-6 flex items-center justify-center gap-4">
					<div className="h-0.5 flex-1 bg-border/40 rounded-full overflow-hidden">
						<div 
							className="h-full bg-primary" 
							style={{ width: `${activeShot ? (activeShot.frameMs / project.totalDurationMs) * 100 : 0}%` }} 
						/>
					</div>
					<div className="font-mono text-[10px] text-muted-foreground">
						{activeShot ? formatMs(activeShot.frameMs) : "00:00.0"}
					</div>
				</div>
			</CardContent>
		</Card>
	)
}
