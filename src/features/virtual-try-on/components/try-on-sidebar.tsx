import { Clock3, Layers3, Shirt, Sparkles } from "lucide-react"

import { SectionCard } from "@/shared/ui/section-card"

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
      <SectionCard
        title="AI Clothing"
        description="围绕 AI 试衣构建可扩展的多功能工作台。"
      >
        <div className="space-y-2">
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
                    <span
                      className={item.status === "active" ? "text-xs text-primary" : "text-xs text-muted-foreground"}
                    >
                      {item.status === "active" ? "当前" : "规划中"}
                    </span>
                  </span>
                  <span className="mt-1 block text-sm text-muted-foreground">
                    {item.description}
                  </span>
                </span>
              </button>
            )
          })}
        </div>
      </SectionCard>

      <SectionCard title="当前规划" description="先把 AI 试穿主流程跑通。">
        <ul className="space-y-3 text-sm text-muted-foreground">
          {workspaceGoals.map((goal) => (
            <li key={goal} className="flex gap-2">
              <span className="mt-1 size-2 rounded-full bg-primary" />
              <span>{goal}</span>
            </li>
          ))}
        </ul>
      </SectionCard>
    </div>
  )
}