import { useEffect, useState } from "react"
import { useNavigate } from "react-router"
import { Plus, Trash2, Clapperboard, ChevronRight, Loader2 } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Card, CardDescription, CardHeader, CardTitle, CardFooter } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { listVideoProjects, deleteVideoProject, resolveVideoFileUrl, createVideoProject } from "../api/video"
import type { VideoProjectDetail } from "../types"
import { useSessionStore } from "@/features/auth/store/session-store"

export function VideoStudioListPage() {
	const navigate = useNavigate()
	const { isLoggedIn, isDisabled } = useSessionStore()
	const [projects, setProjects] = useState<VideoProjectDetail[]>([])
	const [isLoading, setIsLoading] = useState(true)
	
	// New project form state
	const [isCreateDialogOpen, setIsCreateDialogOpen] = useState(false)
	const [isCreating, setIsCreating] = useState(false)
	const [newProject, setNewProject] = useState<{ name: string, aspectRatio: "16:9" | "9:16" | "1:1" }>({
		name: "",
		aspectRatio: "16:9"
	})
	const [confirmDeleteData, setConfirmDeleteData] = useState<{ isOpen: boolean, projectNo: string } | null>(null)

	const fetchData = async () => {
		if (!isLoggedIn || isDisabled) {
			setProjects([])
			setIsLoading(false)
			return
		}
		try {
			setIsLoading(true)
			const projList = await listVideoProjects()
			setProjects(projList)
		} catch (error) {
			console.error("Failed to fetch studio data", error)
			toast.error("加载数据失败")
		} finally {
			setIsLoading(false)
		}
	}

	useEffect(() => {
		fetchData()
	}, [isLoggedIn, isDisabled])

	const handleCreateProject = async () => {
		if (!isLoggedIn || isDisabled) {
			toast.error("请先登录后再创建项目")
			return
		}
		if (!newProject.name.trim()) {
			toast.error("请输入项目名称")
			return
		}

		try {
			setIsCreating(true)
			const created = await createVideoProject(newProject.name, newProject.aspectRatio)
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
		try {
			setIsLoading(true)
			await deleteVideoProject(projectNo)
			toast.success("项目已删除")
			setProjects(projects.filter(p => p.projectNo !== projectNo))
			setConfirmDeleteData(null)
		} catch {
			toast.error("删除失败")
		} finally {
			setIsLoading(false)
		}
	}

	return (
		<div className="space-y-8 animate-in fade-in duration-500">
			<div className="flex items-center justify-between">
				<div>
					<h1 className="text-3xl font-bold tracking-tight">视频大师工作台</h1>
					<p className="text-muted-foreground mt-1">管理您的 AI 视频项目。</p>
				</div>
				<Dialog open={isCreateDialogOpen} onOpenChange={setIsCreateDialogOpen}>
					<DialogTrigger asChild>
						<Button disabled={!isLoggedIn || isDisabled}>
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
								<Label htmlFor="name" className="text-xs font-bold text-muted-foreground uppercase tracking-wider">项目名称</Label>
								<Input
									id="name"
									placeholder="例如：夏日海滩时尚秀"
									value={newProject.name}
									onChange={(e) => setNewProject({ ...newProject, name: e.target.value })}
									className="bg-muted/30 border-none focus-visible:ring-primary/20 h-10"
								/>
							</div>
							<div className="grid gap-2">
								<Label htmlFor="ratio" className="text-xs font-bold text-muted-foreground uppercase tracking-wider">画幅比例</Label>
								<Select 
									value={newProject.aspectRatio} 
									onValueChange={(v) => setNewProject({ ...newProject, aspectRatio: v as "16:9" | "9:16" | "1:1" })}
								>
									<SelectTrigger id="ratio" className="bg-muted/30 border-none focus:ring-primary/20 h-10">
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
							<Button onClick={handleCreateProject} disabled={isCreating}>
								{isCreating && <Loader2 className="size-4 animate-spin" />}
								创建并进入工作台
							</Button>
						</DialogFooter>
					</DialogContent>
				</Dialog>
			</div>

			<div className="space-y-6">
				{!isLoggedIn ? (
					<div className="flex flex-col items-center justify-center py-20 border border-dashed rounded-3xl bg-muted/5">
						<div className="p-4 rounded-full bg-primary/5 text-primary mb-4">
							<Clapperboard className="size-10" />
						</div>
						<h3 className="text-lg font-medium text-foreground">请先登录</h3>
						<p className="text-sm text-muted-foreground mt-1">登录后即可进入视频大师工作台，创作您的 AI 视频。</p>
					</div>
				) : isDisabled ? (
					<div className="flex flex-col items-center justify-center py-20 border border-dashed rounded-3xl bg-muted/5">
						<div className="p-4 rounded-full bg-destructive/5 text-destructive mb-4">
							<Clapperboard className="size-10" />
						</div>
						<h3 className="text-lg font-medium text-foreground">账号已被停用</h3>
						<p className="text-sm text-muted-foreground mt-1">如有需要，请联系管理员。</p>
					</div>
				) : projects.length === 0 && !isLoading ? (
					<div className="flex flex-col items-center justify-center py-20 border border-dashed rounded-3xl bg-muted/5">
						<div className="p-4 rounded-full bg-primary/5 text-primary mb-4">
							<Clapperboard className="size-10" />
						</div>
						<h3 className="text-lg font-medium text-foreground">暂无视频项目</h3>
						<p className="text-sm text-muted-foreground mt-1">开启您的第一个 AI 视频创作之旅吧。</p>
						<Button variant="outline" onClick={() => setIsCreateDialogOpen(true)}>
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
									<Button className="flex-1" onClick={() => navigate(`/studio/${proj.projectNo}`)}>
										进入工作台
										<ChevronRight className="size-3" />
									</Button>
									<Button 
										size="icon" 
										variant="secondary" 
										className="size-8"
										onClick={(e) => {
											e.stopPropagation()
											setConfirmDeleteData({ isOpen: true, projectNo: proj.projectNo })
										}}
									>
										<Trash2 className="size-3.5 text-destructive" />
									</Button>
								</CardFooter>
							</Card>
						))}
					</div>
				)}
			</div>

			{/* Deletion Confirmation Dialog */}
			<Dialog open={!!confirmDeleteData?.isOpen} onOpenChange={(open) => !open && setConfirmDeleteData(null)}>
				<DialogContent className="sm:max-w-[400px] border-border/40 backdrop-blur-2xl">
					<DialogHeader>
						<DialogTitle className="flex items-center gap-2">
							<Trash2 className="size-5 text-destructive" />
							确认删除项目
						</DialogTitle>
						<DialogDescription>
							确定要删除这个项目吗？此操作将永久删除所有相关的镜头数据。
						</DialogDescription>
					</DialogHeader>
					<DialogFooter className="gap-2 sm:gap-0 mt-4">
						<Button variant="ghost" onClick={() => setConfirmDeleteData(null)} disabled={isLoading}>取消</Button>
						<Button 
							variant="destructive" 
							onClick={() => confirmDeleteData && handleDeleteProject(confirmDeleteData.projectNo)} 
							disabled={isLoading}
							className="gap-2 shadow-sm"
						>
							{isLoading && <Loader2 className="size-4 animate-spin" />}
							确定删除
						</Button>
					</DialogFooter>
				</DialogContent>
			</Dialog>
		</div>
	)
}
