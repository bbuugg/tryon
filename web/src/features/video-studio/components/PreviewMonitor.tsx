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
		
		const primaryCharacterNo = activeShot.characterNos?.[0]
		const char = characters.find(c => c.assetNo === primaryCharacterNo)
		if (char?.coverImageUrl) return resolveVideoFileUrl(char.coverImageUrl)
		
		return ""
	}

	const previewUrl = getPreviewUrl()

	return (
		<Card className="border-none bg-background/50 backdrop-blur-xl shadow-2xl shadow-primary/5 overflow-hidden">
			<CardHeader className="py-4 px-6 flex flex-row items-center justify-between border-b border-border/10 bg-muted/5">
				<div className="flex items-center gap-3">
					<div className="p-2 rounded-lg bg-primary/10 text-primary">
						<MonitorPlay className="size-4" />
					</div>
					<div>
						<CardTitle className="text-sm font-bold tracking-tight">节目监视器 (Program)</CardTitle>
						<CardDescription className="text-[10px] mt-0.5 opacity-60">
							{project.name} · {project.aspectRatio} · {formatMs(project.totalDurationMs)}
						</CardDescription>
					</div>
				</div>
				{activeShot && (
					<Badge variant="outline" className="font-mono text-[10px] bg-primary/5 border-primary/20 text-primary px-2 py-0.5">
						{formatMs(activeShot.frameMs)} / {activeShot.shotId.slice(0, 8)}
					</Badge>
				)}
			</CardHeader>
			<CardContent className="p-6">
				<div 
					className={cn(
						"relative mx-auto overflow-hidden rounded-2xl bg-black shadow-[0_0_50px_-12px_rgba(0,0,0,0.5)] border border-white/10 transition-all duration-500 group",
						project.aspectRatio === "16:9" ? "aspect-video" : project.aspectRatio === "9:16" ? "aspect-[9/16] max-h-[500px]" : "aspect-square"
					)}
				>
					{previewUrl ? (
						<img 
							src={previewUrl} 
							alt="Preview" 
							className="h-full w-full object-cover animate-in fade-in zoom-in-95 duration-700" 
						/>
					) : (
						<div className="absolute inset-0 flex flex-col items-center justify-center gap-4 text-muted-foreground/30 bg-gradient-to-b from-muted/5 to-transparent">
							<div className="size-16 rounded-full border border-dashed border-muted-foreground/20 flex items-center justify-center bg-muted/5">
								<MonitorPlay className="size-8 opacity-20" />
							</div>
							<p className="text-[10px] max-w-[200px] text-center font-medium">生成快照后在此预览渲染效果</p>
						</div>
					)}

					{/* Overlay Info - Professional Style */}
					{activeShot && (
						<div className="absolute bottom-4 left-4 right-4 opacity-0 group-hover:opacity-100 transition-all duration-300 translate-y-2 group-hover:translate-y-0">
							<div className="flex items-center gap-3 bg-black/40 backdrop-blur-md p-3 rounded-xl border border-white/10 shadow-2xl">
								<div className="size-10 rounded-lg overflow-hidden bg-white/5 border border-white/10 flex-shrink-0">
									<img src={previewUrl} className="w-full h-full object-cover opacity-50" />
								</div>
								<div className="flex-1 min-w-0">
									<p className="text-[10px] font-bold text-white leading-none mb-1 truncate">{activeShot.name}</p>
									<p className="text-[9px] text-white/50 truncate font-medium">
										{videoLensLabels[activeShot.lens]} · {activeShot.cameraMovement}
									</p>
								</div>
								<Badge variant="outline" className="text-[9px] border-white/10 bg-white/5 text-white/70 h-5 px-1.5">
									{activeShot.snapshotStatus}
								</Badge>
							</div>
						</div>
					)}
					
					{/* Safe Area Guides (Subtle) */}
					<div className="absolute inset-0 pointer-events-none border-[20px] border-transparent opacity-20 group-hover:opacity-40 transition-opacity">
						<div className="w-full h-full border border-white/10 rounded-sm" />
					</div>
				</div>

				<div className="mt-8 space-y-3">
					<div className="flex items-center justify-between px-1">
						<span className="text-[10px] font-bold text-muted-foreground uppercase tracking-widest">播放进度</span>
						<div className="font-mono text-[10px] font-bold text-primary bg-primary/5 px-2 py-0.5 rounded border border-primary/10">
							{activeShot ? formatMs(activeShot.frameMs) : "00:00.0"}
						</div>
					</div>
					<div className="h-1.5 w-full bg-muted/30 rounded-full overflow-hidden p-0.5 border border-border/5">
						<div 
							className="h-full bg-gradient-to-r from-primary to-primary/60 rounded-full shadow-[0_0_10px_rgba(var(--primary),0.3)] transition-all duration-500 ease-out" 
							style={{ width: `${activeShot ? (activeShot.frameMs / project.totalDurationMs) * 100 : 0}%` }} 
						/>
					</div>
				</div>
			</CardContent>
		</Card>
	)
}
