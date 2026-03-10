import { memo } from "react"
import { Handle, Position, type NodeProps } from "@xyflow/react"
import { Bot, FileImage, PlayCircle, Sparkles, Type } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { cn } from "@/lib/utils"

import type { WorkflowNode, WorkflowNodeKind } from "./workflow-types"

const iconMap = {
  trigger: Sparkles,
  upload: FileImage,
  "text-input": Type,
  "model-call": Bot,
  output: PlayCircle,
} satisfies Record<WorkflowNodeKind, typeof Sparkles>

function WorkflowStepNodeComponent({ id, data, selected }: NodeProps<WorkflowNode>) {
  const Icon = iconMap[data.kind]
  const statusText =
    data.status === "ready" ? "已配置" : data.status === "running" ? "执行中" : data.status === "warning" ? "待补充" : "待开始"

  return (
    <div
      className={cn(
        "min-w-[220px] max-w-[240px] cursor-pointer rounded-3xl border bg-card/95 p-4 shadow-[0_12px_30px_rgba(15,23,42,0.08)] backdrop-blur-sm transition-all",
        selected ? "border-primary ring-4 ring-primary/15" : "border-border",
      )}
      onClick={(event) => {
        event.stopPropagation()
        data.actions?.onSelect?.(id)
      }}
      onDoubleClick={(event) => {
        event.stopPropagation()
        data.actions?.onEdit?.(id)
      }}
      role="button"
      tabIndex={0}
      onKeyDown={(event) => {
        if (event.key === "Enter") {
          event.preventDefault()
          data.actions?.onEdit?.(id)
        }
      }}
    >
      {data.kind !== "trigger" ? <Handle type="target" position={Position.Left} className="!size-3 !border-2 !border-background !bg-primary" /> : null}
      <div className="flex items-start justify-between gap-3">
        <div className="flex items-center gap-2">
          <div className="flex size-9 items-center justify-center rounded-2xl bg-primary/10 text-primary">
            <Icon className="size-4" />
          </div>
          <div>
            <p className="text-sm font-semibold text-foreground">{data.title}</p>
            {data.hint ? <p className="text-[11px] text-muted-foreground">{data.hint}</p> : null}
          </div>
        </div>
        <Badge
          variant="secondary"
          className={cn(
            "border-transparent text-[11px]",
            data.status === "ready" && "bg-primary/12 text-primary",
            data.status === "warning" && "bg-amber-500/12 text-amber-700 dark:text-amber-300",
            data.status === "running" && "bg-secondary text-secondary-foreground",
          )}
        >
          {statusText}
        </Badge>
      </div>

      <p className="mt-3 text-xs leading-5 text-muted-foreground">{data.summary}</p>

      <div className="mt-3 flex items-center justify-between gap-2 text-[11px] text-muted-foreground/80">
        <span>{data.isCore ? "核心节点" : "扩展节点"}</span>
        <span>{data.binding === "trigger" || data.binding === "output" ? "双击查看" : "双击配置"}</span>
      </div>

      {data.kind !== "output" ? <Handle type="source" position={Position.Right} className="!size-3 !border-2 !border-background !bg-primary" /> : null}
    </div>
  )
}

export const WorkflowStepNode = memo(WorkflowStepNodeComponent)