import { Clock3, Coins, Layers3, Shirt, Sparkles } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardContent,
} from "@/components/ui/card"
import { cn } from "@/lib/utils"

import { featureNavItems } from "../data/mock"

const iconMap = {
  "virtual-try-on": Sparkles,
  wardrobe: Shirt,
  history: Clock3,
  studio: Layers3,
}

// Currently active feature — in the future this would be driven by routing
const ACTIVE_KEY = "virtual-try-on"

export function TryOnSidebar() {
  return (
    <div className="space-y-3 xl:sticky xl:top-[72px]">
      {/* Credits balance */}
      <Card className="rounded-3xl border-border/80 shadow-sm">
        <CardContent className="p-4">
          <div className="flex items-center justify-between">
            <span className="text-sm font-medium text-muted-foreground">我的积分</span>
            <Coins className="size-4 text-primary" />
          </div>
          <div className="mt-2 flex items-end gap-1.5">
            <span className="text-2xl font-bold tracking-tight">—</span>
            <span className="mb-0.5 text-sm text-muted-foreground">积分</span>
          </div>
          <p className="mt-2 text-xs text-muted-foreground">
            每次试穿消耗 <span className="font-medium text-foreground">100</span> 积分
          </p>
        </CardContent>
      </Card>

      {/* Feature navigation */}
      <Card className="rounded-3xl border-border/80 shadow-sm">
        <CardContent className="p-3 space-y-1">
          <p className="px-2 pb-1 pt-0.5 text-xs font-semibold uppercase tracking-widest text-muted-foreground/70">
            功能
          </p>
          {featureNavItems.map((item) => {
            const Icon = iconMap[item.key]
            const isActive = item.key === ACTIVE_KEY
            const isDisabled = item.status !== "active"

            return (
              <button
                key={item.key}
                type="button"
                disabled={isDisabled}
                className={cn(
                  "flex w-full items-center gap-3 rounded-2xl px-3 py-2.5 text-left transition-colors",
                  isActive
                    ? "bg-primary/10 text-primary"
                    : isDisabled
                      ? "cursor-not-allowed opacity-50 hover:bg-transparent"
                      : "hover:bg-muted/70",
                )}
              >
                <span
                  className={cn(
                    "flex size-8 shrink-0 items-center justify-center rounded-xl",
                    isActive
                      ? "bg-primary text-primary-foreground"
                      : "bg-secondary text-secondary-foreground",
                  )}
                >
                  <Icon className="size-4" />
                </span>
                <span className="min-w-0 flex-1">
                  <span className="flex items-center justify-between gap-2">
                    <span className={cn("text-sm font-medium", isActive && "text-primary")}>
                      {item.title}
                    </span>
                    {!isActive && (
                      <Badge variant="outline" className="text-xs">
                        规划中
                      </Badge>
                    )}
                  </span>
                  <span className="mt-0.5 block text-xs text-muted-foreground line-clamp-1">
                    {item.description}
                  </span>
                </span>
              </button>
            )
          })}
        </CardContent>
      </Card>
    </div>
  )
}