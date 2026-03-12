import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Textarea } from "@/components/ui/textarea"
import { Badge } from "@/components/ui/badge"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Wand2, Layers, Settings2, FileText, Check } from "lucide-react"
import { useState } from "react"
import { cn } from "@/lib/utils"
import { resolveVideoFileUrl } from "../api/video"
import type { VideoShot, VideoAsset, VideoProjectDetail } from "../types"
import { videoLensOptions, videoLensLabels } from "../data/mock"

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
	const [isCharacterDialogOpen, setIsCharacterDialogOpen] = useState(false)
	const [isSceneDialogOpen, setIsSceneDialogOpen] = useState(false)
	const [pendingCharacterNos, setPendingCharacterNos] = useState<string[]>([])
	const [pendingSceneNo, setPendingSceneNo] = useState<string>("")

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
						<label className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">画幅比例</label>
						<div className="flex h-8 items-center px-3 rounded-md bg-muted/30 text-xs font-medium border border-border/20">
							{project.aspectRatio} (创建后不可修改)
						</div>
					</div>
				</CardContent>
			</Card>
		)
	}

	const activeCharacterNos = activeShot.characterNos ?? []
	const activeCharacters = characters.filter((char) => activeCharacterNos.includes(char.assetNo))
	const activeCharacterNames = activeCharacters.map((char) => char.name)

	const activeScene = scenes.find((scene) => scene.assetNo === activeShot.sceneNo)
	const activeSceneName = activeScene?.name || ""

	const openCharacterDialog = () => {
		setPendingCharacterNos(activeCharacterNos)
		setIsCharacterDialogOpen(true)
	}

	const openSceneDialog = () => {
		setPendingSceneNo(activeShot.sceneNo || "")
		setIsSceneDialogOpen(true)
	}

	const togglePendingCharacter = (assetNo: string) => {
		setPendingCharacterNos((prev) =>
			prev.includes(assetNo) ? prev.filter((item) => item !== assetNo) : [...prev, assetNo]
		)
	}

	return (
		<div className="space-y-4 pr-1 pb-10">
			<Card className="border-none bg-background/50 backdrop-blur-xl shadow-2xl shadow-primary/5 overflow-hidden">
				<CardHeader className="py-4 px-6 border-b border-border/10 bg-muted/5">
					<div className="flex items-center justify-between mb-1">
						<CardTitle className="text-sm font-bold flex items-center gap-2">
							<div className="p-1.5 rounded-md bg-primary/10 text-primary">
								<Settings2 className="size-3.5" />
							</div>
							镜头检查器 (Inspector)
						</CardTitle>
						<Badge variant="outline" className="text-[9px] font-mono bg-muted/50 border-border/20">{activeShot.shotId.slice(0, 8)}</Badge>
					</div>
					<CardDescription className="text-[10px] opacity-60">调整当前镜头的构图、动作及内容参数</CardDescription>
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
							<div className="flex flex-wrap items-center gap-2">
								<Button variant="outline" size="sm" className="h-8 text-xs" onClick={openCharacterDialog}>
									选择角色
								</Button>
							</div>
							{activeCharacters.length > 0 ? (
								<div className="flex flex-wrap gap-2">
									{activeCharacters.map((char) => (
										<div
											key={char.assetNo}
											className="flex items-center gap-2 rounded-full border border-border/40 bg-muted/20 pr-3"
										>
											<img
												src={resolveVideoFileUrl(char.coverImageUrl)}
												alt={char.name}
												className="size-8 rounded-full object-cover"
											/>
											<span className="text-[10px] font-medium">{char.name}</span>
										</div>
									))}
								</div>
							) : (
								<span className="text-[10px] text-muted-foreground">未选择角色</span>
							)}
						</div>
						<div className="space-y-1.5">
							<label className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">关联场景</label>
							<div className="flex flex-wrap items-center gap-2">
								<Button variant="outline" size="sm" className="h-8 text-xs" onClick={openSceneDialog}>
									选择场景
								</Button>
							</div>
							{activeScene ? (
								<div className="w-full rounded-xl border border-border/40 bg-muted/20 overflow-hidden">
									<img
										src={resolveVideoFileUrl(activeScene.coverImageUrl)}
										alt={activeScene.name}
										className="w-full h-auto object-cover"
									/>
									<div className="px-3 py-2">
										<span className="text-[10px] font-medium truncate block">{activeScene.name}</span>
									</div>
								</div>
							) : (
								<span className="text-[10px] text-muted-foreground">未选择场景</span>
							)}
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
								className="text-xs min-h-[80px] bg-muted/20 border border-border/40 resize-none"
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
								className="text-xs min-h-[80px] bg-muted/20 border border-border/40 resize-none"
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
						{activeCharacters.length > 0 && (
							<div className="flex flex-wrap gap-2">
								{activeCharacters.map((char) => (
									<div key={char.assetNo} className="flex items-center gap-2 rounded-full bg-background/70 border border-border/40 pr-3">
										<img
											src={resolveVideoFileUrl(char.coverImageUrl)}
											alt={char.name}
											className="size-6 rounded-full object-cover"
										/>
										<span className="text-[10px] font-medium">{char.name}</span>
									</div>
								))}
							</div>
						)}
						<div className="grid grid-cols-2 gap-x-4 gap-y-1.5 text-[10px]">
							<div className="text-muted-foreground">当前角色：</div>
							<div className="font-medium truncate">{activeCharacterNames.join("、") || "N/A"}</div>
							<div className="text-muted-foreground">场景背景：</div>
							<div className="font-medium truncate">{activeSceneName || "N/A"}</div>
							<div className="text-muted-foreground">机位构图：</div>
							<div className="font-medium">{videoLensLabels[activeShot.lens]}</div>
						</div>
					</div>
				</CardContent>
			</Card>

			<Dialog open={isCharacterDialogOpen} onOpenChange={setIsCharacterDialogOpen}>
				<DialogContent className="sm:max-w-[620px] border-border/40 backdrop-blur-2xl">
					<DialogHeader>
						<DialogTitle>选择角色</DialogTitle>
						<DialogDescription>可同时选择多个角色，用于同一镜头的多人物呈现。</DialogDescription>
					</DialogHeader>
					<div className="grid grid-cols-2 gap-3 py-2">
						{characters.map((char) => {
							const selected = pendingCharacterNos.includes(char.assetNo)
							return (
								<button
									key={char.assetNo}
									type="button"
									onClick={() => togglePendingCharacter(char.assetNo)}
									className={cn(
										"relative rounded-xl border text-left overflow-hidden transition-all group",
										selected ? "border-primary ring-2 ring-primary/20" : "border-border/40 hover:border-primary/50"
									)}
								>
									<img src={resolveVideoFileUrl(char.coverImageUrl)} alt={char.name} className="h-32 w-full object-cover" />
									<div className="absolute inset-0 bg-gradient-to-t from-black/70 via-transparent to-transparent" />
									<div className="absolute bottom-2 left-2 right-2 text-xs text-white font-semibold truncate">
										{char.name}
									</div>
									{selected && (
										<div className="absolute top-2 right-2 size-6 rounded-full bg-primary text-white flex items-center justify-center shadow">
											<Check className="size-4" />
										</div>
									)}
								</button>
							)
						})}
					</div>
					<DialogFooter className="gap-2 sm:gap-0">
						<Button variant="ghost" onClick={() => setIsCharacterDialogOpen(false)}>取消</Button>
						<Button
							onClick={() => {
								onShotUpdate({ characterNos: pendingCharacterNos })
								setIsCharacterDialogOpen(false)
							}}
						>
							确认选择
						</Button>
					</DialogFooter>
				</DialogContent>
			</Dialog>

			<Dialog open={isSceneDialogOpen} onOpenChange={setIsSceneDialogOpen}>
				<DialogContent className="sm:max-w-[620px] border-border/40 backdrop-blur-2xl">
					<DialogHeader>
						<DialogTitle>选择场景</DialogTitle>
						<DialogDescription>每个镜头只能关联一个场景。</DialogDescription>
					</DialogHeader>
					<div className="grid gap-3 py-2">
						{scenes.map((scene) => {
							const selected = pendingSceneNo === scene.assetNo
							return (
								<button
									key={scene.assetNo}
									type="button"
									onClick={() => setPendingSceneNo(scene.assetNo)}
									className={cn(
										"relative rounded-xl border text-left overflow-hidden transition-all group",
										selected ? "border-primary ring-2 ring-primary/20" : "border-border/40 hover:border-primary/50"
									)}
								>
									<img src={resolveVideoFileUrl(scene.coverImageUrl)} alt={scene.name} className="h-32 w-full object-cover" />
									<div className="absolute inset-0 bg-gradient-to-t from-black/70 via-transparent to-transparent" />
									<div className="absolute bottom-2 left-2 right-2 text-xs text-white font-semibold truncate">
										{scene.name}
									</div>
									{selected && (
										<div className="absolute top-2 right-2 size-6 rounded-full bg-primary text-white flex items-center justify-center shadow">
											<Check className="size-4" />
										</div>
									)}
								</button>
							)
						})}
					</div>
					<DialogFooter className="gap-2 sm:gap-0">
						<Button variant="ghost" onClick={() => setIsSceneDialogOpen(false)}>取消</Button>
						<Button
							onClick={() => {
								onShotUpdate({ sceneNo: pendingSceneNo })
								setIsSceneDialogOpen(false)
							}}
							disabled={!pendingSceneNo}
						>
							确认选择
						</Button>
					</DialogFooter>
				</DialogContent>
			</Dialog>
		</div>
	)
}
