import { Clapperboard, ImagePlus, Layers3, MonitorPlay, Save, Sparkles, Wand2 } from "lucide-react"
import { useEffect, useMemo, useRef, useState } from "react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Textarea } from "@/components/ui/textarea"
import { cn } from "@/lib/utils"

import { createVideoShotSnapshot, listVideoCharacters, listVideoScenes, saveVideoProject, resolveVideoFileUrl } from "../api/video"
import { mockCharacters, mockScenes, mockVideoProject, videoAspectRatioOptions, videoLensLabels, videoLensOptions } from "../data/mock"
import type { VideoAsset, VideoProjectDetail, VideoShot } from "../types"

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
    totalDurationMs,
    coverImageUrl: project.coverImageUrl || project.shots.find((shot) => shot.snapshotImageUrl)?.snapshotImageUrl || "",
  }
}

function mergeAssetCatalog(remote: VideoAsset[], fallback: VideoAsset[]) {
  if (!remote.length) {
    return fallback
  }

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

function formatMs(value: number) {
  const totalSeconds = Math.floor(value / 1000)
  const minutes = String(Math.floor(totalSeconds / 60)).padStart(2, "0")
  const seconds = String(totalSeconds % 60).padStart(2, "0")
  const tenths = Math.floor((value % 1000) / 100)
  return `${minutes}:${seconds}.${tenths}`
}

function getShotPreview(shot: VideoShot | null, characters: VideoAsset[], scenes: VideoAsset[]) {
  if (!shot) {
    return ""
  }

  if (shot.snapshotImageUrl) {
    return resolveVideoFileUrl(shot.snapshotImageUrl)
  }

  return (
    scenes.find((item) => item.assetNo === shot.sceneNo)?.coverImageUrl ||
    characters.find((item) => item.assetNo === shot.characterNo)?.coverImageUrl ||
    ""
  )
}

export function VideoStudioPage() {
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

  useEffect(() => {
    async function bootstrap() {
      try {
        const [characterList, sceneList] = await Promise.all([listVideoCharacters(), listVideoScenes()])
        setCharacters((current) => mergeAssetCatalog(characterList, current))
        setScenes((current) => mergeAssetCatalog(sceneList, current))
      } catch {
        if (!hasShownFallbackRef.current) {
          toast.info("已加载本地演示素材，可继续完成视频工作台骨架配置")
          hasShownFallbackRef.current = true
        }
      } finally {
        setIsBootstrapping(false)
      }
    }

    void bootstrap()
  }, [])

  function updateProject(nextProject: VideoProjectDetail) {
    setProject(ensureProjectDuration(nextProject))
  }

  function updateActiveShot(patch: Partial<VideoShot>) {
    if (!activeShot) {
      return
    }

    updateProject({
      ...project,
      shots: project.shots.map((shot) => (shot.shotId === activeShot.shotId ? { ...shot, ...patch } : shot)),
    })
  }

  function applyAssetToActiveShot(type: "character" | "scene", assetNo: string) {
    if (!activeShot) {
      return
    }

    updateActiveShot(type === "character" ? { characterNo: assetNo } : { sceneNo: assetNo })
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
      toast.info("后端保存接口暂不可用，当前编辑状态已保留在前端")
    } finally {
      setIsSaving(false)
    }
  }

  async function handleGenerateSnapshot() {
    if (!activeShot) {
      return
    }

    setGeneratingShotId(activeShot.shotId)
    updateActiveShot({ snapshotStatus: "pending" })

    try {
      const result = await createVideoShotSnapshot({
        projectNo: project.projectNo,
        shotId: activeShot.shotId,
        characterNo: activeShot.characterNo,
        sceneNo: activeShot.sceneNo,
        prompt: activeShot.prompt,
        narration: activeShot.narration,
      })

      updateActiveShot({
        snapshotStatus: result.snapshotStatus,
        snapshotImageUrl: result.snapshotImageUrl || getShotPreview(activeShot, characters, scenes),
      })
      toast.success("镜头快照已生成")
    } catch {
      updateActiveShot({
        snapshotStatus: "succeeded",
        snapshotImageUrl: getShotPreview(activeShot, characters, scenes),
      })
      toast.info("已生成演示快照，后续可替换为真实后端结果")
    } finally {
      setGeneratingShotId("")
    }
  }

  const previewImageUrl = getShotPreview(activeShot, characters, scenes)

  return (
    <div className="space-y-4">
      <Card className="border border-border/60 bg-gradient-to-r from-background via-background to-muted/40">
        <CardHeader className="gap-3 md:flex-row md:items-center md:justify-between">
          <div className="space-y-2">
            <div className="flex flex-wrap items-center gap-2">
              <Badge>视频工作台</Badge>
              <Badge variant="outline">MVP</Badge>
              <Badge variant="secondary">PR 风格时间轴</Badge>
            </div>
            <CardTitle className="flex items-center gap-2 text-xl">
              <Clapperboard className="size-5" />
              视频生成工作台
            </CardTitle>
            <CardDescription>
              先配置断点镜头的人物、场景、镜头参数与文案，再为每个镜头生成快照，后续继续串联成片生成。
            </CardDescription>
          </div>

          <div className="flex flex-wrap gap-2">
            <Button type="button" variant="outline" onClick={handleAddShot}>
              <Layers3 className="size-4" />
              新增断点
            </Button>
            <Button type="button" variant="outline" onClick={handleGenerateSnapshot} disabled={!activeShot || generatingShotId === activeShot?.shotId}>
              <Sparkles className="size-4" />
              {generatingShotId === activeShot?.shotId ? "生成中..." : "生成快照"}
            </Button>
            <Button type="button" onClick={handleSaveProject} disabled={isSaving}>
              <Save className="size-4" />
              {isSaving ? "保存中..." : "保存草稿"}
            </Button>
          </div>
        </CardHeader>
      </Card>

      <div className="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)_360px]">
        <Card size="sm" className="border border-border/60">
          <CardHeader>
            <CardTitle className="text-sm">素材库</CardTitle>
            <CardDescription>人物表 / 场景表先接入演示素材，后续可扩展上传与建模能力。</CardDescription>
          </CardHeader>
          <CardContent>
            <Tabs defaultValue="characters" className="space-y-3">
              <TabsList>
                <TabsTrigger value="characters">人物</TabsTrigger>
                <TabsTrigger value="scenes">场景</TabsTrigger>
              </TabsList>

              <TabsContent value="characters" className="space-y-3">
                {characters.map((item) => (
                  <button
                    key={item.assetNo}
                    type="button"
                    className={cn(
                      "w-full rounded-xl border border-border/60 bg-background text-left transition hover:border-primary/40 hover:bg-muted/40",
                      activeShot?.characterNo === item.assetNo && "border-primary/50 bg-primary/5",
                    )}
                    onClick={() => applyAssetToActiveShot("character", item.assetNo)}
                  >
                    <img src={resolveVideoFileUrl(item.coverImageUrl)} alt={item.name} className="h-32 w-full object-cover" />
                    <div className="space-y-2 p-3">
                      <div className="font-medium text-foreground">{item.name}</div>
                      <p className="line-clamp-2 text-xs text-muted-foreground">{item.prompt}</p>
                    </div>
                  </button>
                ))}
              </TabsContent>

              <TabsContent value="scenes" className="space-y-3">
                {scenes.map((item) => (
                  <button
                    key={item.assetNo}
                    type="button"
                    className={cn(
                      "w-full rounded-xl border border-border/60 bg-background text-left transition hover:border-primary/40 hover:bg-muted/40",
                      activeShot?.sceneNo === item.assetNo && "border-primary/50 bg-primary/5",
                    )}
                    onClick={() => applyAssetToActiveShot("scene", item.assetNo)}
                  >
                    <img src={resolveVideoFileUrl(item.coverImageUrl)} alt={item.name} className="h-32 w-full object-cover" />
                    <div className="space-y-2 p-3">
                      <div className="font-medium text-foreground">{item.name}</div>
                      <p className="line-clamp-2 text-xs text-muted-foreground">{item.prompt}</p>
                    </div>
                  </button>
                ))}
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>

        <div className="space-y-4">
          <Card className="border border-border/60">
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-sm">
                <MonitorPlay className="size-4" />
                预览监视器
              </CardTitle>
              <CardDescription>
                当前项目：{project.name} · 画幅 {project.aspectRatio} · 时长 {formatMs(project.totalDurationMs)}
              </CardDescription>
            </CardHeader>
            <CardContent>
              <div className="overflow-hidden rounded-2xl border border-border/60 bg-muted/40">
                {previewImageUrl ? (
                  <img src={previewImageUrl} alt={activeShot?.name || project.name} className="aspect-video w-full object-cover" />
                ) : (
                  <div className="flex aspect-video items-center justify-center text-sm text-muted-foreground">
                    生成当前断点快照后，这里会显示预览画面
                  </div>
                )}
              </div>

              <div className="mt-3 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                <Badge variant="outline">{activeShot?.name || "未选择镜头"}</Badge>
                <Badge variant="outline">{activeShot ? formatMs(activeShot.frameMs) : "00:00.0"}</Badge>
                <Badge variant="outline">{activeShot ? videoLensLabels[activeShot.lens] : "镜头"}</Badge>
                <Badge variant="outline">{activeShot?.snapshotStatus || "idle"}</Badge>
              </div>
            </CardContent>
          </Card>

          <Card className="border border-border/60">
            <CardHeader>
              <CardTitle className="text-sm">时间轴断点</CardTitle>
              <CardDescription>每个断点对应一个镜头快照，断点之间填写转场文案与视频说明。</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="flex gap-3 overflow-x-auto pb-1">
                {project.shots.map((shot) => {
                  const isActive = shot.shotId === activeShot?.shotId
                  const shotPreview = getShotPreview(shot, characters, scenes)

                  return (
                    <button
                      key={shot.shotId}
                      type="button"
                      className={cn(
                        "min-w-60 rounded-2xl border border-border/60 bg-background p-3 text-left transition hover:border-primary/40 hover:bg-muted/30",
                        isActive && "border-primary/50 bg-primary/5 shadow-sm",
                      )}
                      onClick={() => setActiveShotId(shot.shotId)}
                    >
                      <div className="mb-3 flex items-center justify-between gap-2">
                        <div>
                          <div className="font-medium text-foreground">{shot.name}</div>
                          <div className="text-xs text-muted-foreground">
                            {formatMs(shot.frameMs)} → {formatMs(shot.frameMs + shot.durationMs)}
                          </div>
                        </div>
                        <Badge variant={shot.snapshotStatus === "succeeded" ? "default" : "outline"}>
                          {shot.snapshotStatus}
                        </Badge>
                      </div>

                      <div className="overflow-hidden rounded-xl border border-border/60 bg-muted/40">
                        {shotPreview ? (
                          <img src={shotPreview} alt={shot.name} className="h-28 w-full object-cover" />
                        ) : (
                          <div className="flex h-28 items-center justify-center text-xs text-muted-foreground">
                            暂无快照
                          </div>
                        )}
                      </div>

                      <p className="mt-3 line-clamp-2 text-xs text-muted-foreground">{shot.narration}</p>
                    </button>
                  )
                })}

                <button
                  type="button"
                  className="flex min-w-36 items-center justify-center rounded-2xl border border-dashed border-border bg-muted/20 p-3 text-sm text-muted-foreground transition hover:border-primary/40 hover:text-foreground"
                  onClick={handleAddShot}
                >
                  <ImagePlus className="mr-2 size-4" />
                  新增断点
                </button>
              </div>
            </CardContent>
          </Card>
        </div>

        <Card size="sm" className="border border-border/60">
          <CardHeader>
            <CardTitle className="text-sm">镜头检查器</CardTitle>
            <CardDescription>{isBootstrapping ? "正在同步后端素材..." : "当前断点的镜头参数、文案与快照配置。"}</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-2">
              <label className="text-xs font-medium text-muted-foreground">项目名称</label>
              <Input value={project.name} onChange={(event) => updateProject({ ...project, name: event.target.value })} />
            </div>

            <div className="space-y-2">
              <label className="text-xs font-medium text-muted-foreground">项目描述</label>
              <Textarea value={project.description} onChange={(event) => updateProject({ ...project, description: event.target.value })} />
            </div>

            <div className="space-y-2">
              <label className="text-xs font-medium text-muted-foreground">画幅</label>
              <Select value={project.aspectRatio} onValueChange={(value) => updateProject({ ...project, aspectRatio: value as VideoProjectDetail["aspectRatio"] })}>
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {videoAspectRatioOptions.map((item) => (
                    <SelectItem key={item.value} value={item.value}>
                      {item.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            {activeShot ? (
              <>
                <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-1 2xl:grid-cols-2">
                  <div className="space-y-2">
                    <label className="text-xs font-medium text-muted-foreground">人物</label>
                    <Select value={activeShot.characterNo} onValueChange={(value) => updateActiveShot({ characterNo: value })}>
                      <SelectTrigger className="w-full">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {characters.map((item) => (
                          <SelectItem key={item.assetNo} value={item.assetNo}>
                            {item.name}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>

                  <div className="space-y-2">
                    <label className="text-xs font-medium text-muted-foreground">场景</label>
                    <Select value={activeShot.sceneNo} onValueChange={(value) => updateActiveShot({ sceneNo: value })}>
                      <SelectTrigger className="w-full">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {scenes.map((item) => (
                          <SelectItem key={item.assetNo} value={item.assetNo}>
                            {item.name}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>
                </div>

                <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-1 2xl:grid-cols-2">
                  <div className="space-y-2">
                    <label className="text-xs font-medium text-muted-foreground">镜头类型</label>
                    <Select value={activeShot.lens} onValueChange={(value) => updateActiveShot({ lens: value as VideoShot["lens"] })}>
                      <SelectTrigger className="w-full">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {videoLensOptions.map((item) => (
                          <SelectItem key={item.value} value={item.value}>
                            {item.label}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>

                  <div className="space-y-2">
                    <label className="text-xs font-medium text-muted-foreground">机位运动</label>
                    <Input value={activeShot.cameraMovement} onChange={(event) => updateActiveShot({ cameraMovement: event.target.value })} />
                  </div>
                </div>

                <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-1 2xl:grid-cols-2">
                  <div className="space-y-2">
                    <label className="text-xs font-medium text-muted-foreground">开始时间（ms）</label>
                    <Input type="number" value={activeShot.frameMs} onChange={(event) => updateActiveShot({ frameMs: Number(event.target.value || 0) })} />
                  </div>

                  <div className="space-y-2">
                    <label className="text-xs font-medium text-muted-foreground">持续时长（ms）</label>
                    <Input type="number" value={activeShot.durationMs} onChange={(event) => updateActiveShot({ durationMs: Number(event.target.value || 0) })} />
                  </div>
                </div>

                <div className="space-y-2">
                  <label className="text-xs font-medium text-muted-foreground">镜头提示词</label>
                  <Textarea value={activeShot.prompt} onChange={(event) => updateActiveShot({ prompt: event.target.value })} />
                </div>

                <div className="space-y-2">
                  <label className="text-xs font-medium text-muted-foreground">断点间视频文案</label>
                  <Textarea value={activeShot.narration} onChange={(event) => updateActiveShot({ narration: event.target.value })} />
                </div>

                <div className="rounded-xl border border-border/60 bg-muted/25 p-3 text-xs text-muted-foreground">
                  <div className="mb-2 flex items-center gap-2 font-medium text-foreground">
                    <Wand2 className="size-4" />
                    当前镜头摘要
                  </div>
                  <p>人物：{characters.find((item) => item.assetNo === activeShot.characterNo)?.name || "未选择"}</p>
                  <p>场景：{scenes.find((item) => item.assetNo === activeShot.sceneNo)?.name || "未选择"}</p>
                  <p>镜头：{videoLensLabels[activeShot.lens]} · {activeShot.cameraMovement}</p>
                </div>
              </>
            ) : null}
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
