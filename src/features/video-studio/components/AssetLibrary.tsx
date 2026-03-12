import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { cn } from "@/lib/utils"
import { resolveVideoFileUrl } from "../api/video"
import type { VideoAsset } from "../types"

interface AssetLibraryProps {
	characters: VideoAsset[]
	scenes: VideoAsset[]
	activeCharacterNo?: string
	activeSceneNo?: string
	onAssetSelect: (type: "character" | "scene", assetNo: string) => void
	isBootstrapping: boolean
}

export function AssetLibrary({
	characters,
	scenes,
	activeCharacterNo,
	activeSceneNo,
	onAssetSelect,
	isBootstrapping,
}: AssetLibraryProps) {
	return (
		<Card className="border border-border/60 bg-background/50 backdrop-blur-sm">
			<CardHeader className="pb-2">
				<CardTitle className="text-sm font-bold flex items-center justify-between">
					素材库
					{isBootstrapping && <span className="text-[10px] animate-pulse text-primary font-normal">同步中...</span>}
				</CardTitle>
				<CardDescription className="text-[10px]">
					选择并平衡角色与场景，实时同步至当前选中的镜头片段。
				</CardDescription>
			</CardHeader>
			<CardContent className="px-3">
				<Tabs defaultValue="characters" className="space-y-4">
					<TabsList className="grid w-full grid-cols-2">
						<TabsTrigger value="characters" className="text-xs">角色表</TabsTrigger>
						<TabsTrigger value="scenes" className="text-xs">场景表</TabsTrigger>
					</TabsList>

					<TabsContent value="characters" className="space-y-3 mt-4 h-[calc(100vh-450px)] overflow-y-auto pr-1 custom-scrollbar">
						{characters.map((item) => (
							<button
								key={item.assetNo}
								type="button"
								className={cn(
									"group w-full rounded-xl border border-border/60 bg-background overflow-hidden text-left transition-all hover:border-primary/40 hover:shadow-sm",
									activeCharacterNo === item.assetNo && "border-primary ring-1 ring-primary/20 bg-primary/5",
								)}
								onClick={() => onAssetSelect("character", item.assetNo)}
							>
								<div className="relative aspect-video overflow-hidden">
									<img 
										src={resolveVideoFileUrl(item.coverImageUrl)} 
										alt={item.name} 
										className="h-full w-full object-cover transition-transform group-hover:scale-105" 
									/>
									{activeCharacterNo === item.assetNo && (
										<div className="absolute inset-0 bg-primary/10 flex items-center justify-center">
											<div className="bg-primary text-primary-foreground text-[10px] px-2 py-0.5 rounded-full font-bold">已使用</div>
										</div>
									)}
								</div>
								<div className="space-y-1 p-2.5">
									<div className="font-bold text-xs text-foreground flex items-center justify-between">
										{item.name}
										<span className="text-[10px] text-muted-foreground/60 font-mono">{item.assetNo}</span>
									</div>
									<p className="line-clamp-2 text-[10px] leading-relaxed text-muted-foreground/80">{item.prompt}</p>
								</div>
							</button>
						))}
					</TabsContent>

					<TabsContent value="scenes" className="space-y-3 mt-4 h-[calc(100vh-450px)] overflow-y-auto pr-1 custom-scrollbar">
						{scenes.map((item) => (
							<button
								key={item.assetNo}
								type="button"
								className={cn(
									"group w-full rounded-xl border border-border/60 bg-background overflow-hidden text-left transition-all hover:border-primary/40 hover:shadow-sm",
									activeSceneNo === item.assetNo && "border-primary ring-1 ring-primary/20 bg-primary/5",
								)}
								onClick={() => onAssetSelect("scene", item.assetNo)}
							>
								<div className="relative aspect-video overflow-hidden">
									<img 
										src={resolveVideoFileUrl(item.coverImageUrl)} 
										alt={item.name} 
										className="h-full w-full object-cover transition-transform group-hover:scale-105" 
									/>
									{activeSceneNo === item.assetNo && (
										<div className="absolute inset-0 bg-primary/10 flex items-center justify-center">
											<div className="bg-primary text-primary-foreground text-[10px] px-2 py-0.5 rounded-full font-bold">已使用</div>
										</div>
									)}
								</div>
								<div className="space-y-1 p-2.5">
									<div className="font-bold text-xs text-foreground flex items-center justify-between">
										{item.name}
										<span className="text-[10px] text-muted-foreground/60 font-mono">{item.assetNo}</span>
									</div>
									<p className="line-clamp-2 text-[10px] leading-relaxed text-muted-foreground/80">{item.prompt}</p>
								</div>
							</button>
						))}
					</TabsContent>
				</Tabs>
			</CardContent>
		</Card>
	)
}
