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
    <div className="min-h-screen bg-background">
      <div className="mx-auto grid min-h-screen max-w-[1920px] gap-5 p-4 xl:grid-cols-[240px_minmax(360px,0.82fr)_minmax(620px,1.35fr)] 2xl:grid-cols-[260px_minmax(380px,0.8fr)_minmax(760px,1.5fr)]">
        <aside className="min-w-0">{sidebar}</aside>
        <main className="min-w-0">{main}</main>
        <aside className="min-w-0">{aside}</aside>
      </div>
    </div>
  )
}