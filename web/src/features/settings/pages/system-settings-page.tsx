import { ArrowLeft, Layers3, LogIn, Settings2, ShieldAlert, ShieldCheck, UserRound } from "lucide-react"
import { Link, NavLink, useLocation } from "react-router"

import { createPassportLoginUrl } from "@/app/navigation"
import { getRedirectUriWithoutInviteCode } from "@/features/auth/lib/invite"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Spinner } from "@/components/ui/spinner"
import { useSessionStore } from "@/features/auth/store/session-store"
import { SystemSettingsModelConfigPanel } from "@/features/settings/components/system-settings-model-config-panel"
import { SystemSettingsTaskManagePanel } from "@/features/settings/components/system-settings-task-manage-panel"
import { SystemSettingsUserManagePanel } from "@/features/settings/components/system-settings-user-manage-panel"
import { cn } from "@/lib/utils"

const settingsMenuItems = [
  {
    key: "models",
    title: "模型配置",
    description: "维护服务商与模型的系统配置",
    href: "/settings/models",
    icon: Settings2,
    panelTitle: "模型配置",
    panelDescription: "新建模型前请先保存对应服务商。",
  },
  {
    key: "users",
    title: "用户管理",
    description: "查看用户信息、积分、生成记录数量与启禁用状态",
    href: "/settings/users",
    icon: UserRound,
    panelTitle: "用户管理",
    panelDescription: "查看用户基本信息、积分、生成记录数量，并支持启用 / 禁用账号状态。",
  },
  {
    key: "tasks",
    title: "任务管理",
    description: "查看用户生成任务卡片并支持删除",
    href: "/settings/tasks",
    icon: Layers3,
    panelTitle: "任务管理",
    panelDescription: "按卡片查看用户上传素材、提示词、风格、用户信息与任务状态，并支持删除任务。",
  },
] as const

export function SystemSettingsPage() {
  const { pathname, search, hash } = useLocation()
  const redirectURI = getRedirectUriWithoutInviteCode(pathname, search, hash) || "/settings/models"
  const currentItem =
    settingsMenuItems.find((item) => pathname === item.href || pathname.startsWith(`${item.href}/`)) ??
    settingsMenuItems[0]
  const CurrentIcon = currentItem.icon
  const { isLoggedIn, isRoot, isDisabled, isSessionLoading } = useSessionStore()

  if (isSessionLoading) {
    return (
      <div className="mx-auto flex min-h-[calc(100vh-10rem)] max-w-3xl items-center justify-center">
        <Card className="w-full rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
          <CardHeader>
            <div className="flex items-center gap-2 text-primary">
              <Spinner className="size-4" />
              <span className="text-sm font-medium">权限校验中</span>
            </div>
            <CardTitle>读取系统设置权限中</CardTitle>
            <CardDescription className="text-sm leading-6">正在同步当前登录态与 Root 权限，请稍候。</CardDescription>
          </CardHeader>
        </Card>
      </div>
    )
  }

  if (!isLoggedIn) {
    return (
      <div className="mx-auto flex min-h-[calc(100vh-10rem)] max-w-3xl items-center justify-center">
        <Card className="w-full rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
          <CardHeader>
            <div className="flex items-center gap-2 text-primary">
              <LogIn className="size-4" />
              <span className="text-sm font-medium">需要登录</span>
            </div>
            <CardTitle>登录后才能进入系统设置</CardTitle>
            <CardDescription className="text-sm leading-6">系统设置属于受保护页面，请先登录，再根据账号权限访问对应配置能力。</CardDescription>
          </CardHeader>
          <CardContent className="flex flex-wrap gap-3">
            <Button asChild className="rounded-xl">
              <a href={createPassportLoginUrl(redirectURI)}>
                <LogIn className="size-4" />
                去登录
              </a>
            </Button>
            <Button asChild variant="outline" className="rounded-xl">
              <Link to="/try-on">
                <ArrowLeft className="size-4" />
                返回 AI 试衣
              </Link>
            </Button>
          </CardContent>
        </Card>
      </div>
    )
  }

  if (!isRoot) {
    return (
      <div className="mx-auto flex min-h-[calc(100vh-10rem)] max-w-3xl items-center justify-center">
        <Card className="w-full rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
          <CardHeader>
            <div className="flex items-center gap-2 text-destructive">
              <ShieldAlert className="size-4" />
              <span className="text-sm font-medium">权限不足</span>
            </div>
            <CardTitle>当前账号无权访问系统设置</CardTitle>
            <CardDescription className="text-sm leading-6">这个页面仅对 Root 用户开放。你可以返回 AI 试衣页继续其他操作。</CardDescription>
          </CardHeader>
          <CardContent>
            <Button asChild variant="outline" className="rounded-xl">
              <Link to="/try-on">
                <ArrowLeft className="size-4" />
                返回 AI 试衣
              </Link>
            </Button>
          </CardContent>
        </Card>
      </div>
    )
  }

  if (isDisabled) {
    return (
      <div className="mx-auto flex min-h-[calc(100vh-10rem)] max-w-3xl items-center justify-center">
        <Card className="w-full rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
          <CardHeader>
            <div className="flex items-center gap-2 text-destructive">
              <ShieldAlert className="size-4" />
              <span className="text-sm font-medium">账号已禁用</span>
            </div>
            <CardTitle>当前账号暂不可访问系统设置</CardTitle>
            <CardDescription className="text-sm leading-6">
              当前账号已被禁用，如有需要请联系管理员处理后再继续访问系统设置。
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Button asChild variant="outline" className="rounded-xl">
              <Link to="/try-on">
                <ArrowLeft className="size-4" />
                返回 AI 试衣
              </Link>
            </Button>
          </CardContent>
        </Card>
      </div>
    )
  }

  return (
    <div className="mx-auto max-w-[1600px]">
      <div className="grid gap-4 xl:grid-cols-[260px_minmax(0,1fr)]">
        <Card className="h-fit rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)] xl:sticky xl:top-30">
          <CardHeader>
            <div className="flex items-center gap-2 text-primary">
              <Settings2 className="size-4" />
              <span className="text-sm font-medium">系统设置</span>
            </div>
            <CardTitle>设置菜单</CardTitle>
            <CardDescription>左侧选择设置模块，右侧维护对应的系统级配置内容。</CardDescription>
          </CardHeader>
          <CardContent className="space-y-1.5">
            {settingsMenuItems.map((item) => (
              <NavLink
                key={item.key}
                to={item.href}
                className={({ isActive }) =>
                  cn(
                    "flex items-start gap-3 rounded-2xl px-3 py-3 transition-colors",
                    isActive ? "bg-primary/10 text-primary" : "hover:bg-muted/70",
                  )
                }
              >
                <span className="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-xl bg-background/80 text-foreground shadow-sm">
                  <item.icon className="size-4" />
                </span>
                <span className="min-w-0">
                  <span className="block text-sm font-medium">{item.title}</span>
                  <span className="mt-1 block text-xs text-muted-foreground">{item.description}</span>
                </span>
              </NavLink>
            ))}
          </CardContent>
        </Card>

        <div className="min-w-0 space-y-4">
          <Card className="rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
            <CardHeader>
              <div className="flex flex-wrap items-center gap-2">
                <span className="flex size-10 items-center justify-center rounded-2xl bg-primary/10 text-primary">
                  <CurrentIcon className="size-5" />
                </span>
                <CardTitle className="text-2xl">{currentItem.panelTitle}</CardTitle>
                <Badge variant="secondary" className="bg-primary/10 text-primary">
                  <ShieldCheck className="size-3.5" />
                  Root only
                </Badge>
              </div>
              <CardDescription className="text-sm leading-6">
                {currentItem.panelDescription}
              </CardDescription>
            </CardHeader>
          </Card>

          {currentItem.key === "models" ? <SystemSettingsModelConfigPanel /> : null}
          {currentItem.key === "users" ? <SystemSettingsUserManagePanel /> : null}
          {currentItem.key === "tasks" ? <SystemSettingsTaskManagePanel /> : null}
        </div>
      </div>
    </div>
  )
}