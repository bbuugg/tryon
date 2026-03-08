import { useCallback, useEffect, useMemo, useState } from "react"
import { Ban, LoaderCircle, RefreshCw, ShieldCheck } from "lucide-react"
import { toast } from "sonner"

import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Spinner } from "@/components/ui/spinner"
import { getTryOnUserManageList, updateTryOnUserDisabled } from "@/features/virtual-try-on/api/try-on"
import type { TryOnUserManageItem } from "@/features/virtual-try-on/types"
import { cn } from "@/lib/utils"

function formatDateTime(value: string) {
  return value?.trim() || "—"
}

function getUserFallback(user: Pick<TryOnUserManageItem, "name" | "email">) {
  return (user.name || user.email || "U").trim().slice(0, 1).toUpperCase()
}

const PAGE_SIZE = 12

export function SystemSettingsUserManagePanel() {
  const [users, setUsers] = useState<TryOnUserManageItem[]>([])
  const [pagination, setPagination] = useState({ page: 1, pageSize: PAGE_SIZE, total: 0 })
  const [searchKeyword, setSearchKeyword] = useState("")
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [pendingUser, setPendingUser] = useState<TryOnUserManageItem | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)

  const totalPages = useMemo(() => Math.max(1, Math.ceil(pagination.total / Math.max(pagination.pageSize, 1))), [pagination.pageSize, pagination.total])
  const disabledCount = useMemo(() => users.filter((item) => item.isDisabled).length, [users])

  const loadUsers = useCallback(async (targetPage = 1, targetKeyword = searchKeyword) => {
    const safePage = Math.max(1, targetPage)
    const effectiveKeyword = targetKeyword.trim() || undefined

    setIsLoading(true)
    setError(null)

    try {
      const response = await getTryOnUserManageList(safePage, pagination.pageSize, effectiveKeyword)
      const nextTotalPages = Math.max(1, Math.ceil(response.total / Math.max(response.pageSize, 1)))

      if (response.total > 0 && response.list.length === 0 && safePage > nextTotalPages) {
        const fallback = await getTryOnUserManageList(nextTotalPages, response.pageSize, effectiveKeyword)
        setUsers(fallback.list ?? [])
        setPagination({ page: fallback.page, pageSize: fallback.pageSize, total: fallback.total })
        return
      }

      setUsers(response.list ?? [])
      setPagination({ page: response.page, pageSize: response.pageSize, total: response.total })
    } catch (error) {
      setUsers([])
      setError(error instanceof Error ? error.message : "读取用户管理列表失败，请稍后重试")
    } finally {
      setIsLoading(false)
    }
  }, [pagination.pageSize, searchKeyword])

  useEffect(() => {
    void loadUsers(1, searchKeyword)
  }, [loadUsers, searchKeyword])

  const handleConfirmToggle = async () => {
    if (!pendingUser) {
      return
    }

    setIsSubmitting(true)

    try {
      await updateTryOnUserDisabled({
        userUuid: pendingUser.uuid,
        isDisabled: pendingUser.isDisabled ? 0 : 1,
      })

      const successMessage = pendingUser.isDisabled ? "用户已启用" : "用户已禁用"
      toast.success(successMessage)
      setPendingUser(null)
      await loadUsers(pagination.page, searchKeyword)
    } catch (error) {
      const message = error instanceof Error ? error.message : "更新用户禁用状态失败，请稍后重试"
      toast.error(message)
      setError(message)
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <>
      <Card className="rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
        <CardHeader className="gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <CardTitle>用户列表</CardTitle>
            <CardDescription>共 {pagination.total} 个用户，支持按姓名 / 邮箱搜索并分页管理；当前页禁用 {disabledCount} 个用户。</CardDescription>
          </div>
          <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row">
            <Input
              value={searchKeyword}
              onChange={(event) => setSearchKeyword(event.target.value)}
              placeholder="搜索姓名 / 邮箱"
              className="h-9 w-full rounded-xl sm:w-[260px]"
            />
            <Button type="button" variant="outline" className="rounded-xl" onClick={() => void loadUsers(pagination.page, searchKeyword)} disabled={isLoading}>
              {isLoading ? <LoaderCircle className="size-4 animate-spin" /> : <RefreshCw className="size-4" />}
              刷新列表
            </Button>
          </div>
        </CardHeader>
        <CardContent className="space-y-4">
          {isLoading ? (
            <div className="flex items-center gap-2 text-sm text-muted-foreground">
              <Spinner className="size-4 text-muted-foreground" />
              <span>正在读取用户列表...</span>
            </div>
          ) : null}
          {error ? <p className="text-sm text-destructive">{error}</p> : null}
          {!isLoading && users.length === 0 ? (
            <div className="rounded-2xl bg-muted/40 px-4 py-8 text-center text-sm text-muted-foreground">
              {searchKeyword.trim() ? "未找到匹配的用户。" : "暂无可展示的用户数据。"}
            </div>
          ) : null}

          {users.length > 0 ? (
            <div className="overflow-hidden rounded-2xl border border-border/60 bg-background/80">
              {users.map((user, index) => (
                <div
                  key={user.uuid}
                  className={cn(
                    "flex flex-col gap-4 px-4 py-4 lg:flex-row lg:items-center lg:justify-between",
                    index < users.length - 1 ? "border-b border-border/60" : undefined,
                  )}
                >
                  <div className="flex min-w-0 flex-1 items-center gap-3">
                    <Avatar size="lg">
                      <AvatarImage src={user.avatar || undefined} alt={user.name || user.email} />
                      <AvatarFallback>{getUserFallback(user)}</AvatarFallback>
                    </Avatar>
                    <div className="min-w-0 flex-1 space-y-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <p className="truncate text-sm font-semibold text-foreground">{user.name || "未命名用户"}</p>
                        <Badge className={user.isDisabled ? "bg-destructive/10 text-destructive" : "bg-emerald-500/10 text-emerald-600"}>
                          {user.isDisabled ? <Ban className="size-3.5" /> : <ShieldCheck className="size-3.5" />}
                          {user.isDisabled ? "已禁用" : "已启用"}
                        </Badge>
                        <Badge variant="secondary">生成记录 {user.taskCount}</Badge>
                      </div>
                      <p className="truncate text-sm text-muted-foreground">{user.email || "未提供邮箱"}</p>
                      <p className="truncate text-xs text-muted-foreground">UUID: {user.uuid}</p>
                    </div>
                  </div>

                  <div className="grid gap-3 text-sm text-muted-foreground sm:grid-cols-2 lg:min-w-[280px] lg:max-w-[320px] lg:flex-1">
                    <div>
                      <p className="text-xs font-medium text-foreground">创建时间</p>
                      <p className="mt-1">{formatDateTime(user.createdAt)}</p>
                    </div>
                    <div>
                      <p className="text-xs font-medium text-foreground">更新时间</p>
                      <p className="mt-1">{formatDateTime(user.updatedAt)}</p>
                    </div>
                  </div>

                  <div className="flex justify-end lg:w-[120px] lg:flex-none">
                    <Button
                      type="button"
                      variant={user.isDisabled ? "outline" : "destructive"}
                      className="rounded-xl"
                      onClick={() => setPendingUser(user)}
                    >
                      {user.isDisabled ? <ShieldCheck className="size-4" /> : <Ban className="size-4" />}
                      {user.isDisabled ? "启用用户" : "禁用用户"}
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          ) : null}
        </CardContent>
        <CardFooter className="justify-between gap-3 border-border/60 bg-background/80 backdrop-blur-sm max-sm:flex-col">
          <p className="text-sm text-muted-foreground">
            第 {pagination.page} / {totalPages} 页
          </p>
          <div className="flex gap-2">
            <Button type="button" variant="outline" onClick={() => void loadUsers(pagination.page - 1, searchKeyword)} disabled={isLoading || pagination.page <= 1}>
              上一页
            </Button>
            <Button type="button" variant="outline" onClick={() => void loadUsers(pagination.page + 1, searchKeyword)} disabled={isLoading || pagination.page >= totalPages}>
              下一页
            </Button>
          </div>
        </CardFooter>
      </Card>

      <Dialog open={!!pendingUser} onOpenChange={(open) => (!open && !isSubmitting ? setPendingUser(null) : undefined)}>
        <DialogContent className="max-w-md" showCloseButton={!isSubmitting}>
          <DialogHeader>
            <DialogTitle>{pendingUser?.isDisabled ? "确认启用该用户？" : "确认禁用该用户？"}</DialogTitle>
            <DialogDescription>
              {pendingUser
                ? `${pendingUser.name || pendingUser.email || "该用户"} ${pendingUser.isDisabled ? "启用后可继续上传素材、生成任务并查看个人记录。" : "禁用后将无法继续上传素材、创建任务或访问受保护业务接口。"}`
                : "请确认是否继续。"}
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setPendingUser(null)} disabled={isSubmitting}>
              取消
            </Button>
            <Button type="button" variant={pendingUser?.isDisabled ? "default" : "destructive"} onClick={() => void handleConfirmToggle()} disabled={isSubmitting}>
              {isSubmitting ? <LoaderCircle className="size-4 animate-spin" /> : pendingUser?.isDisabled ? <ShieldCheck className="size-4" /> : <Ban className="size-4" />}
              {pendingUser?.isDisabled ? "确认启用" : "确认禁用"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}