import { ArrowLeft, LogIn, Settings2, ShieldAlert, ShieldCheck } from "lucide-react"
import { Link, NavLink, useLocation } from "react-router"

import { createPassportLoginUrl } from "@/app/navigation"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Spinner } from "@/components/ui/spinner"
import { useSessionStore } from "@/features/auth/store/session-store"
import { SystemSettingsModelConfigPanel } from "@/features/settings/components/system-settings-model-config-panel"
import { cn } from "@/lib/utils"

const settingsMenuItems = [
  {
    key: "models",
    title: "模型配置",
    description: "维护服务商与模型的系统配置",
    href: "/settings/models",
  },
] as const

export function SystemSettingsPage() {
  const { pathname, search, hash } = useLocation()
  const redirectURI = `${pathname}${search}${hash}` || "/settings/models"
  const { isLoggedIn, isRoot, isSessionLoading } = useSessionStore()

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
                返回 AI 试穿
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
            <CardDescription className="text-sm leading-6">这个页面仅对 Root 用户开放。你可以返回 AI 试穿页继续其他操作。</CardDescription>
          </CardHeader>
          <CardContent>
            <Button asChild variant="outline" className="rounded-xl">
              <Link to="/try-on">
                <ArrowLeft className="size-4" />
                返回 AI 试穿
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
                    "flex rounded-2xl px-3 py-3 transition-colors",
                    isActive ? "bg-primary/10 text-primary" : "hover:bg-muted/70",
                  )
                }
              >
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
                <CardTitle className="text-2xl">模型配置</CardTitle>
                <Badge variant="secondary" className="bg-primary/10 text-primary">
                  <ShieldCheck className="size-3.5" />
                  Root only
                </Badge>
              </div>
              <CardDescription className="text-sm leading-6">
                使用现有 provider/model 管理接口维护服务商与模型配置。新建模型前请先保存对应服务商。
              </CardDescription>
            </CardHeader>
          </Card>

          <SystemSettingsModelConfigPanel />
        </div>
      </div>
    </div>
  )
}