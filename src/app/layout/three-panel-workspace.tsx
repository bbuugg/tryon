import type { ReactNode } from "react"
import { Sparkles } from "lucide-react"

type ThreePanelWorkspaceProps = {
  sidebar: ReactNode
  main: ReactNode
  aside: ReactNode
}

export function ThreePanelWorkspace({
  sidebar,
  main,
  aside,
}: ThreePanelWorkspaceProps) {
  return (
    <div className="min-h-screen bg-background">
      <header className="sticky top-0 z-50 border-b bg-background/95 backdrop-blur-sm">
        <div className="mx-auto flex h-14 max-w-[1920px] items-center justify-between gap-4 px-5">
          <div className="flex items-center gap-2.5">
            <span className="flex size-8 items-center justify-center rounded-xl bg-primary text-primary-foreground">
              <Sparkles className="size-4" />
            </span>
            <span className="font-semibold tracking-tight">AI 试衣</span>
          </div>
          <nav className="flex items-center gap-0.5 text-sm">
            <a
              href="#"
              className="rounded-lg px-3 py-1.5 font-medium text-foreground hover:bg-muted"
            >
              工作台
            </a>
            <a
              href="#"
              className="rounded-lg px-3 py-1.5 text-muted-foreground hover:bg-muted hover:text-foreground"
            >
              历史记录
            </a>
            <a
              href="#"
              className="rounded-lg px-3 py-1.5 text-muted-foreground hover:bg-muted hover:text-foreground"
            >
              定价
            </a>
          </nav>
          <div className="w-[120px]" />
        </div>
      </header>
      <div className="mx-auto grid max-w-[1920px] gap-5 p-4 xl:grid-cols-[220px_minmax(360px,0.82fr)_minmax(600px,1.35fr)] 2xl:grid-cols-[240px_minmax(380px,0.8fr)_minmax(720px,1.5fr)]">
        <aside className="min-w-0">{sidebar}</aside>
        <main className="min-w-0">{main}</main>
        <aside className="min-w-0">{aside}</aside>
      </div>
    </div>
  )
}