import { useCallback, useEffect, useMemo, useState } from "react"
import { Ban, LoaderCircle, RefreshCw, Trash2, UserRound } from "lucide-react"
import { toast } from "sonner"

import { PhotoPreview } from "@/components/photo-preview"
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Spinner } from "@/components/ui/spinner"
import { deleteTryOnManageTask, getTryOnTaskManageList, resolveTryOnFileUrl } from "@/features/virtual-try-on/api/try-on"
import { fitPriorityLabels, garmentTypeLabels } from "@/features/virtual-try-on/data/mock"
import type { TryOnTaskManageItem, TryOnTaskStatus } from "@/features/virtual-try-on/types"
import { cn } from "@/lib/utils"

const ALL_STATUS_VALUE = "__all__"
const PAGE_SIZE = 12

function formatDateTime(value: string) {
  return value?.trim() || "—"
}

function getUserFallback(name?: string, email?: string) {
  return (name || email || "U").trim().slice(0, 1).toUpperCase()
}

function getTaskStatusText(status: TryOnTaskStatus) {
  switch (status) {
    case "pending":
      return "排队中"
    case "processing":
      return "生成中"
    case "succeeded":
      return "已完成"
    case "failed":
      return "失败"
  }
}

function getTaskStatusClass(status: TryOnTaskStatus) {
  switch (status) {
    case "succeeded":
      return "bg-primary/12 text-primary"
    case "failed":
      return "bg-destructive/12 text-destructive"
    default:
      return "bg-secondary text-secondary-foreground"
  }
}

function TaskImageCard({ title, src, alt }: { title: string; src?: string; alt: string }) {
  const previewUrl = src ? resolveTryOnFileUrl(src) : ""

  return (
    <div className="overflow-hidden rounded-2xl border border-border/60 bg-muted/25">
      <div className="flex items-center justify-between border-b border-border/60 px-3 py-2 text-xs text-muted-foreground">
        <span>{title}</span>
      </div>
      <div className="aspect-[4/5] bg-background/80">
        {previewUrl ? (
          <PhotoPreview src={previewUrl}>
            <button type="button" className="block h-full w-full cursor-zoom-in" aria-label={`预览${title}`}>
              <img src={previewUrl} alt={alt} className="h-full w-full object-contain" />
            </button>
          </PhotoPreview>
        ) : (
          <div className="flex h-full items-center justify-center px-4 text-center text-xs text-muted-foreground">暂无图片</div>
        )}
      </div>
    </div>
  )
}

export function SystemSettingsTaskManagePanel() {
  const [tasks, setTasks] = useState<TryOnTaskManageItem[]>([])
  const [pagination, setPagination] = useState({ page: 1, pageSize: PAGE_SIZE, total: 0 })
  const [statusFilter, setStatusFilter] = useState<string>(ALL_STATUS_VALUE)
  const [searchKeyword, setSearchKeyword] = useState("")
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [pendingTask, setPendingTask] = useState<TryOnTaskManageItem | null>(null)
  const [isDeleting, setIsDeleting] = useState(false)

  const totalPages = useMemo(() => Math.max(1, Math.ceil(pagination.total / Math.max(pagination.pageSize, 1))), [pagination.pageSize, pagination.total])

  const loadTasks = useCallback(async (targetPage = 1, targetStatus = statusFilter, targetKeyword = searchKeyword) => {
    const safePage = Math.max(1, targetPage)
    const effectiveStatus = targetStatus === ALL_STATUS_VALUE ? undefined : (targetStatus as TryOnTaskStatus)
    const effectiveKeyword = targetKeyword.trim() || undefined

    setIsLoading(true)
    setError(null)

    try {
      const response = await getTryOnTaskManageList(safePage, pagination.pageSize, effectiveStatus, effectiveKeyword)
      const nextTotalPages = Math.max(1, Math.ceil(response.total / Math.max(response.pageSize, 1)))

      if (response.total > 0 && response.list.length === 0 && safePage > nextTotalPages) {
        const fallback = await getTryOnTaskManageList(nextTotalPages, response.pageSize, effectiveStatus, effectiveKeyword)
        setTasks(fallback.list ?? [])
        setPagination({ page: fallback.page, pageSize: fallback.pageSize, total: fallback.total })
        return
      }

      setTasks(response.list ?? [])
      setPagination({ page: response.page, pageSize: response.pageSize, total: response.total })
    } catch (error) {
      setTasks([])
      setError(error instanceof Error ? error.message : "读取任务管理列表失败，请稍后重试")
    } finally {
      setIsLoading(false)
    }
  }, [pagination.pageSize, searchKeyword, statusFilter])

  useEffect(() => {
    void loadTasks(1, statusFilter, searchKeyword)
  }, [loadTasks, searchKeyword, statusFilter])

  const handleDeleteTask = async () => {
    if (!pendingTask) {
      return
    }

    setIsDeleting(true)

    try {
      await deleteTryOnManageTask(pendingTask.taskNo)
      toast.success("任务已删除")
      setPendingTask(null)
      await loadTasks(pagination.page, statusFilter, searchKeyword)
    } catch (error) {
      const message = error instanceof Error ? error.message : "删除任务失败，请稍后重试"
      setError(message)
      toast.error(message)
    } finally {
      setIsDeleting(false)
    }
  }

  return (
    <>
      <Card className="rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
        <CardHeader className="gap-3 lg:flex-row lg:items-center lg:justify-between">
          <div>
            <CardTitle>任务列表</CardTitle>
            <CardDescription>共 {pagination.total} 条记录，支持按状态、用户、taskNo 搜索并进行删除。</CardDescription>
          </div>
          <div className="flex flex-col gap-2 sm:flex-row">
            <Input
              value={searchKeyword}
              onChange={(event) => setSearchKeyword(event.target.value)}
              placeholder="搜索用户姓名 / 邮箱 / taskNo"
              className="h-9 rounded-xl sm:w-[280px]"
            />
            <Select value={statusFilter} onValueChange={setStatusFilter}>
              <SelectTrigger className="min-w-[160px] rounded-xl">
                <SelectValue placeholder="全部状态" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value={ALL_STATUS_VALUE}>全部状态</SelectItem>
                <SelectItem value="pending">排队中</SelectItem>
                <SelectItem value="processing">生成中</SelectItem>
                <SelectItem value="succeeded">已完成</SelectItem>
                <SelectItem value="failed">失败</SelectItem>
              </SelectContent>
            </Select>
            <Button type="button" variant="outline" className="rounded-xl" onClick={() => void loadTasks(pagination.page, statusFilter, searchKeyword)} disabled={isLoading}>
              {isLoading ? <LoaderCircle className="size-4 animate-spin" /> : <RefreshCw className="size-4" />}
              刷新列表
            </Button>
          </div>
        </CardHeader>
        <CardContent className="space-y-4">
          {isLoading ? (
            <div className="flex items-center gap-2 text-sm text-muted-foreground">
              <Spinner className="size-4 text-muted-foreground" />
              <span>正在读取任务列表...</span>
            </div>
          ) : null}
          {error ? <p className="text-sm text-destructive">{error}</p> : null}
          {!isLoading && tasks.length === 0 ? (
            <div className="rounded-2xl bg-muted/40 px-4 py-8 text-center text-sm text-muted-foreground">
              当前筛选条件下暂无任务记录。
            </div>
          ) : null}

          <div className="grid gap-4 xl:grid-cols-2">
            {tasks.map((task) => (
              <Card key={task.taskNo} className="rounded-3xl border-border/60 bg-background/85 shadow-none">
                <CardHeader className="gap-3">
                  <div className="flex flex-wrap items-start justify-between gap-3">
                    <div className="min-w-0 space-y-1">
                      <CardTitle className="truncate">任务 #{task.taskNo}</CardTitle>
                      <CardDescription className="flex flex-wrap gap-2">
                        <span>{task.providerKey || "未知服务商"}</span>
                        <span>·</span>
                        <span>{task.modelKey || "未知模型"}</span>
                      </CardDescription>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge className={cn("text-xs", getTaskStatusClass(task.status))}>{getTaskStatusText(task.status)}</Badge>
                      <Badge variant="secondary">{garmentTypeLabels[task.garmentType]}</Badge>
                      <Badge variant="secondary">{fitPriorityLabels[task.fitPriority]}</Badge>
                    </div>
                  </div>

                  <div className="flex min-w-0 items-center gap-3 rounded-2xl bg-muted/35 px-3 py-3">
                    <Avatar>
                      <AvatarImage src={task.user?.avatar || undefined} alt={task.user?.name || task.user?.email || "用户头像"} />
                      <AvatarFallback>{getUserFallback(task.user?.name, task.user?.email)}</AvatarFallback>
                    </Avatar>
                    <div className="min-w-0 flex-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <p className="truncate text-sm font-medium text-foreground">{task.user?.name || "未命名用户"}</p>
                        {task.user?.isDisabled ? (
                          <Badge className="bg-destructive/10 text-destructive">
                            <Ban className="size-3.5" />已禁用
                          </Badge>
                        ) : null}
                      </div>
                      <p className="truncate text-xs text-muted-foreground">{task.user?.email || "未提供邮箱"}</p>
                    </div>
                    <UserRound className="size-4 text-muted-foreground" />
                  </div>
                </CardHeader>

                <CardContent className="space-y-4">
                  <div>
                    <p className="text-xs font-medium text-foreground">提示词</p>
                    <p className="mt-1 line-clamp-3 text-sm text-muted-foreground">{task.prompt || "未填写提示词"}</p>
                  </div>

                  <div className="grid grid-cols-3 gap-3">
                    <TaskImageCard title="模特图" src={task.modelImageUrl} alt={task.modelImageName || "模特图"} />
                    <TaskImageCard title="服饰图" src={task.garmentImageUrl} alt={task.garmentImageName || "服饰图"} />
                    <TaskImageCard title="结果图" src={task.resultImageUrl} alt={task.resultImageName || "结果图"} />
                  </div>

                  <div className="grid gap-3 text-sm text-muted-foreground sm:grid-cols-2">
                    <div>
                      <p className="text-xs font-medium text-foreground">创建时间</p>
                      <p className="mt-1">{formatDateTime(task.createdAt)}</p>
                    </div>
                    <div>
                      <p className="text-xs font-medium text-foreground">完成时间</p>
                      <p className="mt-1">{formatDateTime(task.finishedAt)}</p>
                    </div>
                  </div>

                  {task.status === "failed" && task.failReason ? (
                    <div className="rounded-2xl bg-destructive/5 px-3 py-3 text-sm text-destructive break-words">失败原因：{task.failReason}</div>
                  ) : null}
                  {task.status === "succeeded" && task.resultSummary ? (
                    <div className="rounded-2xl bg-primary/5 px-3 py-3 text-sm text-muted-foreground">结果说明：{task.resultSummary}</div>
                  ) : null}
                </CardContent>

                <CardFooter className="justify-end border-border/60 bg-transparent">
                  <Button type="button" variant="destructive" className="rounded-xl" onClick={() => setPendingTask(task)}>
                    <Trash2 className="size-4" />
                    删除任务
                  </Button>
                </CardFooter>
              </Card>
            ))}
          </div>
        </CardContent>
        <CardFooter className="justify-between gap-3 border-border/60 bg-background/80 backdrop-blur-sm max-sm:flex-col">
          <p className="text-sm text-muted-foreground">
            第 {pagination.page} / {totalPages} 页
          </p>
          <div className="flex gap-2">
            <Button type="button" variant="outline" onClick={() => void loadTasks(pagination.page - 1, statusFilter, searchKeyword)} disabled={isLoading || pagination.page <= 1}>
              上一页
            </Button>
            <Button type="button" variant="outline" onClick={() => void loadTasks(pagination.page + 1, statusFilter, searchKeyword)} disabled={isLoading || pagination.page >= totalPages}>
              下一页
            </Button>
          </div>
        </CardFooter>
      </Card>

      <Dialog open={!!pendingTask} onOpenChange={(open) => (!open && !isDeleting ? setPendingTask(null) : undefined)}>
        <DialogContent className="max-w-md" showCloseButton={!isDeleting}>
          <DialogHeader>
            <DialogTitle>确认删除该任务？</DialogTitle>
            <DialogDescription>
              {pendingTask ? `删除任务 ${pendingTask.taskNo} 后，该记录会从管理列表中移除。此操作不可继续在管理端查看，请确认是否继续。` : "请确认是否继续。"}
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setPendingTask(null)} disabled={isDeleting}>
              取消
            </Button>
            <Button type="button" variant="destructive" onClick={() => void handleDeleteTask()} disabled={isDeleting}>
              {isDeleting ? <LoaderCircle className="size-4 animate-spin" /> : <Trash2 className="size-4" />}
              确认删除
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}