import { Clapperboard, Save, Sparkles, ChevronLeft } from "lucide-react"
import { useEffect, useMemo, useRef, useState } from "react"
import { useParams, useNavigate } from "react-router"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"

import { cn } from "@/lib/utils"

import { createVideoShotSnapshot, listVideoCharacters, listVideoScenes, saveVideoProject, getVideoProjectDetail } from "../api/video"
import { mockCharacters, mockScenes, mockVideoProject } from "../data/mock"
import type { VideoAsset, VideoProjectDetail, VideoShot } from "../types"

import { Timeline } from "./Timeline"
import { AssetLibrary } from "./AssetLibrary"
import { PreviewMonitor } from "./PreviewMonitor"
import { ShotInspector } from "./ShotInspector"

function createShotTemplate(index: number, characterNo: string, sceneNo: string): VideoShot {
  return {
    shotId: `shot-${String(index + 1).padStart(3, "0")}`,
    name: `镜头 ${index + 1}`,
    frameMs: index * 4000,
    durationMs: 4000,
    characterNo,
    sceneNo,
    lens: "medium",
    cameraMovement: "平稳推进",
    prompt: "描述该断点的人物状态、镜头机位、光线和服装表现。",
    narration: "填写该镜头到下一个断点之间的文案与旁白。",
    snapshotStatus: "idle",
    snapshotImageUrl: "",
  }
}

function ensureProjectDuration(project: VideoProjectDetail): VideoProjectDetail {
  const totalDurationMs = project.shots.reduce(
    (max, shot) => Math.max(max, shot.frameMs + shot.durationMs),
    0,
  )

  return {
    ...project,
    totalDurationMs: Math.max(totalDurationMs, 5000), // Min 5s
    coverImageUrl: project.coverImageUrl || project.shots.find((shot) => shot.snapshotImageUrl)?.snapshotImageUrl || "",
  }
}

function mergeAssetCatalog(remote: VideoAsset[], fallback: VideoAsset[]) {
  if (!remote.length) return fallback
  const fallbackMap = new Map(fallback.map((item) => [item.assetNo, item]))
  return remote.map((item, index) => {
    const matchedFallback = fallbackMap.get(item.assetNo) ?? fallback[index]
    return {
      ...matchedFallback,
      ...item,
      coverImageUrl: item.coverImageUrl || matchedFallback?.coverImageUrl || "",
      prompt: item.prompt || matchedFallback?.prompt || "",
      tags: item.tags?.length ? item.tags : matchedFallback?.tags || [],
    }
  })
}

export function VideoStudioPage() {
  const { projectNo } = useParams()
  const navigate = useNavigate()
  const [characters, setCharacters] = useState<VideoAsset[]>(mockCharacters)
  const [scenes, setScenes] = useState<VideoAsset[]>(mockScenes)
  const [project, setProject] = useState<VideoProjectDetail>(ensureProjectDuration(mockVideoProject))
  const [activeShotId, setActiveShotId] = useState(mockVideoProject.shots[0]?.shotId ?? "")
  const [isBootstrapping, setIsBootstrapping] = useState(true)
  const [isSaving, setIsSaving] = useState(false)
  const [generatingShotId, setGeneratingShotId] = useState("")
  const hasShownFallbackRef = useRef(false)

  const activeShot = useMemo(
    () => project.shots.find((shot) => shot.shotId === activeShotId) ?? project.shots[0] ?? null,
    [activeShotId, project.shots],
  )

  const bootstrap = async () => {
    try {
      const [characterList, sceneList] = await Promise.all([listVideoCharacters(), listVideoScenes()])
      setCharacters((current) => mergeAssetCatalog(characterList, current))
      setScenes((current) => mergeAssetCatalog(sceneList, current))

      if (projectNo && projectNo !== "new") {
        const remoteProject = await getVideoProjectDetail(projectNo)
        setProject(ensureProjectDuration(remoteProject))
        if (remoteProject.shots?.[0]) {
          setActiveShotId(remoteProject.shots[0].shotId)
        }
      }
    } catch {
      if (!hasShownFallbackRef.current) {
        toast.info("已加载本地演示素材，可继续完成视频工作台骨架配置")
        hasShownFallbackRef.current = true
      }
    } finally {
      setIsBootstrapping(false)
    }
  }

  useEffect(() => {
    void bootstrap()
  }, [projectNo])

  function updateProject(nextProject: VideoProjectDetail) {
    setProject(ensureProjectDuration(nextProject))
  }

  function handleShotUpdate(shotId: string, patch: Partial<VideoShot>) {
    updateProject({
      ...project,
      shots: project.shots.map((shot) => (shot.shotId === shotId ? { ...shot, ...patch } : shot)),
    })
  }

  function applyAssetToActiveShot(type: "character" | "scene", assetNo: string) {
    if (!activeShot) return
    handleShotUpdate(activeShot.shotId, type === "character" ? { characterNo: assetNo } : { sceneNo: assetNo })
  }

  function handleAddShot() {
    const nextIndex = project.shots.length
    const nextShot = createShotTemplate(
      nextIndex,
      activeShot?.characterNo || characters[0]?.assetNo || mockCharacters[0].assetNo,
      activeShot?.sceneNo || scenes[0]?.assetNo || mockScenes[0].assetNo,
    )

    updateProject({
      ...project,
      shots: [...project.shots, nextShot],
    })
    setActiveShotId(nextShot.shotId)
  }

  async function handleSaveProject() {
    setIsSaving(true)
    try {
      const savedProject = await saveVideoProject({
        projectNo: project.projectNo,
        name: project.name,
        description: project.description,
        aspectRatio: project.aspectRatio,
        shots: project.shots,
      })
      updateProject(savedProject)
      toast.success("视频项目草稿已保存")
    } catch {
      toast.info("已在本地保留当前编辑状态")
    } finally {
      setIsSaving(false)
    }
  }

  async function handleGenerateSnapshot() {
    if (!activeShot) return
    setGeneratingShotId(activeShot.shotId)
    handleShotUpdate(activeShot.shotId, { snapshotStatus: "pending" })

    try {
      const result = await createVideoShotSnapshot({
        projectNo: project.projectNo,
        shotId: activeShot.shotId,
        characterNo: activeShot.characterNo,
        sceneNo: activeShot.sceneNo,
        prompt: activeShot.prompt,
        narration: activeShot.narration,
      })

      handleShotUpdate(activeShot.shotId, {
        snapshotStatus: result.snapshotStatus,
        snapshotImageUrl: result.snapshotImageUrl,
      })
      toast.success("镜头快照已生成")
    } catch {
      handleShotUpdate(activeShot.shotId, { snapshotStatus: "succeeded" })
      toast.info("演示环境中，已生成模拟快照结果")
    } finally {
      setGeneratingShotId("")
    }
  }

  return (
    <div className="flex flex-col gap-4 min-h-[calc(100vh-120px)] bg-background/50 backdrop-blur-3xl overflow-hidden">
      {/* Header Area */}
      <Card className="border-none bg-transparent shadow-none">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4 py-2 px-1">
          <div className="flex items-center gap-4">
            <Button variant="ghost" size="icon" onClick={() => navigate("/studio")} className="rounded-full hover:bg-muted transition-colors">
              <ChevronLeft className="size-5" />
            </Button>
            <div className="flex items-center gap-3">
              <div className="p-2 rounded-lg bg-primary/10 text-primary">
                <Clapperboard className="size-5" />
              </div>
              <div className="flex flex-col">
                <h1 className="text-xl font-bold tracking-tight">{project.name || "视频大师工作台"}</h1>
                <div className="flex items-center gap-2">
                  <Badge variant="outline" className="text-[10px] py-0 h-4 border-primary/20 bg-primary/5 text-primary">Pro Beta</Badge>
                  <span className="text-[10px] text-muted-foreground font-mono">ID: {project.projectNo}</span>
                </div>
              </div>
            </div>
          </div>

          <div className="flex items-center gap-3">
            <Button 
							size="sm" 
							variant="outline" 
							className="h-9 gap-2 bg-background/50 hover:bg-muted"
							onClick={handleGenerateSnapshot} 
							disabled={!activeShot || !!generatingShotId}
						>
              <Sparkles className={cn("size-4 text-amber-500", generatingShotId && "animate-spin")} />
              {generatingShotId ? "生成中..." : "生成镜号快照"}
            </Button>
            <Button 
							size="sm" 
							className="h-9 gap-2 shadow-lg shadow-primary/20 transition-all active:scale-95"
							onClick={handleSaveProject} 
							disabled={isSaving}
						>
              <Save className="size-4" />
              {isSaving ? "正在保存..." : "发布并保存项目"}
            </Button>
          </div>
        </div>
      </Card>

      {/* Main Studio Area */}
      <div className="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)_360px] flex-1">
        {/* Left: Asset Library */}
        <div className="hidden xl:block">
          <AssetLibrary 
            characters={characters} 
            scenes={scenes} 
            activeCharacterNo={activeShot?.characterNo}
            activeSceneNo={activeShot?.sceneNo}
            onAssetSelect={applyAssetToActiveShot}
            onAssetUpdate={bootstrap}
            isBootstrapping={isBootstrapping}
          />
        </div>

        {/* Center: Monitoring & Timeline */}
        <div className="flex flex-col gap-4 overflow-hidden">
          <PreviewMonitor 
            project={project}
            activeShot={activeShot}
            characters={characters}
            scenes={scenes}
          />
          
          <div className="mt-auto">
            <Timeline 
              shots={project.shots}
              activeShotId={activeShotId}
              totalDurationMs={project.totalDurationMs}
              onShotSelect={setActiveShotId}
              onAddShot={handleAddShot}
              onShotUpdate={handleShotUpdate}
            />
          </div>
        </div>

        {/* Right: Inspector */}
        <div className="hidden xl:block">
          <ShotInspector 
            project={project}
            activeShot={activeShot}
            characters={characters}
            scenes={scenes}
            onProjectUpdate={(patch) => updateProject({ ...project, ...patch })}
            onShotUpdate={(patch) => handleShotUpdate(activeShot?.shotId || "", patch)}
          />
        </div>
      </div>
    </div>
  )
}
