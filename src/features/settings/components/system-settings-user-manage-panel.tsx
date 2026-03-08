import { useCallback, useEffect, useMemo, useState } from "react"
import { Ban, LoaderCircle, RefreshCw, ShieldCheck } from "lucide-react"
import { toast } from "sonner"

import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { getTryOnUserManageList, updateTryOnUserDisabled } from "@/features/virtual-try-on/api/try-on"
import type { TryOnUserManageItem } from "@/features/virtual-try-on/types"

function formatDateTime(value: string) {
  return value?.trim() || "—"
}

function getUserFallback(user: Pick<TryOnUserManageItem, "name" | "email">) {
  return (user.name || user.email || "U").trim().slice(0, 1).toUpperCase()
}

export function SystemSettingsUserManagePanel() {
  const [users, setUsers] = useState<TryOnUserManageItem[]>([])
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [pendingUser, setPendingUser] = useState<TryOnUserManageItem | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)

  const disabledCount = useMemo(() => users.filter((item) => item.isDisabled).length, [users])

  const loadUsers = useCallback(async () => {
    setIsLoading(true)
    setError(null)

    try {
      const response = await getTryOnUserManageList()
      setUsers(response.list ?? [])
    } catch (error) {
      setUsers([])
      setError(error instanceof Error ? error.message : "读取用户管理列表失败，请稍后重试")
    } finally {
      setIsLoading(false)
    }
  }, [])

  useEffect(() => {
    void loadUsers()
  }, [loadUsers])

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
      await loadUsers()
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
            <CardDescription>
              共 {users.length} 个用户，其中 {disabledCount} 个处于禁用状态。
            </CardDescription>
          </div>
          <Button type="button" variant="outline" className="rounded-xl" onClick={() => void loadUsers()} disabled={isLoading}>
            {isLoading ? <LoaderCircle className="size-4 animate-spin" /> : <RefreshCw className="size-4" />}
            刷新列表
          </Button>
        </CardHeader>
        <CardContent className="space-y-4">
          {isLoading ? <p className="text-sm text-muted-foreground">正在读取用户列表...</p> : null}
          {error ? <p className="text-sm text-destructive">{error}</p> : null}
          {!isLoading && users.length === 0 ? (
            <div className="rounded-2xl bg-muted/40 px-4 py-8 text-center text-sm text-muted-foreground">
              暂无可展示的用户数据。
            </div>
          ) : null}

          <div className="grid gap-4 xl:grid-cols-2">
            {users.map((user) => (
              <Card key={user.uuid} className="rounded-3xl border-border/60 bg-background/80 shadow-none">
                <CardHeader className="gap-3 sm:flex-row sm:items-start sm:justify-between">
                  <div className="flex min-w-0 items-start gap-3">
                    <Avatar size="lg">
                      <AvatarImage src={user.avatar || undefined} alt={user.name || user.email} />
                      <AvatarFallback>{getUserFallback(user)}</AvatarFallback>
                    </Avatar>
                    <div className="min-w-0 space-y-1">
                      <CardTitle className="truncate">{user.name || "未命名用户"}</CardTitle>
                      <CardDescription className="truncate">{user.email || "未提供邮箱"}</CardDescription>
                      <p className="truncate text-xs text-muted-foreground">UUID: {user.uuid}</p>
                    </div>
                  </div>
                  <div className="flex flex-wrap items-center gap-2">
                    <Badge className={user.isDisabled ? "bg-destructive/10 text-destructive" : "bg-emerald-500/10 text-emerald-600"}>
                      {user.isDisabled ? <Ban className="size-3.5" /> : <ShieldCheck className="size-3.5" />}
                      {user.isDisabled ? "已禁用" : "已启用"}
                    </Badge>
                    <Badge variant="secondary">生成记录 {user.taskCount}</Badge>
                  </div>
                </CardHeader>
                <CardContent className="grid gap-3 text-sm text-muted-foreground sm:grid-cols-2">
                  <div>
                    <p className="text-xs font-medium text-foreground">创建时间</p>
                    <p className="mt-1">{formatDateTime(user.createdAt)}</p>
                  </div>
                  <div>
                    <p className="text-xs font-medium text-foreground">更新时间</p>
                    <p className="mt-1">{formatDateTime(user.updatedAt)}</p>
                  </div>
                </CardContent>
                <CardFooter className="justify-end border-border/60 bg-transparent">
                  <Button
                    type="button"
                    variant={user.isDisabled ? "outline" : "destructive"}
                    className="rounded-xl"
                    onClick={() => setPendingUser(user)}
                  >
                    {user.isDisabled ? <ShieldCheck className="size-4" /> : <Ban className="size-4" />}
                    {user.isDisabled ? "启用用户" : "禁用用户"}
                  </Button>
                </CardFooter>
              </Card>
            ))}
          </div>
        </CardContent>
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