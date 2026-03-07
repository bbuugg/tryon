import type { ReactNode } from "react"

type ThreePanelWorkspaceProps = {
  main: ReactNode
  aside: ReactNode
}

export function ThreePanelWorkspace({
  main,
  aside,
}: ThreePanelWorkspaceProps) {
  return (
    <div className="grid gap-5 xl:grid-cols-[minmax(360px,0.82fr)_minmax(600px,1.35fr)] 2xl:grid-cols-[minmax(380px,0.8fr)_minmax(720px,1.5fr)]">
      <main className="min-w-0">{main}</main>
      <aside className="min-w-0">{aside}</aside>
    </div>
  )
}