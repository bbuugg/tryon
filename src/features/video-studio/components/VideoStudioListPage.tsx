import { useEffect, useState } from "react"
import { useNavigate } from "react-router"
import { Plus, Trash2, Clapperboard, Users, Image as ImageIcon, ChevronRight, Loader2 } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Card, CardDescription, CardHeader, CardTitle, CardFooter } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { listVideoProjects, deleteVideoProject, listVideoCharacters, listVideoScenes, resolveVideoFileUrl, createVideoProject } from "../api/video"
import type { VideoProjectDetail, VideoAsset } from "../types"

export function VideoStudioListPage() {
	const navigate = useNavigate()
	const [projects, setProjects] = useState<VideoProjectDetail[]>([])
	const [characters, setCharacters] = useState<VideoAsset[]>([])
	const [scenes, setScenes] = useState<VideoAsset[]>([])
	const [isLoading, setIsLoading] = useState(true)
	
	// New project form state
	const [isCreateDialogOpen, setIsCreateDialogOpen] = useState(false)
	const [isCreating, setIsCreating] = useState(false)
	const [newProject, setNewProject] = useState({
		name: "",
		description: "",
		aspectRatio: "16:9" as const
	})

	const fetchData = async () => {
		try {
			setIsLoading(true)
			const [projList, charList, sceneList] = await Promise.all([
				listVideoProjects(),
				listVideoCharacters(),
				listVideoScenes()
			])
			setProjects(projList)
			setCharacters(charList)
			setScenes(sceneList)
		} catch (error) {
			console.error("Failed to fetch studio data", error)
			toast.error("加载数据失败")
		} finally {
			setIsLoading(false)
		}
	}

	useEffect(() => {
		fetchData()
	}, [])

	const handleCreateProject = async () => {
		if (!newProject.name.trim()) {
			toast.error("请输入项目名称")
			return
		}

		try {
			setIsCreating(true)
			const created = await createVideoProject({
				name: newProject.name,
				description: newProject.description,
				aspectRatio: newProject.aspectRatio,
				shots: [] // Initially empty
			})
			toast.success("项目创建成功")
			setIsCreateDialogOpen(false)
			navigate(`/studio/${created.projectNo}`)
		} catch (error) {
			console.error("Failed to create project", error)
			toast.error("创建项目失败")
		} finally {
			setIsCreating(false)
		}
	}

	const handleDeleteProject = async (projectNo: string) => {
		if (!confirm("确定要删除这个项目吗？所有镜头数据都将被清除。")) return
		try {
			await deleteVideoProject(projectNo)
			toast.success("项目已删除")
			setProjects(projects.filter(p => p.projectNo !== projectNo))
		} catch (error) {
			toast.error("删除失败")
		}
	}

	return (
		<div className="space-y-8 animate-in fade-in duration-500">
			<div className="flex items-center justify-between">
				<div>
					<h1 className="text-3xl font-bold tracking-tight">视频大师工作台</h1>
					<p className="text-muted-foreground mt-1">管理您的 AI 视频项目与创意素材。</p>
				</div>
				<Dialog open={isCreateDialogOpen} onOpenChange={setIsCreateDialogOpen}>
					<DialogTrigger asChild>
						<Button className="gap-2 shadow-sm">
							<Plus className="size-4" />
							创建新项目
						</Button>
					</DialogTrigger>
					<DialogContent className="sm:max-w-[425px]">
						<DialogHeader>
							<DialogTitle>创建 AI 视频项目</DialogTitle>
							<DialogDescription>
								为您的新创意设定一个起点。
							</DialogDescription>
						</DialogHeader>
						<div className="grid gap-4 py-4">
							<div className="grid gap-2">
								<Label htmlFor="name">项目名称</Label>
								<Input
									id="name"
									placeholder="例如：夏日海滩时尚秀"
									value={newProject.name}
									onChange={(e) => setNewProject({ ...newProject, name: e.target.value })}
								/>
							</div>
							<div className="grid gap-2">
								<Label htmlFor="description">项目描述 (可选)</Label>
								<Textarea
									id="description"
									placeholder="简单描述一下这个视频的内容..."
									value={newProject.description}
									onChange={(e) => setNewProject({ ...newProject, description: e.target.value })}
								/>
							</div>
							<div className="grid gap-2">
								<Label htmlFor="ratio">画幅比例</Label>
								<Select 
									value={newProject.aspectRatio} 
									onValueChange={(v: any) => setNewProject({ ...newProject, aspectRatio: v })}
								>
									<SelectTrigger id="ratio">
										<SelectValue placeholder="选择比例" />
									</SelectTrigger>
									<SelectContent>
										<SelectItem value="16:9">16:9 (横屏/电视)</SelectItem>
										<SelectItem value="9:16">9:16 (竖屏/抖音)</SelectItem>
										<SelectItem value="1:1">1:1 (正方形/Instagram)</SelectItem>
									</SelectContent>
								</Select>
							</div>
						</div>
						<DialogFooter>
							<Button variant="outline" onClick={() => setIsCreateDialogOpen(false)} disabled={isCreating}>取消</Button>
							<Button onClick={handleCreateProject} disabled={isCreating} className="gap-2 shadow-sm">
								{isCreating && <Loader2 className="size-4 animate-spin" />}
								创建并进入工作台
							</Button>
						</DialogFooter>
					</DialogContent>
				</Dialog>
			</div>

			<Tabs defaultValue="projects" className="space-y-6">
				<TabsList className="bg-muted/50 p-1 border border-border/40">
					<TabsTrigger value="projects" className="gap-2">
						<Clapperboard className="size-4" />
						我的项目
					</TabsTrigger>
					<TabsTrigger value="assets" className="gap-2">
						<Users className="size-4" />
						创意素材库
					</TabsTrigger>
				</TabsList>

				<TabsContent value="projects" className="space-y-6">
					{projects.length === 0 && !isLoading ? (
						<div className="flex flex-col items-center justify-center py-20 border border-dashed rounded-3xl bg-muted/5">
							<div className="p-4 rounded-full bg-primary/5 text-primary mb-4">
								<Clapperboard className="size-10" />
							</div>
							<h3 className="text-lg font-medium text-foreground">暂无视频项目</h3>
							<p className="text-sm text-muted-foreground mt-1">开启您的第一个 AI 视频创作之旅吧。</p>
							<Button variant="outline" className="mt-6 rounded-2xl px-8 h-10 font-bold" onClick={() => setIsCreateDialogOpen(true)}>
								立即创建
							</Button>
						</div>
					) : (
						<div className="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
							{projects.map((proj) => (
								<Card key={proj.projectNo} className="group overflow-hidden border-border/40 hover:border-primary/40 hover:shadow-xl hover:shadow-primary/5 transition-all duration-300">
									<div className="relative aspect-video overflow-hidden bg-muted">
										{proj.coverImageUrl ? (
											<img 
												src={resolveVideoFileUrl(proj.coverImageUrl)} 
												alt={proj.name} 
												className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-110" 
											/>
										) : (
											<div className="w-full h-full flex items-center justify-center text-muted-foreground/20">
												<Clapperboard className="size-12" />
											</div>
										)}
										<div className="absolute inset-0 bg-gradient-to-t from-black/80 via-transparent to-transparent opacity-60 group-hover:opacity-100 transition-opacity" />
										<div className="absolute bottom-3 left-3 flex gap-2">
											<Badge className="bg-primary/90 hover:bg-primary backdrop-blur-md border-none">{proj.aspectRatio}</Badge>
											<Badge variant="outline" className="bg-black/50 text-white border-white/20 backdrop-blur-md">
												{(proj.totalDurationMs / 1000).toFixed(1)}s
											</Badge>
										</div>
									</div>
									<CardHeader className="pb-2">
										<CardTitle className="text-lg group-hover:text-primary transition-colors truncate">{proj.name}</CardTitle>
										<CardDescription className="line-clamp-1">{proj.description || "暂无描述"}</CardDescription>
									</CardHeader>
									<CardFooter className="pt-2 flex gap-2">
										<Button size="sm" className="flex-1 gap-2" onClick={() => navigate(`/studio/${proj.projectNo}`)}>
											进入工作台
											<ChevronRight className="size-3" />
										</Button>
										<Button 
											size="icon" 
											variant="secondary" 
											className="size-8"
											onClick={(e) => {
												e.stopPropagation()
												handleDeleteProject(proj.projectNo)
											}}
										>
											<Trash2 className="size-3.5 text-destructive" />
										</Button>
									</CardFooter>
								</Card>
							))}
						</div>
					)}
				</TabsContent>

				<TabsContent value="assets" className="space-y-6">
					<div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
						{/* Characters section */}
						<section className="space-y-4">
							<div className="flex items-center justify-between pb-2 border-b border-border/40">
								<h2 className="text-xl font-bold flex items-center gap-2">
									<Users className="size-5 text-primary" />
									角色库
								</h2>
							</div>
							<div className="grid gap-4 sm:grid-cols-2">
								{characters.map(char => (
									<Card key={char.assetNo} className="overflow-hidden border-border/30 bg-muted/5 group">
										<div className="aspect-square relative overflow-hidden">
											<img 
												src={resolveVideoFileUrl(char.coverImageUrl)} 
												alt={char.name} 
												className="w-full h-full object-cover transition-transform group-hover:scale-105" 
											/>
										</div>
										<CardHeader className="p-3">
											<CardTitle className="text-sm font-bold">{char.name}</CardTitle>
											<CardDescription className="text-[10px] line-clamp-1">{char.prompt}</CardDescription>
										</CardHeader>
									</Card>
								))}
							</div>
						</section>

						{/* Scenes section */}
						<section className="space-y-4">
							<div className="flex items-center justify-between pb-2 border-b border-border/40">
								<h2 className="text-xl font-bold flex items-center gap-2">
									<ImageIcon className="size-5 text-primary" />
									场景库
								</h2>
							</div>
							<div className="grid gap-4 sm:grid-cols-2">
								{scenes.map(scene => (
									<Card key={scene.assetNo} className="overflow-hidden border-border/30 bg-muted/5 group">
										<div className="aspect-video relative overflow-hidden">
											<img 
												src={resolveVideoFileUrl(scene.coverImageUrl)} 
												alt={scene.name} 
												className="w-full h-full object-cover transition-transform group-hover:scale-105" 
											/>
										</div>
										<CardHeader className="p-3">
											<CardTitle className="text-sm font-bold">{scene.name}</CardTitle>
											<CardDescription className="text-[10px] line-clamp-1">{scene.prompt}</CardDescription>
										</CardHeader>
									</Card>
								))}
							</div>
						</section>
					</div>
				</TabsContent>
			</Tabs>
		</div>
	)
}
