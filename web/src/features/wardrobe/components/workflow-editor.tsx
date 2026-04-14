import { Background, BackgroundVariant, Controls, MiniMap, ReactFlow, type Connection, type Edge, type EdgeChange, type OnNodesChange } from "@xyflow/react"
import { Bot, FileImage, PlayCircle, Plus, RotateCcw, Type } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"

import { WorkflowStepNode } from "./workflow-step-node"
import type { WorkflowNode, WorkflowNodeTemplate, WorkflowNodeTemplateKind } from "./workflow-types"

const workflowNodeTypes = {
  step: WorkflowStepNode,
}

type WorkflowEditorProps = {
  nodes: WorkflowNode[]
  edges: Edge[]
  onNodesChange: OnNodesChange<WorkflowNode>
  onEdgesChange: (changes: EdgeChange<Edge>[]) => void
  onConnect: (connection: Connection) => void
  onReconnect: (oldEdge: Edge, newConnection: Connection) => void
  onResetLayout: () => void
  onAddNode: (kind: WorkflowNodeTemplateKind) => void
  nodeTemplates: WorkflowNodeTemplate[]
}

const menuIconMap = {
  upload: FileImage,
  "text-input": Type,
  "model-call": Bot,
  output: PlayCircle,
} satisfies Record<WorkflowNodeTemplateKind, typeof Plus>

export function WorkflowEditor({
  nodes,
  edges,
  onNodesChange,
  onEdgesChange,
  onConnect,
  onReconnect,
  onResetLayout,
  onAddNode,
  nodeTemplates,
}: WorkflowEditorProps) {
  return (
    <Card className="overflow-hidden rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)] backdrop-blur-sm">
      <CardHeader className="pb-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <CardTitle className="text-base">流程编排</CardTitle>
            <CardDescription>单击节点查看状态，双击节点打开配置 Dialog；也可以继续新增上传、文本、模型调用或输出节点。</CardDescription>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button type="button" variant="outline" size="sm">
                  <Plus className="size-3.5" />
                  新增节点
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" className="w-64">
                <DropdownMenuLabel>节点模板</DropdownMenuLabel>
                {nodeTemplates.map((template) => {
                  const Icon = menuIconMap[template.kind]

                  return (
                    <DropdownMenuItem key={template.kind} onSelect={() => onAddNode(template.kind)}>
                      <Icon className="size-4 text-muted-foreground" />
                      <div className="min-w-0">
                        <div className="text-sm font-medium text-foreground">{template.label}</div>
                        <div className="line-clamp-2 text-xs text-muted-foreground">{template.description}</div>
                      </div>
                    </DropdownMenuItem>
                  )
                })}
              </DropdownMenuContent>
            </DropdownMenu>

            <Button type="button" variant="outline" size="sm" onClick={onResetLayout}>
              <RotateCcw className="size-3.5" />
              重置布局
            </Button>
          </div>
        </div>
      </CardHeader>
      <CardContent>
        <div className="wardrobe-flow h-[540px] overflow-hidden rounded-3xl border border-border bg-[radial-gradient(circle_at_top,rgba(255,255,255,0.8),transparent_45%),linear-gradient(180deg,rgba(248,250,252,0.9),rgba(248,250,252,0.45))] dark:bg-[radial-gradient(circle_at_top,rgba(71,85,105,0.22),transparent_45%),linear-gradient(180deg,rgba(30,41,59,0.6),rgba(15,23,42,0.3))] 2xl:h-[600px]">
          <ReactFlow<WorkflowNode, Edge>
            nodes={nodes}
            edges={edges}
            onNodesChange={onNodesChange}
            onEdgesChange={onEdgesChange}
            onConnect={onConnect}
            onReconnect={onReconnect}
            fitView
            fitViewOptions={{ padding: 0.16 }}
            nodeTypes={workflowNodeTypes}
            nodesConnectable
            edgesReconnectable
            proOptions={{ hideAttribution: true }}
            defaultEdgeOptions={{ animated: true, type: "smoothstep" }}
          >
            <MiniMap
              pannable
              zoomable
              nodeBorderRadius={16}
              nodeColor={(node) => {
                const status = node.data?.status
                if (status === "ready") return "rgba(214,63,69,0.25)"
                if (status === "running") return "rgba(125,114,181,0.35)"
                if (status === "warning") return "rgba(245,158,11,0.3)"
                return "rgba(148,163,184,0.24)"
              }}
            />
            <Controls showInteractive={false} />
            <Background variant={BackgroundVariant.Dots} gap={18} size={1.2} color="rgba(148,163,184,0.35)" />
          </ReactFlow>
        </div>
      </CardContent>
    </Card>
  )
}