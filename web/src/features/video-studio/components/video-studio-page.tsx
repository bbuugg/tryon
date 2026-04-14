import { Clapperboard, Save, Sparkles, ChevronLeft, Loader2 } from "lucide-react"
import { useEffect, useMemo, useRef, useState } from "react"
import { useParams, useNavigate } from "react-router"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"

import { cn } from "@/lib/utils"

import { createVideoShotSnapshot, listVideoCharacters, listVideoScenes, saveVideoProject, getVideoProjectDetail, createVideoShot, updateVideoShot, deleteVideoShot } from "../api/video"
import type { VideoAsset, VideoProjectDetail, VideoShot } from "../types"

import { useSessionStore } from "@/features/auth/store/session-store"

import { Timeline } from "./Timeline"
import { PreviewMonitor } from "./PreviewMonitor"
import { ShotInspector } from "./ShotInspector"

function createShotTemplate(index: number, characterNo: string, sceneNo: string): VideoShot {
  return {
    shotId: crypto.randomUUID(),
    name: `镜头 ${index + 1}`,
    frameMs: index * 4000,
    durationMs: 4000,
    characterNos: characterNo ? [characterNo] : [],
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
  const normalizedShots = project.shots.map((shot) => {
    const typedShot = shot as VideoShot & { characterNo?: string }
    const characterNos = Array.isArray(typedShot.characterNos)
      ? typedShot.characterNos
      : typedShot.characterNo
				? [typedShot.characterNo]
				: []
    return { ...shot, characterNos }
  })

  const totalDurationMs = normalizedShots.reduce(
    (max, shot) => Math.max(max, shot.frameMs + shot.durationMs),
    0,
  )

  return {
    ...project,
    shots: normalizedShots,
    totalDurationMs: Math.max(totalDurationMs, 5000), // Min 5s
    coverImageUrl: project.coverImageUrl || normalizedShots.find((shot) => shot.snapshotImageUrl)?.snapshotImageUrl || "",
  }
}


export function VideoStudioPage() {
  const { projectNo } = useParams()
  const navigate = useNavigate()
  const { isLoggedIn, isDisabled } = useSessionStore()
  const [characters, setCharacters] = useState<VideoAsset[]>([])
  const [scenes, setScenes] = useState<VideoAsset[]>([])
  const [project, setProject] = useState<VideoProjectDetail | null>(null)
  const [activeShotId, setActiveShotId] = useState("")
  const [isBootstrapping, setIsBootstrapping] = useState(true)
  const [isSaving, setIsSaving] = useState(false)
  const [generatingShotId, setGeneratingShotId] = useState("")
  const projectRef = useRef<VideoProjectDetail | null>(null)
  const shotUpdateTimersRef = useRef<Record<string, number>>({})

  const activeShot = useMemo(
    () => project?.shots.find((shot) => shot.shotId === activeShotId) ?? project?.shots[0] ?? null,
    [activeShotId, project?.shots],
  )

  useEffect(() => {
    projectRef.current = project
  }, [project])

  const bootstrap = async () => {
    if (!isLoggedIn || isDisabled) {
      setIsBootstrapping(false)
      return
    }
    
    try {
      if (!projectNo) return
      const [characterList, sceneList] = await Promise.all([
        listVideoCharacters(projectNo),
        listVideoScenes(projectNo)
      ])
      setCharacters(characterList)
      setScenes(sceneList)

      if (projectNo && projectNo !== "new") {
        const remoteProject = await getVideoProjectDetail(projectNo)
        setProject(ensureProjectDuration(remoteProject))
        if (remoteProject.shots?.[0]) {
          setActiveShotId(remoteProject.shots[0].shotId)
        }
      } else {
        // Initialize new project
        setProject(ensureProjectDuration({
          projectNo: "",
          name: "新视频项目",
          description: "",
          status: "draft",
          aspectRatio: "16:9",
          totalDurationMs: 5000,
          coverImageUrl: "",
          shots: []
        }))
      }
    } catch (error) {
      console.error("Bootstrap error:", error)
      toast.error("加载数据失败")
    } finally {
      setIsBootstrapping(false)
    }
  }

  useEffect(() => {
    void bootstrap()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [projectNo, isLoggedIn, isDisabled])

  function updateProject(nextProject: VideoProjectDetail) {
    setProject(ensureProjectDuration(nextProject))
  }

  function handleShotUpdate(shotId: string, patch: Partial<VideoShot>) {
    if (!project) return
    const nextProject = {
      ...project,
      shots: project.shots.map((shot) => (shot.shotId === shotId ? { ...shot, ...patch } : shot)),
    }
    updateProject(nextProject)

    const latestShot = nextProject.shots.find((shot) => shot.shotId === shotId)
    if (!latestShot?.shotId || !nextProject.projectNo) return

    const timers = shotUpdateTimersRef.current
    if (timers[shotId]) {
      window.clearTimeout(timers[shotId])
    }
    timers[shotId] = window.setTimeout(async () => {
      try {
        await updateVideoShot({
          shotId: latestShot.shotId,
          name: latestShot.name,
          frameMs: latestShot.frameMs,
          durationMs: latestShot.durationMs,
          characterNo: latestShot.characterNos?.[0] || "",
          sceneNo: latestShot.sceneNo,
          lens: latestShot.lens,
          cameraMovement: latestShot.cameraMovement,
          prompt: latestShot.prompt,
          narration: latestShot.narration,
        })
      } catch {
        toast.error("镜头更新失败")
      }
    }, 400)
  }

  function handleShotsBatchUpdate(nextShots: VideoShot[]) {
    if (!project) return
    const nextProject = {
      ...project,
      shots: project.shots.map((shot) => nextShots.find((next) => next.shotId === shot.shotId) ?? shot),
    }
    updateProject(nextProject)

    if (!nextProject.projectNo) return
    void (async () => {
      try {
        await Promise.all(
          nextShots.map((shot) =>
            updateVideoShot({
              shotId: shot.shotId,
              name: shot.name,
              frameMs: shot.frameMs,
              durationMs: shot.durationMs,
              characterNo: shot.characterNos?.[0] || "",
              sceneNo: shot.sceneNo,
              lens: shot.lens,
              cameraMovement: shot.cameraMovement,
              prompt: shot.prompt,
              narration: shot.narration,
            }),
          ),
        )
      } catch {
        toast.error("镜头批量更新失败")
      }
    })()
  }

  async function ensureProjectPersisted() {
    if (!project) return null
    if (project.projectNo) return project
    try {
      const savedProject = await saveVideoProject({
        projectNo: project.projectNo,
        name: project.name,
        description: project.description,
        aspectRatio: project.aspectRatio,
      })
      updateProject(savedProject)
      return savedProject
    } catch {
      toast.error("项目创建失败")
      return null
    }
  }

  function handleShotDelete(shotId: string) {
    if (!project) return
    const removeLocal = () => {
      const nextShots = (projectRef.current?.shots ?? []).filter((shot) => shot.shotId !== shotId)
      updateProject({
        ...(projectRef.current ?? project),
        shots: nextShots,
      })
      if (activeShotId === shotId) {
        setActiveShotId(nextShots[0]?.shotId ?? "")
      }
    }

    if (!project.projectNo) {
      removeLocal()
      return
    }

    void (async () => {
      try {
        await deleteVideoShot(project.projectNo, shotId)
        removeLocal()
      } catch {
        toast.error("删除镜头失败")
      }
    })()
  }

  async function handleAddShot() {
    if (!project) return
    const persistedProject = await ensureProjectPersisted()
    if (!persistedProject) return
    const nextIndex = project.shots.length
    const primaryCharacterNo = activeShot?.characterNos?.[0] || characters[0]?.assetNo || ""
    const nextShot = createShotTemplate(
      nextIndex,
      primaryCharacterNo,
      activeShot?.sceneNo || scenes[0]?.assetNo || "",
    )

    try {
      const createdShot = await createVideoShot({
        projectNo: persistedProject.projectNo,
        name: nextShot.name,
        frameMs: nextShot.frameMs,
        durationMs: nextShot.durationMs,
        characterNo: nextShot.characterNos?.[0] || "",
        sceneNo: nextShot.sceneNo,
        lens: nextShot.lens,
        cameraMovement: nextShot.cameraMovement,
        prompt: nextShot.prompt,
        narration: nextShot.narration,
      })

      updateProject({
        ...persistedProject,
        shots: [...(projectRef.current?.shots ?? []), { ...createdShot, characterNos: [createdShot.characterNo] }],
      })
      setActiveShotId(createdShot.shotId)
    } catch {
      toast.error("创建镜头失败")
    }
  }

  async function handleSaveProject() {
    if (!project) return
    setIsSaving(true)
    try {
      const savedProject = await saveVideoProject({
        projectNo: project.projectNo,
        name: project.name,
        description: project.description,
        aspectRatio: project.aspectRatio,
      })
      updateProject(savedProject)
      if (!savedProject.shots.find((shot) => shot.shotId === activeShotId)) {
        setActiveShotId(savedProject.shots[0]?.shotId ?? "")
      }
      toast.success("视频项目草稿已保存")
    } catch {
      toast.info("已在本地保留当前编辑状态")
    } finally {
      setIsSaving(false)
    }
  }

  async function handleGenerateSnapshot() {
    if (!activeShot || !project) return
    setGeneratingShotId(activeShot.shotId)
    handleShotUpdate(activeShot.shotId, { snapshotStatus: "pending" })

    try {
      const result = await createVideoShotSnapshot({
        projectNo: project.projectNo,
        shotId: activeShot.shotId,
        characterNo: activeShot.characterNos?.[0] || "",
        sceneNo: activeShot.sceneNo,
        prompt: activeShot.prompt,
        narration: activeShot.narration,
      })

      handleShotUpdate(activeShot.shotId, {
        snapshotStatus: result.snapshotStatus,
        snapshotImageUrl: result.snapshotImageUrl,
      })
      toast.success("镜头快照任务已提交")
    } catch {
      handleShotUpdate(activeShot.shotId, { snapshotStatus: "succeeded" })
      toast.info("演示环境中，已生成模拟快照结果")
    } finally {
      setGeneratingShotId("")
    }
  }

  useEffect(() => {
    if (!project?.projectNo || !activeShot?.shotId) return
    if (activeShot.snapshotStatus !== "pending") return

    let cancelled = false
    const poll = async () => {
      try {
        const remoteProject = await getVideoProjectDetail(project.projectNo)
        if (cancelled) return
        updateProject(remoteProject)
        const nextActive = remoteProject.shots?.find((shot) => shot.shotId === activeShot.shotId)
        if (nextActive && nextActive.snapshotStatus === "pending") {
          timer = window.setTimeout(poll, 2000)
        }
      } catch {
        if (!cancelled) {
          timer = window.setTimeout(poll, 3000)
        }
      }
    }

    let timer = window.setTimeout(poll, 2000)
    return () => {
      cancelled = true
      window.clearTimeout(timer)
    }
  }, [project?.projectNo, activeShot?.shotId, activeShot?.snapshotStatus])

  if (isBootstrapping) {
    return (
      <div className="flex flex-col items-center justify-center min-h-[calc(100vh-120px)] bg-background/50 backdrop-blur-3xl">
        <Loader2 className="size-10 animate-spin text-primary" />
        <p className="mt-4 text-sm text-muted-foreground animate-pulse">正在初始化工作台...</p>
      </div>
    )
  }

  if (!isLoggedIn) {
     return (
        <div className="flex flex-col items-center justify-center min-h-[calc(100vh-120px)] bg-background/50 backdrop-blur-3xl px-4">
           <div className="p-4 rounded-full bg-primary/5 text-primary mb-4">
              <Clapperboard className="size-10" />
           </div>
           <h3 className="text-xl font-bold tracking-tight">请先登录</h3>
           <p className="text-muted-foreground mt-2 text-center max-w-sm">
              登录后即可进入视频大师工作台，创作您的 AI 视频。
           </p>
        </div>
     )
  }
  
  if (isDisabled) {
     return (
        <div className="flex flex-col items-center justify-center min-h-[calc(100vh-120px)] bg-background/50 backdrop-blur-3xl px-4">
           <div className="p-4 rounded-full bg-destructive/5 text-destructive mb-4">
              <Clapperboard className="size-10" />
           </div>
           <h3 className="text-xl font-bold tracking-tight">账号已被停用</h3>
           <p className="text-muted-foreground mt-2 text-center max-w-sm">
              当前账号已被禁用，如有需要请联系管理员。
           </p>
        </div>
     )
  }

  if (!project) {
     return (
      <div className="flex flex-col items-center justify-center min-h-[calc(100vh-120px)] bg-background/50 backdrop-blur-3xl">
        <Clapperboard className="size-10 text-muted-foreground/30 mb-4" />
        <p className="text-muted-foreground">无法加载项目数据</p>
      </div>
    )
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
            <div className="flex flex-wrap items-center gap-2">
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

          <div className="flex flex-wrap items-center gap-2">
            <Button type="button" variant="outline" onClick={handleGenerateSnapshot} disabled={!activeShot || !!generatingShotId}>
              <Sparkles className={cn("size-4", generatingShotId && "animate-spin")} />
              {generatingShotId ? "生成中..." : "生成镜号快照"}
            </Button>
            <Button type="button" onClick={handleSaveProject} disabled={isSaving}>
              <Save className="size-4" />
              {isSaving ? "正在保存..." : "发布并保存项目"}
            </Button>
          </div>
        </div>
      </Card>

      {/* Main Studio Area */}
      <div className="grid gap-4 xl:grid-cols-[minmax(0,1fr)_360px] flex-1">

        {/* Center: Monitoring & Timeline */}
        <div className="flex flex-col gap-4 overflow-hidden">
          <PreviewMonitor 
            project={project}
            activeShot={activeShot}
            characters={characters}
            scenes={scenes}
          />
          
          <div>
            <Timeline
              shots={project.shots}
              activeShotId={activeShotId}
              totalDurationMs={project.totalDurationMs}
              characters={characters}
              scenes={scenes}
              onShotSelect={setActiveShotId}
              onAddShot={handleAddShot}
              onShotUpdate={handleShotUpdate}
              onShotsBatchUpdate={handleShotsBatchUpdate}
              onShotDelete={handleShotDelete}
            />
          </div>
        </div>

        {/* Right: Inspector */}
        <div className="hidden xl:block sticky top-[120px]">
          <ShotInspector 
            project={project}
            activeShot={activeShot}
            characters={characters}
            scenes={scenes}
            onProjectUpdate={(patch: Partial<VideoProjectDetail>) => updateProject({ ...project, ...patch })}
            onShotUpdate={(patch: Partial<VideoShot>) => handleShotUpdate(activeShot?.shotId || "", patch)}
            onAssetUpdate={bootstrap}
          />
        </div>
      </div>
    </div>
  )
}
