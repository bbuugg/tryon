import type { ReactNode } from "react"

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
    <div className="min-h-screen bg-[radial-gradient(circle_at_top,theme(colors.secondary),transparent_32%),linear-gradient(180deg,theme(colors.background),theme(colors.muted/30))]">
      <div className="mx-auto grid min-h-screen max-w-[1800px] gap-4 p-4 xl:grid-cols-[260px_minmax(0,1fr)_360px]">
        <aside className="min-w-0">{sidebar}</aside>
        <main className="min-w-0">{main}</main>
        <aside className="min-w-0">{aside}</aside>
      </div>
    </div>
  )
}