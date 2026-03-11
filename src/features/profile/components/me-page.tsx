import { useCallback, useEffect, useMemo, useState } from "react"

import { Coins, Copy, ExternalLink, Gift, Link2, LoaderCircle, LogIn, PackageOpen, RefreshCw, ShieldCheck, Trash2, Users, WalletCards } from "lucide-react"
import { Link, useLocation } from "react-router"
import { toast } from "sonner"

import { createPassportLoginUrl } from "@/app/navigation"
import { PhotoPreview } from "@/components/photo-preview"
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Spinner } from "@/components/ui/spinner"
import { getRedirectUriWithoutInviteCode } from "@/features/auth/lib/invite"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useSessionStore } from "@/features/auth/store/session-store"
import { deleteTryOnTask, getMyWalletLedgerList, getTryOnTaskList, resolveTryOnFileUrl } from "@/features/virtual-try-on/api/try-on"
import type { TryOnTaskListItem, TryOnWalletBizType, TryOnWalletChangeType, TryOnWalletDirection, TryOnWalletLedgerItem } from "@/features/virtual-try-on/types"
import { cn } from "@/lib/utils"

const WORKS_PAGE_SIZE = 6
const LEDGER_PAGE_SIZE = 10

type PaginationState = {
  page: number
  pageSize: number
  total: number
}

type MeTabValue = "works" | "ledger"

function getUserFallback(name?: string, email?: string) {
  return (name || email || "U").trim().slice(0, 1).toUpperCase()
}

function getTaskStatusText(status: TryOnTaskListItem["status"]) {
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

function getTaskStatusClassName(status: TryOnTaskListItem["status"]) {
  if (status === "succeeded") {
    return "bg-primary/12 text-primary"
  }
  if (status === "failed") {
    return "bg-destructive/12 text-destructive"
  }
  return "bg-secondary text-secondary-foreground"
}

function getWalletChangeTypeText(changeType: TryOnWalletChangeType) {
  switch (changeType) {
    case "admin_adjust":
      return "管理员调整"
    case "invite_reward":
      return "邀请奖励"
    case "task_deduct":
      return "试衣扣费"
    case "task_refund":
      return "任务退款"
    case "register_bonus":
      return "注册赠送"
  }
}

function getWalletDirectionText(direction: TryOnWalletDirection) {
  return direction === "credit" ? "收入" : "支出"
}

function getWalletBizTypeText(bizType: TryOnWalletBizType) {
  switch (bizType) {
    case "admin_adjust":
      return "管理员操作"
    case "invite_reward":
      return "邀请奖励"
    case "try_on_task":
      return "试衣任务"
    case "register_bonus":
      return "注册奖励"
  }
}

function getLedgerAmountText(item: TryOnWalletLedgerItem) {
  return `${item.direction === "credit" ? "+" : "-"}${item.amount}`
}

function getTaskPreviewUrl(task: TryOnTaskListItem) {
  return resolveTryOnFileUrl(task.resultImageUrl || task.modelImageUrl || task.garmentImageUrl)
}

type PaginationFooterProps = {
  page: number
  totalPages: number
  isLoading: boolean
  onPrevious: () => void
  onNext: () => void
}

function PaginationFooter({ page, totalPages, isLoading, onPrevious, onNext }: PaginationFooterProps) {
  return (
    <CardFooter className="justify-between gap-3 border-border/60 bg-background/80 backdrop-blur-sm max-sm:flex-col">
      <p className="text-sm text-muted-foreground">
        第 {page} / {totalPages} 页
      </p>
      <div className="flex gap-2">
        <Button type="button" variant="outline" onClick={onPrevious} disabled={isLoading || page <= 1}>
          上一页
        </Button>
        <Button type="button" variant="outline" onClick={onNext} disabled={isLoading || page >= totalPages}>
          下一页
        </Button>
      </div>
    </CardFooter>
  )
}

export function MePage() {
  const location = useLocation()
  const { sessionUser, isLoggedIn, isRoot, isDisabled, isSessionLoading, sessionError, refreshSession } = useSessionStore()
  const [activeTab, setActiveTab] = useState<MeTabValue>("works")
  const [works, setWorks] = useState<TryOnTaskListItem[]>([])
  const [worksPagination, setWorksPagination] = useState<PaginationState>({ page: 1, pageSize: WORKS_PAGE_SIZE, total: 0 })
  const [ledgerItems, setLedgerItems] = useState<TryOnWalletLedgerItem[]>([])
  const [ledgerPagination, setLedgerPagination] = useState<PaginationState>({ page: 1, pageSize: LEDGER_PAGE_SIZE, total: 0 })
  const [isWorksLoading, setIsWorksLoading] = useState(false)
  const [worksError, setWorksError] = useState<string | null>(null)
  const [pendingDeleteTask, setPendingDeleteTask] = useState<TryOnTaskListItem | null>(null)
  const [isDeletingTask, setIsDeletingTask] = useState(false)
  const [isLedgerLoading, setIsLedgerLoading] = useState(false)
  const [ledgerError, setLedgerError] = useState<string | null>(null)
  const [isRefreshing, setIsRefreshing] = useState(false)

  const worksTotalPages = useMemo(
    () => Math.max(1, Math.ceil(worksPagination.total / Math.max(worksPagination.pageSize, 1))),
    [worksPagination.pageSize, worksPagination.total]
  )
  const ledgerTotalPages = useMemo(
    () => Math.max(1, Math.ceil(ledgerPagination.total / Math.max(ledgerPagination.pageSize, 1))),
    [ledgerPagination.pageSize, ledgerPagination.total]
  )

  const redirectUri = getRedirectUriWithoutInviteCode(location.pathname, location.search, location.hash, { absolute: true })
  const loginUrl = createPassportLoginUrl(redirectUri)

  const handleCopy = useCallback(async (value: string, successMessage: string) => {
    if (!value) {
      toast.error("暂无可复制内容")
      return
    }

    try {
      await navigator.clipboard.writeText(value)
      toast.success(successMessage)
    } catch {
      toast.error("复制失败，请稍后重试")
    }
  }, [])

  const loadWorks = useCallback(async (targetPage = 1) => {
    const safePage = Math.max(1, targetPage)
    setIsWorksLoading(true)
    setWorksError(null)

    try {
      const response = await getTryOnTaskList(safePage, WORKS_PAGE_SIZE)
      const nextTotalPages = Math.max(1, Math.ceil(response.total / Math.max(response.pageSize, 1)))

      if (response.total > 0 && response.list.length === 0 && safePage > nextTotalPages) {
        const fallback = await getTryOnTaskList(nextTotalPages, response.pageSize)
        setWorks(fallback.list ?? [])
        setWorksPagination({ page: fallback.page, pageSize: fallback.pageSize, total: fallback.total })
        return
      }

      setWorks(response.list ?? [])
      setWorksPagination({ page: response.page, pageSize: response.pageSize, total: response.total })
    } catch (error) {
      setWorks([])
      setWorksError(error instanceof Error ? error.message : "读取我的作品失败，请稍后重试")
    } finally {
      setIsWorksLoading(false)
    }
  }, [])

  const loadLedger = useCallback(async (targetPage = 1) => {
    const safePage = Math.max(1, targetPage)
    setIsLedgerLoading(true)
    setLedgerError(null)

    try {
      const response = await getMyWalletLedgerList(safePage, LEDGER_PAGE_SIZE)
      const nextTotalPages = Math.max(1, Math.ceil(response.total / Math.max(response.pageSize, 1)))

      if (response.total > 0 && response.list.length === 0 && safePage > nextTotalPages) {
        const fallback = await getMyWalletLedgerList(nextTotalPages, response.pageSize)
        setLedgerItems(fallback.list ?? [])
        setLedgerPagination({ page: fallback.page, pageSize: fallback.pageSize, total: fallback.total })
        return
      }

      setLedgerItems(response.list ?? [])
      setLedgerPagination({ page: response.page, pageSize: response.pageSize, total: response.total })
    } catch (error) {
      setLedgerItems([])
      setLedgerError(error instanceof Error ? error.message : "读取积分流水失败，请稍后重试")
    } finally {
      setIsLedgerLoading(false)
    }
  }, [])

  const handleRefresh = useCallback(async () => {
    if (!isLoggedIn) {
      return
    }

    setIsRefreshing(true)
    try {
      await refreshSession()
      await Promise.all([
        loadWorks(worksPagination.page),
        loadLedger(ledgerPagination.page),
      ])
    } finally {
      setIsRefreshing(false)
    }
  }, [isLoggedIn, ledgerPagination.page, loadLedger, loadWorks, refreshSession, worksPagination.page])

  const handleDeleteWork = useCallback(async () => {
    if (!pendingDeleteTask) {
      return
    }

    setIsDeletingTask(true)

    try {
      await deleteTryOnTask(pendingDeleteTask.taskNo)
      toast.success("作品已删除")
      setPendingDeleteTask(null)
      await loadWorks(worksPagination.page)
    } catch (error) {
      const message = error instanceof Error ? error.message : "删除作品失败，请稍后重试"
      setWorksError(message)
      toast.error(message)
    } finally {
      setIsDeletingTask(false)
    }
  }, [loadWorks, pendingDeleteTask, worksPagination.page])

  useEffect(() => {
    if (isSessionLoading || !isLoggedIn) {
      return
    }

    void refreshSession()
  }, [isLoggedIn, isSessionLoading, refreshSession])

  useEffect(() => {
    if (isSessionLoading || !isLoggedIn) {
      return
    }

    void loadWorks(worksPagination.page)
  }, [isLoggedIn, isSessionLoading, loadWorks, worksPagination.page])

  useEffect(() => {
    if (isSessionLoading || !isLoggedIn) {
      return
    }

    void loadLedger(ledgerPagination.page)
  }, [isLoggedIn, isSessionLoading, ledgerPagination.page, loadLedger])

  if (isSessionLoading) {
    return (
      <Card className="rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
        <CardContent className="flex min-h-[280px] items-center justify-center gap-2 text-sm text-muted-foreground">
          <Spinner className="size-4 text-muted-foreground" />
          正在同步当前登录信息...
        </CardContent>
      </Card>
    )
  }

  if (!isLoggedIn || !sessionUser) {
    return (
      <Card className="rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
        <CardHeader>
          <CardTitle>登录后查看我的页面</CardTitle>
          <CardDescription>
            你可以在这里查看自己的账号信息、试衣作品，以及积分流水记录。
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-3 text-sm text-muted-foreground">
          <p>{sessionError || "当前未检测到有效登录态。"}</p>
          <Button type="button" className="rounded-xl" onClick={() => window.location.assign(loginUrl)}>
            <LogIn className="size-4" />
            去登录
          </Button>
        </CardContent>
      </Card>
    )
  }

  return (
    <div className="space-y-6">
      <Card className="rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
        <CardHeader className="gap-4 lg:flex-row lg:items-start lg:justify-between">
          <div className="flex min-w-0 items-center gap-4">
            <Avatar className="size-16 bg-primary/10 text-xl" size="lg">
              <AvatarImage src={sessionUser.avatar || undefined} alt={sessionUser.name || sessionUser.email} />
              <AvatarFallback className="bg-primary/10 text-primary">
                {getUserFallback(sessionUser.name, sessionUser.email)}
              </AvatarFallback>
            </Avatar>
            <div className="min-w-0 space-y-2">
              <div className="flex flex-wrap items-center gap-2">
                <CardTitle className="truncate text-2xl">{sessionUser.name || "未设置昵称"}</CardTitle>
                {isRoot ? (
                  <Badge className="bg-emerald-500/10 text-emerald-600">
                    <ShieldCheck className="size-3.5" />
                    Root
                  </Badge>
                ) : null}
                {isDisabled ? <Badge variant="destructive">账号已禁用</Badge> : null}
              </div>
              <CardDescription className="break-all text-sm">{sessionUser.email || "未提供邮箱"}</CardDescription>
              <div className="flex flex-wrap items-center gap-2">
                <Badge variant="outline">UUID: {sessionUser.uuid}</Badge>
                <Badge className="border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-400/30 dark:bg-amber-500/10 dark:text-amber-300">
                  <Coins className="size-3.5" />
                  当前积分 {sessionUser.points}
                </Badge>
              </div>
            </div>
          </div>

          <div className="flex flex-wrap gap-2">
            <Button type="button" variant="outline" className="rounded-xl" onClick={() => void handleRefresh()} disabled={isRefreshing || isWorksLoading || isLedgerLoading}>
              {isRefreshing ? <Spinner className="size-4 text-current" /> : <RefreshCw className="size-4" />}
              刷新信息
            </Button>
          </div>
        </CardHeader>
      </Card>

      <Card className="rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
        <CardHeader className="gap-3">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div className="space-y-1">
              <CardTitle>邀请中心</CardTitle>
              <CardDescription>普通注册赠送 500 积分；通过邀请链接注册可获得 1000 积分；邀请人每成功邀请 1 人可获得 500 积分。</CardDescription>
            </div>
            <Badge variant="secondary" className="gap-1.5">
              <Users className="size-3.5" />
              已邀请 {sessionUser.inviteCount} 人
            </Badge>
          </div>
        </CardHeader>
        <CardContent className="grid gap-4 lg:grid-cols-2">
          <div className="rounded-2xl border border-border/60 bg-background/80 p-4">
            <div className="flex items-start justify-between gap-3">
              <div className="space-y-2">
                <p className="text-sm font-medium text-foreground">我的邀请码</p>
                <p className="break-all font-mono text-sm text-muted-foreground">{sessionUser.inviteCode || "暂未生成"}</p>
              </div>
              <Button type="button" variant="outline" size="sm" className="rounded-xl" onClick={() => void handleCopy(sessionUser.inviteCode, "邀请码已复制")} disabled={!sessionUser.inviteCode}>
                <Copy className="size-4" />
                复制
              </Button>
            </div>
          </div>

          <div className="rounded-2xl border border-border/60 bg-background/80 p-4">
            <div className="flex items-start justify-between gap-3">
              <div className="space-y-2 min-w-0">
                <p className="text-sm font-medium text-foreground">邀请链接</p>
                <p className="break-all text-sm text-muted-foreground">{sessionUser.inviteLink || "暂未生成"}</p>
              </div>
              <Button type="button" variant="outline" size="sm" className="rounded-xl" onClick={() => void handleCopy(sessionUser.inviteLink, "邀请链接已复制")} disabled={!sessionUser.inviteLink}>
                <Link2 className="size-4" />
                复制
              </Button>
            </div>
          </div>

          <div className="rounded-2xl border border-border/60 bg-background/80 p-4 lg:col-span-2">
            <div className="grid gap-3 md:grid-cols-3">
              <div className="space-y-1">
                <p className="text-xs font-medium text-foreground">邀请奖励规则</p>
                <p className="text-sm text-muted-foreground">普通注册可获得 500 积分；被邀请用户注册可获得 1000 积分；邀请人每成功邀请 1 人可获得 500 积分。</p>
              </div>
              <div className="space-y-1">
                <p className="text-xs font-medium text-foreground">当前邀请人数</p>
                <p className="text-sm text-muted-foreground">累计成功邀请 {sessionUser.inviteCount} 人</p>
              </div>
              <div className="space-y-1">
                <p className="text-xs font-medium text-foreground">我的邀请来源</p>
                <p className="break-all text-sm text-muted-foreground">{sessionUser.invitedBy || "当前账号未绑定邀请人"}</p>
              </div>
            </div>
            <div className="mt-4 flex flex-wrap items-center gap-2">
              <Badge variant="outline" className="gap-1.5">
                <Gift className="size-3.5" />
                普通注册 500
              </Badge>
              <Badge variant="outline" className="gap-1.5">
                <Link2 className="size-3.5" />
                邀请注册 1000
              </Badge>
              <Badge variant="outline" className="gap-1.5">
                <Users className="size-3.5" />
                邀请成功 500
              </Badge>
            </div>
          </div>
        </CardContent>
      </Card>

      <Tabs value={activeTab} onValueChange={(value) => setActiveTab(value as MeTabValue)} className="space-y-4">
        <TabsList className="max-w-md">
          <TabsTrigger value="works">
            <PackageOpen className="size-4" />
            我的作品
          </TabsTrigger>
          <TabsTrigger value="ledger">
            <WalletCards className="size-4" />
            积分流水
          </TabsTrigger>
        </TabsList>

        <TabsContent value="works">
          <Card className="rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
            <CardHeader>
              <CardTitle>我的作品</CardTitle>
              <CardDescription>共 {worksPagination.total} 条试衣记录，可直接跳转查看任务详情。</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              {isWorksLoading ? (
                <div className="flex items-center gap-2 text-sm text-muted-foreground">
                  <Spinner className="size-4 text-muted-foreground" />
                  正在读取我的作品...
                </div>
              ) : null}
              {worksError ? <p className="text-sm text-destructive">{worksError}</p> : null}
              {!isWorksLoading && works.length === 0 ? (
                <div className="rounded-2xl bg-muted/40 px-4 py-8 text-center text-sm text-muted-foreground">
                  你还没有试衣作品，先去上传人物图和服饰图生成第一条记录吧。
                </div>
              ) : null}
              {works.map((task) => {
                const previewUrl = getTaskPreviewUrl(task)

                return (
                  <div key={task.taskNo} className="grid gap-4 rounded-2xl border border-border/60 bg-background/80 p-4 md:grid-cols-[132px_minmax(0,1fr)_auto] md:items-center">
                    <div className="flex h-28 items-center justify-center overflow-hidden rounded-2xl bg-muted/45">
                      {previewUrl ? (
                        <PhotoPreview src={previewUrl}>
                          <button type="button" className="block h-full w-full cursor-zoom-in" aria-label="预览作品封面大图">
                            <img src={previewUrl} alt={task.prompt || task.taskNo} className="h-full w-full object-contain" />
                          </button>
                        </PhotoPreview>
                      ) : (
                        <PackageOpen className="size-6 text-muted-foreground" />
                      )}
                    </div>
                    <div className="min-w-0 space-y-2">
                      <div className="flex flex-wrap items-center gap-2">
                        <p className="truncate text-sm font-semibold text-foreground">任务号：{task.taskNo}</p>
                        <Badge variant="secondary" className={cn("shrink-0 border-transparent", getTaskStatusClassName(task.status))}>
                          {getTaskStatusText(task.status)}
                        </Badge>
                        {task.isPublic ? <Badge variant="outline">已公开</Badge> : null}
                      </div>
                      <p className="line-clamp-2 text-sm text-muted-foreground">{task.prompt || "未填写描述"}</p>
                      <div className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
                        <span>创建时间：{task.createdAt || "—"}</span>
                        <span>完成时间：{task.finishedAt || "—"}</span>
                        <span>模型：{task.modelKey || "—"}</span>
                      </div>
                      {task.status === "failed" && task.failReason ? (
                        <p className="text-xs text-destructive">失败原因：{task.failReason}</p>
                      ) : task.resultSummary ? (
                        <p className="line-clamp-2 text-xs text-muted-foreground">结果摘要：{task.resultSummary}</p>
                      ) : null}
                    </div>
                    <div className="flex flex-wrap gap-2 md:justify-end">
                      <Button asChild type="button" variant="outline" className="rounded-xl">
                        <Link to={`/try-on/${task.taskNo}`}>
                          <ExternalLink className="size-4" />
                          查看详情
                        </Link>
                      </Button>
                      <Button type="button" variant="destructive" className="rounded-xl" onClick={() => setPendingDeleteTask(task)}>
                        <Trash2 className="size-4" />
                        删除
                      </Button>
                    </div>
                  </div>
                )
              })}
            </CardContent>
            <PaginationFooter
              page={worksPagination.page}
              totalPages={worksTotalPages}
              isLoading={isWorksLoading}
              onPrevious={() => setWorksPagination((current) => ({ ...current, page: Math.max(1, current.page - 1) }))}
              onNext={() => setWorksPagination((current) => ({ ...current, page: Math.min(worksTotalPages, current.page + 1) }))}
            />
          </Card>
        </TabsContent>

        <TabsContent value="ledger">
          <Card className="rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
            <CardHeader>
              <CardTitle>积分流水</CardTitle>
              <CardDescription>共 {ledgerPagination.total} 条积分变动记录，包含管理员调整、试衣扣费与退款等信息。</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              {isLedgerLoading ? (
                <div className="flex items-center gap-2 text-sm text-muted-foreground">
                  <Spinner className="size-4 text-muted-foreground" />
                  正在读取积分流水...
                </div>
              ) : null}
              {ledgerError ? <p className="text-sm text-destructive">{ledgerError}</p> : null}
              {!isLedgerLoading && ledgerItems.length === 0 ? (
                <div className="rounded-2xl bg-muted/40 px-4 py-8 text-center text-sm text-muted-foreground">
                  暂无积分流水记录，后续积分变动会展示在这里。
                </div>
              ) : null}
              {ledgerItems.map((item) => (
                <div key={`${item.orderNo}-${item.createdAt}`} className="rounded-2xl border border-border/60 bg-background/80 p-4">
                  <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                    <div className="min-w-0 space-y-2">
                      <div className="flex flex-wrap items-center gap-2">
                        <Badge variant="secondary">{getWalletChangeTypeText(item.changeType)}</Badge>
                        <Badge variant="outline">{getWalletBizTypeText(item.bizType)}</Badge>
                        <Badge className={item.direction === "credit" ? "bg-emerald-500/10 text-emerald-600" : "bg-slate-500/10 text-slate-700 dark:text-slate-200"}>
                          {getWalletDirectionText(item.direction)}
                        </Badge>
                      </div>
                      <p className="break-all text-xs text-muted-foreground">订单号：{item.orderNo || "—"}</p>
                      {item.bizId ? <p className="break-all text-xs text-muted-foreground">业务编号：{item.bizId}</p> : null}
                    </div>
                    <p className={cn("text-lg font-semibold", item.direction === "credit" ? "text-emerald-600" : "text-foreground")}>
                      {getLedgerAmountText(item)}
                    </p>
                  </div>
                  <div className="mt-4 grid gap-3 text-sm text-muted-foreground sm:grid-cols-3">
                    <div>
                      <p className="text-xs font-medium text-foreground">变动前余额</p>
                      <p className="mt-1">{item.balanceBefore}</p>
                    </div>
                    <div>
                      <p className="text-xs font-medium text-foreground">变动后余额</p>
                      <p className="mt-1">{item.balanceAfter}</p>
                    </div>
                    <div>
                      <p className="text-xs font-medium text-foreground">时间</p>
                      <p className="mt-1">{item.createdAt || "—"}</p>
                    </div>
                  </div>
                </div>
              ))}
            </CardContent>
            <PaginationFooter
              page={ledgerPagination.page}
              totalPages={ledgerTotalPages}
              isLoading={isLedgerLoading}
              onPrevious={() => setLedgerPagination((current) => ({ ...current, page: Math.max(1, current.page - 1) }))}
              onNext={() => setLedgerPagination((current) => ({ ...current, page: Math.min(ledgerTotalPages, current.page + 1) }))}
            />
          </Card>
        </TabsContent>
      </Tabs>

      <Dialog open={!!pendingDeleteTask} onOpenChange={(open) => (!open && !isDeletingTask ? setPendingDeleteTask(null) : undefined)}>
        <DialogContent className="max-w-md" showCloseButton={!isDeletingTask}>
          <DialogHeader>
            <DialogTitle>确认删除这条作品记录？</DialogTitle>
            <DialogDescription>
              {pendingDeleteTask ? `删除任务 ${pendingDeleteTask.taskNo} 后，它会从“我的作品”中移除，同时历史记录里也将不再展示。请确认是否继续。` : "请确认是否继续。"}
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setPendingDeleteTask(null)} disabled={isDeletingTask}>
              取消
            </Button>
            <Button type="button" variant="destructive" onClick={() => void handleDeleteWork()} disabled={isDeletingTask}>
              {isDeletingTask ? <LoaderCircle className="size-4 animate-spin" /> : <Trash2 className="size-4" />}
              确认删除
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}