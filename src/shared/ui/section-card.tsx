import type { HTMLAttributes, ReactNode } from "react"

import { cn } from "@/lib/utils"

type SectionCardProps = HTMLAttributes<HTMLDivElement> & {
  title: string
  description?: string
  action?: ReactNode
  contentClassName?: string
}

export function SectionCard({
  title,
  description,
  action,
  className,
  contentClassName,
  children,
  ...props
}: SectionCardProps) {
  return (
    <section
      className={cn(
        "rounded-3xl border border-border/70 bg-card/90 p-5 shadow-[0_12px_50px_rgba(15,23,42,0.06)] backdrop-blur",
        className,
      )}
      {...props}
    >
      <div className="flex items-start justify-between gap-4">
        <div>
          <h2 className="text-base font-semibold tracking-tight">{title}</h2>
          {description ? (
            <p className="mt-1 text-sm text-muted-foreground">{description}</p>
          ) : null}
        </div>
        {action}
      </div>

      <div className={cn("mt-5", contentClassName)}>{children}</div>
    </section>
  )
}