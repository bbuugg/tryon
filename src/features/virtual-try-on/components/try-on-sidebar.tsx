import { Clock3, Layers3, Shirt, Sparkles } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"

import { featureNavItems, workspaceGoals } from "../data/mock"

const iconMap = {
  "virtual-try-on": Sparkles,
  wardrobe: Shirt,
  history: Clock3,
  studio: Layers3,
}

export function TryOnSidebar() {
  return (
    <div className="space-y-4 xl:sticky xl:top-4">
      <Card className="rounded-3xl border-border/80 shadow-sm">
        <CardHeader>
          <CardTitle>AI Clothing</CardTitle>
          <CardDescription>围绕 AI 试衣构建可扩展的多功能工作台。</CardDescription>
        </CardHeader>
        <CardContent className="space-y-2">
          {featureNavItems.map((item) => {
            const Icon = iconMap[item.key]

            return (
              <button
                key={item.key}
                type="button"
                className="flex w-full items-start gap-3 rounded-2xl border px-3 py-3 text-left transition-colors hover:bg-muted/70"
              >
                <span className="mt-0.5 rounded-xl bg-secondary p-2 text-secondary-foreground">
                  <Icon className="size-4" />
                </span>
                <span className="min-w-0 flex-1">
                  <span className="flex items-center justify-between gap-2">
                    <span className="font-medium">{item.title}</span>
                    <Badge variant={item.status === "active" ? "secondary" : "outline"}>
                      {item.status === "active" ? "当前" : "规划中"}
                    </Badge>
                  </span>
                  <span className="mt-1 block text-sm text-muted-foreground">
                    {item.description}
                  </span>
                </span>
              </button>
            )
          })}
        </CardContent>
      </Card>

      <Card className="rounded-3xl border-border/80 shadow-sm">
        <CardHeader>
          <CardTitle>当前规划</CardTitle>
          <CardDescription>先把 AI 试穿主流程跑通。</CardDescription>
        </CardHeader>
        <CardContent>
        <ul className="space-y-3 text-sm text-muted-foreground">
          {workspaceGoals.map((goal) => (
            <li key={goal} className="flex gap-2">
              <span className="mt-1 size-2 rounded-full bg-primary" />
              <span>{goal}</span>
            </li>
          ))}
        </ul>
        </CardContent>
      </Card>
    </div>
  )
}