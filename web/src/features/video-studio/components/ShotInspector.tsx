import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Textarea } from "@/components/ui/textarea"
import { cn } from "@/lib/utils"
import { Check, Edit3, FileText, Image as ImageIcon, Layers, Loader2, Plus, Settings2, Sparkles, Trash2 } from "lucide-react"
import { useState } from "react"
import { toast } from "sonner"
import { uploadTryOnFile } from "../../virtual-try-on/api/try-on"
import { deleteVideoCharacter, deleteVideoScene, resolveVideoFileUrl, saveVideoCharacter, saveVideoScene } from "../api/video"
import { videoLensOptions } from "../data/mock"
import type { VideoAsset, VideoProjectDetail, VideoShot } from "../types"

interface ShotInspectorProps {
	project: VideoProjectDetail
	activeShot: VideoShot | null
	characters: VideoAsset[]
	scenes: VideoAsset[]
	onProjectUpdate: (patch: Partial<VideoProjectDetail>) => void
	onShotUpdate: (patch: Partial<VideoShot>) => void
	onAssetUpdate?: () => void
}

export function ShotInspector({
	project,
	activeShot,
	characters,
	scenes,
	onProjectUpdate,
	onShotUpdate,
	onAssetUpdate,
}: ShotInspectorProps) {
	const [isCharacterDialogOpen, setIsCharacterDialogOpen] = useState(false)
	const [isSceneDialogOpen, setIsSceneDialogOpen] = useState(false)
	const [pendingCharacterNos, setPendingCharacterNos] = useState<string[]>([])
	const [pendingSceneNo, setPendingSceneNo] = useState<string>("")
	
	// Asset management state
	const [isAssetFormOpen, setIsAssetFormOpen] = useState(false)
	const [isSubmitting, setIsSubmitting] = useState(false)
	const [editingAsset, setEditingAsset] = useState<VideoAsset | null>(null)
	const [assetFormData, setAssetFormData] = useState({
		name: "",
		description: "",
		prompt: "",
		coverImage: ""
	})
	const [confirmDeleteData, setConfirmDeleteData] = useState<{ isOpen: boolean, assetNo: string, type: "character" | "scene" } | null>(null)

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
	const activeScene = scenes.find((scene) => scene.assetNo === activeShot.sceneNo)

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

	// Asset management functions
	const resetAssetForm = () => {
		setEditingAsset(null)
		setAssetFormData({ name: "", description: "", prompt: "", coverImage: "" })
	}

	const handleOpenAssetForm = (asset?: VideoAsset, type?: "character" | "scene") => {
		if (asset) {
			setEditingAsset(asset)
			setAssetFormData({
				name: asset.name,
				description: "",
				prompt: asset.prompt,
				coverImage: asset.coverImageUrl
			})
		} else {
			resetAssetForm()
		}
		setIsAssetFormOpen(true)
	}

	const handleFileUpload = async (e: React.ChangeEvent<HTMLInputElement>, type: "character" | "scene") => {
		const file = e.target.files?.[0]
		if (!file) return

		try {
			setIsSubmitting(true)
			const response = await uploadTryOnFile(file, type === "character" ? "model" : "garment")
			setAssetFormData(prev => ({ ...prev, coverImage: response.fileUrl }))
			toast.success("上传成功")
		} catch (error) {
			toast.error("上传失败")
		} finally {
			setIsSubmitting(false)
		}
	}

	const handleAssetSubmit = async (type: "character" | "scene") => {
		if (!assetFormData.name.trim()) {
			toast.error("请输入名称")
			return
		}

		try {
			setIsSubmitting(true)
			const commonPayload = {
				name: assetFormData.name,
				description: assetFormData.description,
				coverImage: assetFormData.coverImage,
				prompt: assetFormData.prompt,
				tags: []
			}

			if (type === "character") {
				await saveVideoCharacter({
					...commonPayload,
					projectNo: project.projectNo,
					characterNo: editingAsset?.assetNo
				})
			} else {
				await saveVideoScene({
					...commonPayload,
					projectNo: project.projectNo,
					sceneNo: editingAsset?.assetNo
				})
			}

			toast.success(editingAsset ? "更新成功" : "创建成功")
			setIsAssetFormOpen(false)
			resetAssetForm()
			onAssetUpdate?.()
		} catch (error) {
			toast.error("保存失败")
		} finally {
			setIsSubmitting(false)
		}
	}

	const handleAssetDelete = async (assetNo: string, type: "character" | "scene") => {
		try {
			setIsSubmitting(true)
			if (type === "character") {
				await deleteVideoCharacter(project.projectNo, assetNo)
			} else {
				await deleteVideoScene(project.projectNo, assetNo)
			}
			toast.success("已删除")
			setConfirmDeleteData(null)
			onAssetUpdate?.()
		} catch (error) {
			toast.error("删除失败")
		} finally {
			setIsSubmitting(false)
		}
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
								<Button type="button" variant="outline" onClick={openCharacterDialog}>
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
								<Button type="button" variant="outline" onClick={openSceneDialog}>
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

					{/* Summary removed */}
				</CardContent>
			</Card>

			<Dialog open={isCharacterDialogOpen} onOpenChange={setIsCharacterDialogOpen}>
				<DialogContent className="sm:max-w-[720px] max-h-[80vh] border-border/40 backdrop-blur-2xl flex flex-col">
					<DialogHeader>
						<DialogTitle>选择角色</DialogTitle>
						<DialogDescription>可同时选择多个角色，用于同一镜头的多人物呈现。</DialogDescription>
					</DialogHeader>
					<div className="flex-1 overflow-y-auto py-2">
						<div className="mb-3">
							<Button
								variant="ghost"
								size="sm"
								className="w-full h-9 border border-dashed border-primary/20 bg-primary/5 hover:bg-primary/10 text-primary text-xs gap-2"
								onClick={() => {
									resetAssetForm()
									setIsAssetFormOpen(true)
								}}
							>
								<Plus className="size-4" />
								新增角色
							</Button>
						</div>
						<div className="grid grid-cols-3 gap-3">
							{characters.map((char) => {
								const selected = pendingCharacterNos.includes(char.assetNo)
								return (
									<div key={char.assetNo} className="relative">
										<button
											type="button"
											onClick={() => togglePendingCharacter(char.assetNo)}
											className={cn(
												"relative rounded-xl border text-left overflow-hidden transition-all group w-full",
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
										<div className="absolute top-2 left-2 flex gap-1 opacity-0 hover:opacity-100 transition-opacity z-10">
											<Button
												size="icon"
												variant="secondary"
												className="size-6 bg-black/60 hover:bg-primary text-white border-none backdrop-blur-md rounded-md"
												onClick={(e) => { 
													e.stopPropagation()
													handleOpenAssetForm(char, "character")
												}}
											>
												<Edit3 className="size-3" />
											</Button>
											<Button
												size="icon"
												variant="secondary"
												className="size-6 bg-black/60 hover:bg-destructive text-white border-none backdrop-blur-md rounded-md"
												onClick={(e) => { 
													e.stopPropagation()
													setConfirmDeleteData({ isOpen: true, assetNo: char.assetNo, type: "character" })
												}}
											>
												<Trash2 className="size-3" />
											</Button>
										</div>
									</div>
								)
							})}
						</div>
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
				<DialogContent className="sm:max-w-[720px] max-h-[80vh] border-border/40 backdrop-blur-2xl flex flex-col">
					<DialogHeader>
						<DialogTitle>选择场景</DialogTitle>
						<DialogDescription>每个镜头只能关联一个场景。</DialogDescription>
					</DialogHeader>
					<div className="flex-1 overflow-y-auto py-2">
						<div className="mb-3">
							<Button
								variant="ghost"
								size="sm"
								className="w-full h-9 border border-dashed border-primary/20 bg-primary/5 hover:bg-primary/10 text-primary text-xs gap-2"
								onClick={() => {
									resetAssetForm()
									setIsAssetFormOpen(true)
								}}
							>
								<Plus className="size-4" />
								新增场景
							</Button>
						</div>
						<div className="grid grid-cols-2 gap-3">
							{scenes.map((scene) => {
								const selected = pendingSceneNo === scene.assetNo
								return (
									<div key={scene.assetNo} className="relative">
										<button
											type="button"
											onClick={() => setPendingSceneNo(scene.assetNo)}
											className={cn(
												"relative rounded-xl border text-left overflow-hidden transition-all group w-full",
												selected ? "border-primary ring-2 ring-primary/20" : "border-border/40 hover:border-primary/50"
											)}
										>
											<img src={resolveVideoFileUrl(scene.coverImageUrl)} alt={scene.name} className="h-28 w-full object-cover" />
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
										<div className="absolute top-2 left-2 flex gap-1 opacity-0 hover:opacity-100 transition-opacity z-10">
											<Button
												size="icon"
												variant="secondary"
												className="size-6 bg-black/60 hover:bg-primary text-white border-none backdrop-blur-md rounded-md"
												onClick={(e) => { 
													e.stopPropagation()
													handleOpenAssetForm(scene, "scene")
												}}
											>
												<Edit3 className="size-3" />
											</Button>
											<Button
												size="icon"
												variant="secondary"
												className="size-6 bg-black/60 hover:bg-destructive text-white border-none backdrop-blur-md rounded-md"
												onClick={(e) => { 
													e.stopPropagation()
													setConfirmDeleteData({ isOpen: true, assetNo: scene.assetNo, type: "scene" })
												}}
											>
												<Trash2 className="size-3" />
											</Button>
										</div>
									</div>
								)
							})}
						</div>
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

			{/* Asset Creation/Edit Dialog */}
			<Dialog open={isAssetFormOpen} onOpenChange={setIsAssetFormOpen}>
				<DialogContent className="sm:max-w-[500px] border-border/40 backdrop-blur-2xl">
					<DialogHeader>
						<DialogTitle className="flex items-center gap-2">
							<Sparkles className="size-5 text-primary" />
							{editingAsset ? "编辑" : "新增"}{isCharacterDialogOpen ? "角色" : "场景"}
						</DialogTitle>
						<DialogDescription>
							配置您的 AI 素材参数，系统将以此为基础生成画面。
						</DialogDescription>
					</DialogHeader>
					<div className="grid gap-5 py-4">
						<div className="grid gap-2">
							<Label htmlFor="asset-name" className="text-xs font-bold text-muted-foreground uppercase tracking-wider">名称</Label>
							<Input
								id="asset-name"
								placeholder="例如：时尚超模、都市赛博街道"
								value={assetFormData.name}
								onChange={(e) => setAssetFormData({ ...assetFormData, name: e.target.value })}
								className="bg-muted/20 border border-border/40 focus-visible:ring-primary/20 h-10"
							/>
						</div>
						<div className="grid gap-2">
							<Label className="text-xs font-bold text-muted-foreground uppercase tracking-wider">素材图片</Label>
							<div
								className={cn(
									"relative aspect-video rounded-2xl border border-dashed flex flex-col items-center justify-center cursor-pointer transition-all overflow-hidden",
									assetFormData.coverImage ? "border-solid border-primary/40 bg-muted/20" : "border-border/60 hover:border-primary/40 hover:bg-primary/5"
								)}
								onClick={() => document.getElementById("asset-upload-input")?.click()}
							>
								{assetFormData.coverImage ? (
									<>
										<img
											src={resolveVideoFileUrl(assetFormData.coverImage)}
											alt="Preview"
											className="w-full h-full object-cover"
										/>
										<div className="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 hover:opacity-100 transition-opacity">
											<div className="bg-white/90 text-black px-3 py-1.5 rounded-full text-xs font-bold flex items-center gap-1.5 shadow-sm">
												<ImageIcon className="size-3.5" />
												更换图片
											</div>
										</div>
									</>
								) : (
									<div className="flex flex-col items-center gap-2 text-muted-foreground">
										<div className="p-3 rounded-full bg-muted/50 border border-border/40">
											{isSubmitting ? <Loader2 className="size-5 animate-spin" /> : <Plus className="size-5" />}
										</div>
										<p className="text-xs font-medium">点击上传图片</p>
									</div>
								)}
								<input
									id="asset-upload-input"
									type="file"
									accept="image/*"
									className="hidden"
									onChange={(e) => handleFileUpload(e, isCharacterDialogOpen ? "character" : "scene")}
									disabled={isSubmitting}
								/>
							</div>
						</div>
						<div className="grid gap-2">
							<Label htmlFor="asset-prompt" className="text-xs font-bold text-muted-foreground uppercase tracking-wider">AI 提示词 (Prompt)</Label>
							<Textarea
								id="asset-prompt"
								placeholder="详细描述这个素材的视觉特征..."
								value={assetFormData.prompt}
								onChange={(e) => setAssetFormData({ ...assetFormData, prompt: e.target.value })}
								className="bg-muted/20 border border-border/40 focus-visible:ring-primary/20 min-h-[120px] resize-none"
							/>
							<p className="text-[10px] text-muted-foreground italic">提示：详细的提示词有助于提高 AI 生成的准确度。</p>
						</div>
					</div>
					<DialogFooter className="gap-2 sm:gap-0">
						<Button variant="ghost" onClick={() => setIsAssetFormOpen(false)} disabled={isSubmitting}>取消</Button>
						<Button 
							onClick={() => handleAssetSubmit(isCharacterDialogOpen ? "character" : "scene")} 
							disabled={isSubmitting} 
							className="gap-2 px-6 shadow-sm"
						>
							{isSubmitting && <Loader2 className="size-4 animate-spin" />}
							完成保存
						</Button>
					</DialogFooter>
				</DialogContent>
			</Dialog>

			{/* Deletion Confirmation Dialog */}
			<Dialog open={!!confirmDeleteData?.isOpen} onOpenChange={(open) => !open && setConfirmDeleteData(null)}>
				<DialogContent className="sm:max-w-[400px] border-border/40 backdrop-blur-2xl">
					<DialogHeader>
						<DialogTitle className="flex items-center gap-2">
							<Trash2 className="size-5 text-destructive" />
							确认删除
						</DialogTitle>
						<DialogDescription>
							确定要删除这个{confirmDeleteData?.type === "character" ? "角色" : "场景"}吗？此操作不可撤销。
						</DialogDescription>
					</DialogHeader>
					<DialogFooter className="gap-2 sm:gap-0 mt-4">
						<Button variant="ghost" onClick={() => setConfirmDeleteData(null)} disabled={isSubmitting}>取消</Button>
						<Button
							variant="destructive"
							onClick={() => confirmDeleteData && handleAssetDelete(confirmDeleteData.assetNo, confirmDeleteData.type)}
							disabled={isSubmitting}
							className="gap-2 shadow-sm"
						>
							{isSubmitting && <Loader2 className="size-4 animate-spin" />}
							确定删除
						</Button>
					</DialogFooter>
				</DialogContent>
			</Dialog>
		</div>
	)
}
