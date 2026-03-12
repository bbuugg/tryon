import { Plus, Check, Loader2, Edit3, Trash2, Image as ImageIcon, Sparkles } from "lucide-react"
import { useState } from "react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Card, CardHeader, CardTitle } from "@/components/ui/card"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { cn } from "@/lib/utils"
import { resolveVideoFileUrl, saveVideoCharacter, deleteVideoCharacter, saveVideoScene, deleteVideoScene } from "../api/video"
import { uploadTryOnFile } from "../../virtual-try-on/api/try-on"
import type { VideoAsset } from "../types"

interface AssetLibraryProps {
	projectNo: string
	characters: VideoAsset[]
	scenes: VideoAsset[]
	activeCharacterNo?: string
	activeSceneNo?: string
	onAssetSelect: (type: "character" | "scene", assetNo: string) => void
	onAssetUpdate?: () => void
	isBootstrapping?: boolean
}

export function AssetLibrary({ 
	projectNo,
	characters, 
	scenes, 
	activeCharacterNo, 
	activeSceneNo, 
	onAssetSelect,
	onAssetUpdate,
	isBootstrapping 
}: AssetLibraryProps) {
	const [activeTab, setActiveTab] = useState<"character" | "scene">("character")
	
	// Form state
	const [isDialogOpen, setIsDialogOpen] = useState(false)
	const [isSubmitting, setIsSubmitting] = useState(false)
	const [editingAsset, setEditingAsset] = useState<VideoAsset | null>(null)
	const [formData, setFormData] = useState({
		name: "",
		description: "",
		prompt: "",
		coverImage: ""
	})
	const [confirmDeleteData, setConfirmDeleteData] = useState<{ isOpen: boolean, assetNo: string } | null>(null)

	const resetForm = () => {
		setEditingAsset(null)
		setFormData({ name: "", description: "", prompt: "", coverImage: "" })
	}

	const handleOpenDialog = (asset?: VideoAsset) => {
		if (asset) {
			setEditingAsset(asset)
			setFormData({
				name: asset.name,
				description: "", 
				prompt: asset.prompt,
				coverImage: asset.coverImageUrl
			})
		} else {
			resetForm()
		}
		setIsDialogOpen(true)
	}

	const handleFileUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
		const file = e.target.files?.[0]
		if (!file) return

		try {
			setIsSubmitting(true)
			const response = await uploadTryOnFile(file, activeTab === "character" ? "model" : "garment")
			setFormData(prev => ({ ...prev, coverImage: response.fileUrl }))
			toast.success("上传成功")
		} catch (error) {
			toast.error("上传失败")
		} finally {
			setIsSubmitting(false)
		}
	}

	const handleSubmit = async () => {
		if (!formData.name.trim()) {
			toast.error("请输入名称")
			return
		}

		try {
			setIsSubmitting(true)
			const commonPayload = {
				name: formData.name,
				description: formData.description,
				coverImage: formData.coverImage,
				prompt: formData.prompt,
				tags: []
			}

			if (activeTab === "character") {
				await saveVideoCharacter({
					...commonPayload,
					projectNo,
					characterNo: editingAsset?.assetNo
				})
			} else {
				await saveVideoScene({
					...commonPayload,
					projectNo,
					sceneNo: editingAsset?.assetNo
				})
			}

			toast.success(editingAsset ? "更新成功" : "创建成功")
			setIsDialogOpen(false)
			onAssetUpdate?.()
		} catch (error) {
			toast.error("保存失败")
		} finally {
			setIsSubmitting(false)
		}
	}

	const handleDelete = async (assetNo: string) => {
		try {
			setIsSubmitting(true)
			if (activeTab === "character") {
				await deleteVideoCharacter(projectNo, assetNo)
			} else {
				await deleteVideoScene(projectNo, assetNo)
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
		<Card className="h-full border-border/40 bg-card/40 backdrop-blur-xl shadow-lg rounded-2xl overflow-hidden flex flex-col">
			<CardHeader className="p-4 pb-0">
				<div className="flex items-center justify-between">
					<CardTitle className="text-sm font-bold flex items-center gap-2">
						<Plus className="size-4 text-primary" />
						创意素材
					</CardTitle>
					{isBootstrapping && <Loader2 className="size-3 animate-spin text-muted-foreground" />}
				</div>
			</CardHeader>
			
			<Tabs defaultValue="character" className="flex-1 flex flex-col mt-2" onValueChange={(v) => setActiveTab(v as any)}>
				<div className="px-4">
					<TabsList className="w-full bg-muted/30 p-1 rounded-xl">
						<TabsTrigger value="character" className="flex-1 rounded-lg text-xs">角色</TabsTrigger>
						<TabsTrigger value="scene" className="flex-1 rounded-lg text-xs">场景</TabsTrigger>
					</TabsList>
					
					<Button 
						variant="ghost" 
						size="sm" 
						className="w-full mt-3 h-8 border border-dashed border-primary/20 bg-primary/5 hover:bg-primary/10 text-primary text-[10px] gap-1.5"
						onClick={() => handleOpenDialog()}
					>
						<Plus className="size-3" />
						新增{activeTab === "character" ? "角色" : "场景"}
					</Button>
				</div>

				<TabsContent value="character" className="flex-1 overflow-y-auto mt-4 px-4 pb-4 custom-scrollbar">
					<div className="grid grid-cols-2 gap-3">
						{characters.map((char) => (
							<div 
								key={char.assetNo}
								className={cn(
									"group relative aspect-[3/4] rounded-xl overflow-hidden cursor-pointer border-2 transition-all",
									activeCharacterNo === char.assetNo ? "border-primary ring-2 ring-primary/20" : "border-transparent hover:border-primary/40"
								)}
								onClick={() => onAssetSelect("character", char.assetNo)}
							>
								<img 
									src={resolveVideoFileUrl(char.coverImageUrl)} 
									alt={char.name}
									className="w-full h-full object-cover"
								/>
								<div className="absolute inset-0 bg-gradient-to-t from-black/80 via-transparent to-transparent" />
								<div className="absolute bottom-0 left-0 right-0 p-2">
									<p className="text-[10px] font-bold text-white truncate">{char.name}</p>
								</div>
								
								{activeCharacterNo === char.assetNo && (
									<div className="absolute top-1 right-1 bg-primary text-white p-0.5 rounded-full shadow-lg scale-90">
										<Check className="size-3" strokeWidth={3} />
									</div>
								)}

								<div className="absolute top-1 left-1 flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
									<Button 
										size="icon" 
										variant="secondary" 
										className="size-6 bg-black/60 hover:bg-primary text-white border-none backdrop-blur-md rounded-md"
										onClick={(e) => { e.stopPropagation(); handleOpenDialog(char); }}
									>
										<Edit3 className="size-3" />
									</Button>
									<Button 
										size="icon" 
										variant="secondary" 
										className="size-6 bg-black/60 hover:bg-destructive text-white border-none backdrop-blur-md rounded-md"
										onClick={(e) => { e.stopPropagation(); setConfirmDeleteData({ isOpen: true, assetNo: char.assetNo }); }}
									>
										<Trash2 className="size-3" />
									</Button>
								</div>
							</div>
						))}
					</div>
				</TabsContent>

				<TabsContent value="scene" className="flex-1 overflow-y-auto mt-4 px-4 pb-4 custom-scrollbar">
					<div className="grid grid-cols-1 gap-3">
						{scenes.map((scene) => (
							<div 
								key={scene.assetNo}
								className={cn(
									"group relative aspect-video rounded-xl overflow-hidden cursor-pointer border-2 transition-all",
									activeSceneNo === scene.assetNo ? "border-primary ring-2 ring-primary/20" : "border-transparent hover:border-primary/40"
								)}
								onClick={() => onAssetSelect("scene", scene.assetNo)}
							>
								<img 
									src={resolveVideoFileUrl(scene.coverImageUrl)} 
									alt={scene.name}
									className="w-full h-full object-cover"
								/>
								<div className="absolute inset-0 bg-gradient-to-t from-black/60 via-transparent to-transparent" />
								<div className="absolute bottom-0 left-0 right-0 p-2 flex items-center justify-between">
									<p className="text-[10px] font-bold text-white truncate">{scene.name}</p>
								</div>

								{activeSceneNo === scene.assetNo && (
									<div className="absolute top-2 right-2 bg-primary text-white p-0.5 rounded-full shadow-lg">
										<Check className="size-3" strokeWidth={3} />
									</div>
								)}

								<div className="absolute top-2 left-2 flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
									<Button 
										size="icon" 
										variant="secondary" 
										className="size-7 bg-black/60 hover:bg-primary text-white border-none backdrop-blur-md rounded-md"
										onClick={(e) => { e.stopPropagation(); handleOpenDialog(scene); }}
									>
										<Edit3 className="size-3.5" />
									</Button>
									<Button 
										size="icon" 
										variant="secondary" 
										className="size-7 bg-black/60 hover:bg-destructive text-white border-none backdrop-blur-md rounded-md"
										onClick={(e) => { e.stopPropagation(); setConfirmDeleteData({ isOpen: true, assetNo: scene.assetNo }); }}
									>
										<Trash2 className="size-3.5" />
									</Button>
								</div>
							</div>
						))}
					</div>
				</TabsContent>
			</Tabs>

			{/* Asset Creation/Edit Dialog */}
			<Dialog open={isDialogOpen} onOpenChange={setIsDialogOpen}>
				<DialogContent className="sm:max-w-[500px] border-border/40 backdrop-blur-2xl">
					<DialogHeader>
						<DialogTitle className="flex items-center gap-2">
							<Sparkles className="size-5 text-primary" />
							{editingAsset ? "编辑" : "新增"}{activeTab === "character" ? "角色" : "场景"}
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
								value={formData.name}
								onChange={(e) => setFormData({ ...formData, name: e.target.value })}
								className="bg-muted/30 border-none focus-visible:ring-primary/20 h-10"
							/>
						</div>
						<div className="grid gap-2">
							<Label className="text-xs font-bold text-muted-foreground uppercase tracking-wider">素材图片</Label>
							<div 
								className={cn(
									"relative aspect-video rounded-2xl border border-dashed flex flex-col items-center justify-center cursor-pointer transition-all overflow-hidden",
									formData.coverImage ? "border-solid border-primary/40 bg-muted/20" : "border-border/60 hover:border-primary/40 hover:bg-primary/5"
								)}
								onClick={() => document.getElementById("asset-upload")?.click()}
							>
								{formData.coverImage ? (
									<>
										<img 
											src={resolveVideoFileUrl(formData.coverImage)} 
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
									id="asset-upload" 
									type="file" 
									accept="image/*" 
									className="hidden" 
									onChange={handleFileUpload}
									disabled={isSubmitting}
								/>
							</div>
						</div>
						<div className="grid gap-2">
							<Label htmlFor="asset-prompt" className="text-xs font-bold text-muted-foreground uppercase tracking-wider">AI 提示词 (Prompt)</Label>
							<Textarea
								id="asset-prompt"
								placeholder="详细描述这个素材的视觉特征..."
								value={formData.prompt}
								onChange={(e) => setFormData({ ...formData, prompt: e.target.value })}
								className="bg-muted/30 border-none focus-visible:ring-primary/20 min-h-[120px] resize-none"
							/>
							<p className="text-[10px] text-muted-foreground italic">提示：详细的提示词有助于提高 AI 生成的准确度。</p>
						</div>
					</div>
					<DialogFooter className="gap-2 sm:gap-0">
						<Button variant="ghost" onClick={() => setIsDialogOpen(false)} disabled={isSubmitting}>取消</Button>
						<Button onClick={handleSubmit} disabled={isSubmitting} className="gap-2 px-6 shadow-sm">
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
							确定要删除这个{activeTab === "character" ? "角色" : "场景"}吗？此操作不可撤销。
						</DialogDescription>
					</DialogHeader>
					<DialogFooter className="gap-2 sm:gap-0 mt-4">
						<Button variant="ghost" onClick={() => setConfirmDeleteData(null)} disabled={isSubmitting}>取消</Button>
						<Button 
							variant="destructive" 
							onClick={() => confirmDeleteData && handleDelete(confirmDeleteData.assetNo)} 
							disabled={isSubmitting}
							className="gap-2 shadow-sm"
						>
							{isSubmitting && <Loader2 className="size-4 animate-spin" />}
							确定删除
						</Button>
					</DialogFooter>
				</DialogContent>
			</Dialog>
		</Card>
	)
}
