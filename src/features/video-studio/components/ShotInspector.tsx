import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Textarea } from "@/components/ui/textarea"
import { Badge } from "@/components/ui/badge"
import { Wand2, Layers, Settings2, FileText } from "lucide-react"
import type { VideoShot, VideoAsset, VideoProjectDetail } from "../types"
import { videoAspectRatioOptions, videoLensOptions, videoLensLabels } from "../data/mock"

interface ShotInspectorProps {
	project: VideoProjectDetail
	activeShot: VideoShot | null
	characters: VideoAsset[]
	scenes: VideoAsset[]
	onProjectUpdate: (patch: Partial<VideoProjectDetail>) => void
	onShotUpdate: (patch: Partial<VideoShot>) => void
}

export function ShotInspector({
	project,
	activeShot,
	characters,
	scenes,
	onProjectUpdate,
	onShotUpdate,
}: ShotInspectorProps) {
	if (!activeShot) {
		return (
			<Card className="border border-border/60">
				<CardHeader>
					<CardTitle className="text-sm">项目设置</CardTitle>
				</CardHeader>
				<CardContent className="space-y-4">
					<div className="space-y-1.5">
						<label className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">项目名称</label>
						<Input 
							value={project.name} 
							onChange={(e) => onProjectUpdate({ name: e.target.value })} 
							className="h-8 text-xs"
						/>
					</div>
					<div className="space-y-1.5">
						<label className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">比例</label>
						<Select 
							value={project.aspectRatio} 
							onValueChange={(v) => onProjectUpdate({ aspectRatio: v as any })}
						>
							<SelectTrigger className="h-8 text-xs">
								<SelectValue />
							</SelectTrigger>
							<SelectContent>
								{videoAspectRatioOptions.map(opt => (
									<SelectItem key={opt.value} value={opt.value} className="text-xs">{opt.label}</SelectItem>
								))}
							</SelectContent>
						</Select>
					</div>
				</CardContent>
			</Card>
		)
	}

	return (
		<div className="space-y-4 h-[calc(100vh-250px)] overflow-y-auto pr-1 pb-10 custom-scrollbar">
			<Card className="border border-border/60">
				<CardHeader className="pb-3 border-b border-border/40">
					<div className="flex items-center justify-between">
						<CardTitle className="text-sm flex items-center gap-2">
							<Settings2 className="size-4 text-primary" />
							镜头检查器 (Inspector)
						</CardTitle>
						<Badge variant="outline" className="text-[9px] font-mono">{activeShot.shotId}</Badge>
					</div>
					<CardDescription className="text-[10px]">调整当前镜头的构图、动作及内容参数</CardDescription>
				</CardHeader>
				<CardContent className="p-4 space-y-5">
					{/* Basic Info */}
					<div className="grid gap-4 grid-cols-2">
						<div className="space-y-1.5">
							<label className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">镜头名称</label>
							<Input 
								value={activeShot.name} 
								onChange={(e) => onShotUpdate({ name: e.target.value })} 
								className="h-8 text-xs"
							/>
						</div>
						<div className="space-y-1.5">
							<label className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">镜头类型</label>
							<Select 
								value={activeShot.lens} 
								onValueChange={(v) => onShotUpdate({ lens: v as any })}
							>
								<SelectTrigger className="h-8 text-xs">
									<SelectValue />
								</SelectTrigger>
								<SelectContent>
									{videoLensOptions.map(opt => (
										<SelectItem key={opt.value} value={opt.value} className="text-xs">{opt.label}</SelectItem>
									))}
								</SelectContent>
							</Select>
						</div>
					</div>

					{/* Assets */}
					<div className="space-y-4">
						<div className="space-y-1.5">
							<label className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">关联角色</label>
							<Select 
								value={activeShot.characterNo} 
								onValueChange={(v) => onShotUpdate({ characterNo: v })}
							>
								<SelectTrigger className="h-8 text-xs">
									<SelectValue />
								</SelectTrigger>
								<SelectContent>
									{characters.map(item => (
										<SelectItem key={item.assetNo} value={item.assetNo} className="text-xs">{item.name}</SelectItem>
									))}
								</SelectContent>
							</Select>
						</div>
						<div className="space-y-1.5">
							<label className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">关联场景</label>
							<Select 
								value={activeShot.sceneNo} 
								onValueChange={(v) => onShotUpdate({ sceneNo: v })}
							>
								<SelectTrigger className="h-8 text-xs">
									<SelectValue />
								</SelectTrigger>
								<SelectContent>
									{scenes.map(item => (
										<SelectItem key={item.assetNo} value={item.assetNo} className="text-xs">{item.name}</SelectItem>
									))}
								</SelectContent>
							</Select>
						</div>
					</div>

					{/* Timing */}
					<div className="grid gap-4 grid-cols-2">
						<div className="space-y-1.5">
							<label className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">起始时间 (ms)</label>
							<Input 
								type="number"
								value={activeShot.frameMs} 
								onChange={(e) => onShotUpdate({ frameMs: Number(e.target.value) })} 
								className="h-8 text-xs font-mono"
							/>
						</div>
						<div className="space-y-1.5">
							<label className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">持续时间 (ms)</label>
							<Input 
								type="number"
								value={activeShot.durationMs} 
								onChange={(e) => onShotUpdate({ durationMs: Number(e.target.value) })} 
								className="h-8 text-xs font-mono"
							/>
						</div>
					</div>

					{/* Prompts */}
					<div className="space-y-4">
						<div className="space-y-1.5">
							<label className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground flex items-center gap-1.5">
								<Layers className="size-3" />
								镜头提示词 (Visual Prompt)
							</label>
							<Textarea 
								value={activeShot.prompt} 
								onChange={(e) => onShotUpdate({ prompt: e.target.value })} 
								className="text-xs min-h-[80px] bg-muted/30 border-none resize-none"
								placeholder="描述画面的细节..."
							/>
						</div>
						<div className="space-y-1.5">
							<label className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground flex items-center gap-1.5">
								<FileText className="size-3" />
								视频提示词 (Script / Narration)
							</label>
							<Textarea 
								value={activeShot.narration} 
								onChange={(e) => onShotUpdate({ narration: e.target.value })} 
								className="text-xs min-h-[80px] bg-muted/30 border-none resize-none"
								placeholder="填写旁白配音或台词..."
							/>
						</div>
					</div>

					{/* Summary */}
					<div className="rounded-xl border border-border/40 bg-primary/5 p-3 space-y-2">
						<div className="flex items-center gap-2 text-[10px] font-bold text-primary">
							<Wand2 className="size-3" />
							AI 生成摘要
						</div>
						<div className="grid grid-cols-2 gap-x-4 gap-y-1.5 text-[10px]">
							<div className="text-muted-foreground">当前角色：</div>
							<div className="font-medium truncate">{characters.find(c => c.assetNo === activeShot.characterNo)?.name || "N/A"}</div>
							<div className="text-muted-foreground">场景背景：</div>
							<div className="font-medium truncate">{scenes.find(s => s.assetNo === activeShot.sceneNo)?.name || "N/A"}</div>
							<div className="text-muted-foreground">机位构图：</div>
							<div className="font-medium">{videoLensLabels[activeShot.lens]}</div>
						</div>
					</div>
				</CardContent>
			</Card>
		</div>
	)
}
