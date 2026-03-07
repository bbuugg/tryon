import { LogIn, LogOut, Sparkles, UserRound } from "lucide-react"
import { Outlet, useLocation } from "react-router-dom"

import {
  createPassportLoginUrl,
  createPassportLogoutUrl,
  getAppNavItemByPath,
} from "@/app/navigation"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { TryOnSidebar } from "@/features/virtual-try-on/components/try-on-sidebar"

export function AppShellLayout() {
  const { pathname, search, hash } = useLocation()
  const currentItem = getAppNavItemByPath(pathname)
  const redirectURI = `${pathname}${search}${hash}` || "/try-on"

  return (
    <div className="min-h-screen bg-background">
      <div className="mx-auto grid min-h-screen max-w-[1920px] xl:grid-cols-[240px_minmax(0,1fr)]">
        <aside className="border-b bg-card/35 xl:sticky xl:top-0 xl:h-screen xl:border-r xl:border-b-0">
          <div className="flex h-full flex-col gap-5 p-4">
            <div className="flex items-center gap-3 px-2 pt-1">
              <span className="flex size-10 items-center justify-center rounded-2xl bg-primary text-primary-foreground shadow-sm">
                <Sparkles className="size-5" />
              </span>
              <div>
                <p className="text-sm font-semibold tracking-tight">AI Clothing</p>
                <p className="text-xs text-muted-foreground">虚拟试衣工作台</p>
              </div>
            </div>
            <TryOnSidebar />
          </div>
        </aside>

        <div className="min-w-0">
          <header className="sticky top-0 z-40 border-b bg-background/92 backdrop-blur-sm">
            <div className="flex min-h-16 items-center justify-between gap-4 px-4 py-3 md:px-6">
              <div className="min-w-0">
                <p className="text-[11px] font-semibold tracking-[0.18em] text-muted-foreground uppercase">
                  Workspace
                </p>
                <div className="mt-1 flex items-center gap-2">
                  <h1 className="truncate text-lg font-semibold tracking-tight">
                    {currentItem.title}
                  </h1>
                  <Badge variant={currentItem.status === "active" ? "secondary" : "outline"}>
                    {currentItem.status === "active" ? "当前功能" : "即将上线"}
                  </Badge>
                </div>
                <p className="mt-1 truncate text-sm text-muted-foreground">
                  {currentItem.description}
                </p>
              </div>

              <div className="flex items-center gap-2 md:gap-3">
                <div className="hidden items-center gap-3 rounded-2xl border bg-card/80 px-3 py-2 shadow-sm sm:flex">
                  <span className="flex size-10 items-center justify-center rounded-full bg-primary/10 text-primary">
                    <UserRound className="size-5" />
                  </span>
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      <p className="text-sm font-medium">未登录</p>
                      <Badge variant="outline" className="text-[11px]">
                        Passport
                      </Badge>
                    </div>
                    <p className="text-xs text-muted-foreground">
                      登录后显示头像、昵称与积分信息
                    </p>
                  </div>
                </div>

                <Button
                  type="button"
                  variant="outline"
                  className="rounded-xl"
                  onClick={() => window.location.assign(createPassportLogoutUrl(redirectURI))}
                >
                  <LogOut className="size-4" />
                  退出
                </Button>
                <Button
                  type="button"
                  className="rounded-xl"
                  onClick={() => window.location.assign(createPassportLoginUrl(redirectURI))}
                >
                  <LogIn className="size-4" />
                  登录
                </Button>
              </div>
            </div>
          </header>

          <main className="px-4 py-4 md:px-6 md:py-5">
            <Outlet />
          </main>
        </div>
      </div>
    </div>
  )
}