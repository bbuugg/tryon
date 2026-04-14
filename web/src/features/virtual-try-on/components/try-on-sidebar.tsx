import { Coins } from "lucide-react"
import { NavLink } from "react-router"

import { appNavItems } from "@/app/navigation"
import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardContent,
} from "@/components/ui/card"
import { cn } from "@/lib/utils"

type TryOnSidebarProps = {
  isSessionLoading: boolean
  isLoggedIn: boolean
  points: number | null
  sessionHint?: string
  onNavigate?: () => void
}

export function TryOnSidebar({
  isSessionLoading,
  isLoggedIn,
  points,
  sessionHint,
  onNavigate,
}: TryOnSidebarProps) {
  const primaryValue = isSessionLoading ? "..." : isLoggedIn ? (points ?? 0).toLocaleString() : "未登录"
  const secondaryLabel = isLoggedIn ? "积分" : ""

  return (
    <div className="space-y-3">
      {/* Credits balance */}
      <Card className="rounded-3xl bg-card/75 ring-0 shadow-[0_12px_30px_rgba(15,23,42,0.04)] backdrop-blur-sm">
        <CardContent className="p-4">
          <div className="flex items-center justify-between">
            <span className="text-sm font-medium text-muted-foreground">我的积分</span>
            <Coins className="size-4 text-primary" />
          </div>
          <div className="mt-2 flex items-end gap-1.5">
            <span className={cn("tracking-tight", isLoggedIn ? "text-2xl font-bold" : "text-base font-medium")}>
              {primaryValue}
            </span>
            {secondaryLabel ? <span className="mb-0.5 text-sm text-muted-foreground">{secondaryLabel}</span> : null}
          </div>
          <p className="mt-2 text-xs text-muted-foreground">
            {isSessionLoading
              ? "正在同步积分余额..."
              : isLoggedIn
                ? <>每次使用消耗 <span className="font-medium text-foreground">100</span> 积分</>
                : (sessionHint ?? "登录后即可查看当前积分余额")}
          </p>
        </CardContent>
      </Card>

      {/* Feature navigation */}
      <Card className="rounded-3xl bg-card/75 ring-0 shadow-[0_12px_30px_rgba(15,23,42,0.04)] backdrop-blur-sm">
        <CardContent className="p-3 space-y-1">
          <p className="px-2 pb-1 pt-0.5 text-xs font-semibold uppercase tracking-widest text-muted-foreground/70">
            功能
          </p>
          {appNavItems.map((item) => {
            const Icon = item.icon

            return (
              <NavLink
                key={item.key}
                to={item.href}
                onClick={onNavigate}
                className={({ isActive }) =>
                  cn(
                    "flex w-full items-center gap-3 rounded-2xl px-3 py-2.5 text-left transition-colors",
                    isActive
                      ? "bg-primary/10 text-primary"
                      : item.status === "planned"
                        ? "text-muted-foreground hover:bg-muted/70"
                        : "hover:bg-muted/70",
                  )
                }
              >
                <span className="flex size-8 shrink-0 items-center justify-center rounded-xl bg-secondary text-secondary-foreground">
                  <Icon className="size-4" />
                </span>
                <span className="min-w-0 flex-1">
                  <span className="flex items-center justify-between gap-2">
                    <span className="text-sm font-medium">{item.title}</span>
                    {item.status === "planned" && (
                      <Badge variant="secondary" className="bg-background/85 text-xs text-muted-foreground">
                        即将上线
                      </Badge>
                    )}
                  </span>
                  <span className="mt-0.5 block text-xs text-muted-foreground line-clamp-1">
                    {item.description}
                  </span>
                </span>
              </NavLink>
            )
          })}
        </CardContent>
      </Card>
    </div>
  )
}