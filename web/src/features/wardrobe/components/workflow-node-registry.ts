import type { Edge } from "@xyflow/react"

import type {
  WorkflowNode,
  WorkflowNodeBinding,
  WorkflowNodeConfig,
  WorkflowNodeDefinition,
  WorkflowNodeTemplate,
  WorkflowNodeTemplateKind,
} from "./workflow-types"

function cloneNodeConfig(config?: WorkflowNodeConfig): WorkflowNodeConfig | undefined {
  return config ? { ...config } : undefined
}

export function resolveWorkflowNodeTitle(binding: WorkflowNodeBinding, config?: WorkflowNodeConfig) {
  const displayName = config?.displayName?.trim()
  return displayName || workflowNodeDefinitions[binding].title
}

const coreNodePositions: Record<string, { x: number; y: number }> = {
  trigger: { x: 40, y: 220 },
  "model-asset": { x: 320, y: 40 },
  prompt: { x: 320, y: 220 },
  "garment-asset": { x: 320, y: 400 },
  engine: { x: 680, y: 220 },
  output: { x: 1040, y: 220 },
}

export const coreEdgeDefinitions: Edge[] = [
  { id: "edge-trigger-model", source: "trigger", target: "model-asset" },
  { id: "edge-trigger-prompt", source: "trigger", target: "prompt" },
  { id: "edge-trigger-garment", source: "trigger", target: "garment-asset" },
  { id: "edge-model-engine", source: "model-asset", target: "engine" },
  { id: "edge-prompt-engine", source: "prompt", target: "engine" },
  { id: "edge-garment-engine", source: "garment-asset", target: "engine" },
  { id: "edge-engine-output", source: "engine", target: "output" },
]

const workflowNodeDefinitions = {
  trigger: {
    binding: "trigger",
    kind: "trigger",
    title: "开始试衣流程",
    shortLabel: "流程入口",
    hint: "流程入口",
    description: "流程从这里开始，下游核心节点用于完成试衣主链路。",
    isCore: true,
    graph: {
      role: "entry",
      inputs: [],
      outputs: [{ id: "flow", label: "流程触发", produces: ["control"] }],
    },
    dialog: {
      editable: false,
      sections: [
        {
          id: "trigger-info",
          layout: "full",
          fields: [
            {
              id: "trigger-info-text",
              type: "info",
              text: "这是流程入口节点，本身无需配置。请双击下游节点完成素材上传、文本输入、模型选择与输出查看。",
            },
          ],
        },
      ],
    },
  },
  "model-asset": {
    binding: "model-asset",
    kind: "upload",
    title: "上传模特图",
    shortLabel: "模特素材",
    hint: "核心输入",
    description: "双击上传模特图，也可以直接选择项目内置的预设模特图。",
    isCore: true,
    graph: {
      role: "processing",
      inputs: [{ id: "upstream", label: "上游触发", accepts: ["control"] }],
      outputs: [{ id: "image", label: "模特图素材", produces: ["image"] }],
    },
    dialog: {
      editable: true,
      sections: [
        {
          id: "model-upload-main",
          layout: "main",
          fields: [
            {
              id: "model-upload-input",
              type: "file-upload",
              label: "上传图片",
              accept: "image/*",
              description: "支持 JPG / PNG / WebP，图片越清晰生成效果越稳定。",
            },
            {
              id: "model-upload-presets",
              type: "preset-models",
              label: "快捷预设模特",
            },
          ],
        },
        {
          id: "model-upload-preview",
          layout: "aside",
          fields: [
            {
              id: "model-upload-preview-card",
              type: "asset-preview",
              emptyText: "上传后会在这里显示当前节点素材预览。",
            },
          ],
        },
      ],
    },
  },
  "garment-asset": {
    binding: "garment-asset",
    kind: "upload",
    title: "上传服饰图",
    shortLabel: "服饰素材",
    hint: "核心输入",
    description: "双击上传服饰图，作为本次试衣任务的服装素材。",
    isCore: true,
    graph: {
      role: "processing",
      inputs: [{ id: "upstream", label: "上游触发", accepts: ["control"] }],
      outputs: [{ id: "image", label: "服饰图素材", produces: ["image"] }],
    },
    dialog: {
      editable: true,
      sections: [
        {
          id: "garment-upload-main",
          layout: "main",
          fields: [
            {
              id: "garment-upload-input",
              type: "file-upload",
              label: "上传图片",
              accept: "image/*",
              description: "支持 JPG / PNG / WebP，图片越清晰生成效果越稳定。",
            },
          ],
        },
        {
          id: "garment-upload-preview",
          layout: "aside",
          fields: [
            {
              id: "garment-upload-preview-card",
              type: "asset-preview",
              emptyText: "上传后会在这里显示当前节点素材预览。",
            },
          ],
        },
      ],
    },
  },
  engine: {
    binding: "engine",
    kind: "model-call",
    title: "模型调用",
    shortLabel: "模型调用",
    hint: "核心配置",
    description: "选择 AI 服务商与模型，决定本次试衣任务的执行引擎。",
    isCore: true,
    graph: {
      role: "processing",
      inputs: [
        {
          id: "images",
          label: "图像素材",
          description: "通常需要接入模特图与服饰图两类图像输入。",
          accepts: ["image"],
          required: true,
          multiple: true,
          minConnections: 2,
        },
        {
          id: "prompt",
          label: "文本参数",
          description: "接入核心提示词与补充文本，作为当前模型执行输入。",
          accepts: ["text"],
          required: true,
          minConnections: 1,
        },
      ],
      outputs: [{ id: "render-request", label: "模型执行请求", produces: ["model-config", "render-request"] }],
    },
    dialog: {
      editable: true,
      sections: [
        {
          id: "engine-main",
          layout: "main",
          fields: [
            {
              id: "engine-provider",
              type: "select",
              key: "providerKey",
              label: "服务商",
              placeholder: "选择服务商",
              optionsSource: "provider",
            },
            {
              id: "engine-model",
              type: "select",
              key: "modelKey",
              label: "模型",
              placeholder: "选择模型",
              optionsSource: "model",
            },
          ],
        },
        {
          id: "engine-summary",
          layout: "aside",
          surface: "panel",
          fields: [
            {
              id: "engine-summary-card",
              type: "summary",
              title: "当前模型说明",
              items: [
                { label: "服务商", source: "provider-label", fallback: "未选择" },
                { label: "模型", source: "model-label", fallback: "未选择" },
              ],
            },
          ],
        },
      ],
    },
  },
  prompt: {
    binding: "prompt",
    kind: "text-input",
    title: "文本参数",
    shortLabel: "提示词与参数",
    hint: "核心配置",
    description: "填写提示词并配置服饰类型、风格优先级和融合强度。",
    isCore: true,
    graph: {
      role: "processing",
      inputs: [
        {
          id: "upstream",
          label: "上游触发",
          accepts: ["control"],
          required: true,
          minConnections: 1,
        },
        {
          id: "text-context",
          label: "补充文本",
          accepts: ["text"],
          multiple: true,
        },
      ],
      outputs: [{ id: "prompt-text", label: "文本参数输出", produces: ["text"] }],
    },
    dialog: {
      editable: true,
      sections: [
        {
          id: "prompt-main",
          layout: "main",
          fields: [
            {
              id: "prompt-textarea",
              type: "textarea",
              key: "textValue",
              label: "提示词",
              placeholder: "描述希望的试衣效果、风格和保真要求。",
              minHeightClassName: "min-h-32",
            },
            {
              id: "prompt-presets",
              type: "prompt-presets",
              label: "快捷预设",
            },
            {
              id: "prompt-garment-type",
              type: "select",
              key: "garmentType",
              label: "服饰类型",
              placeholder: "选择服饰类型",
              optionsSource: "garmentType",
            },
            {
              id: "prompt-fit-priority",
              type: "select",
              key: "fitPriority",
              label: "风格优先级",
              placeholder: "选择优先级",
              optionsSource: "fitPriority",
            },
            {
              id: "prompt-strength",
              type: "slider",
              key: "strength",
              label: "融合强度",
              min: 0,
              max: 100,
              step: 1,
            },
          ],
        },
        {
          id: "prompt-summary",
          layout: "aside",
          surface: "panel",
          fields: [
            {
              id: "prompt-summary-card",
              type: "summary",
              title: "当前参数摘要",
              items: [
                { label: "服饰类型", source: "garment-type-label", fallback: "未选择" },
                { label: "风格优先级", source: "fit-priority-label", fallback: "未选择" },
                { label: "融合强度", source: "strength" },
                { label: "提示词", source: "prompt-text", fallback: "未填写", maxLength: 72 },
              ],
            },
          ],
        },
      ],
    },
  },
  output: {
    binding: "output",
    kind: "output",
    title: "最终输出",
    shortLabel: "最终输出",
    hint: "最终结果",
    description: "展示试衣执行状态、任务编号和最终结果图。",
    isCore: true,
    graph: {
      role: "terminal",
      inputs: [
        {
          id: "result-input",
          label: "结果输入",
          description: "通常来自模型调用节点，表示当前执行请求或最终生成结果。",
          accepts: ["render-request", "render-result"],
          required: true,
          multiple: true,
          minConnections: 1,
        },
      ],
      outputs: [],
    },
    dialog: {
      editable: false,
      sections: [
        {
          id: "output-main",
          layout: "main",
          fields: [
            { id: "output-info-card", type: "output-info" },
            { id: "output-actions", type: "output-actions" },
          ],
        },
        {
          id: "output-preview",
          layout: "aside",
          fields: [
            {
              id: "output-preview-card",
              type: "output-preview",
              emptyText: "生成成功后，这里会显示当前任务的试衣结果图。",
            },
          ],
        },
      ],
    },
  },
  "custom-upload": {
    binding: "custom-upload",
    kind: "upload",
    title: "扩展上传节点",
    shortLabel: "扩展上传",
    hint: "扩展节点",
    description: "保存一张额外素材图，当前仅作为扩展节点展示与配置。",
    isCore: false,
    graph: {
      role: "processing",
      inputs: [{ id: "upstream", label: "上游输入", accepts: ["any"], multiple: true }],
      outputs: [{ id: "image", label: "扩展图像", produces: ["image"] }],
    },
    template: {
      kind: "upload",
      label: "上传节点",
      description: "添加额外图片输入节点，可独立保存扩展素材。",
    },
    defaultConfig: { asset: null },
    dialog: {
      editable: true,
      sections: [
        {
          id: "custom-upload-main",
          layout: "main",
          fields: [
            {
              id: "custom-upload-input",
              type: "file-upload",
              label: "上传图片",
              accept: "image/*",
              description: "支持 JPG / PNG / WebP，图片越清晰生成效果越稳定。",
            },
          ],
        },
        {
          id: "custom-upload-preview",
          layout: "aside",
          fields: [
            {
              id: "custom-upload-preview-card",
              type: "asset-preview",
              emptyText: "上传后会在这里显示当前节点素材预览。",
            },
          ],
        },
      ],
    },
  },
  "custom-text": {
    binding: "custom-text",
    kind: "text-input",
    title: "扩展文本节点",
    shortLabel: "扩展文本",
    hint: "扩展节点",
    description: "保存一段扩展文本，适合备注、风格补充或后续流程扩展。",
    isCore: false,
    graph: {
      role: "processing",
      inputs: [{ id: "context", label: "上游上下文", accepts: ["any"], multiple: true }],
      outputs: [{ id: "text", label: "文本输出", produces: ["text"] }],
    },
    template: {
      kind: "text-input",
      label: "文本输入节点",
      description: "添加额外文本配置节点，适合补充说明、备注或提示词。",
    },
    defaultConfig: { textValue: "" },
    dialog: {
      editable: true,
      sections: [
        {
          id: "custom-text-main",
          layout: "full",
          fields: [
            {
              id: "custom-text-textarea",
              type: "textarea",
              key: "textValue",
              label: "文本内容",
              placeholder: "填写扩展文本内容。",
              description: "该扩展节点当前先保存本地配置，不参与试衣任务主链路执行，可作为后续能力扩展的占位节点。",
              minHeightClassName: "min-h-40",
            },
          ],
        },
      ],
    },
  },
  "custom-model-call": {
    binding: "custom-model-call",
    kind: "model-call",
    title: "扩展模型节点",
    shortLabel: "扩展模型调用",
    hint: "扩展节点",
    description: "保存一组独立模型配置，可作为额外模型执行节点接入当前流程。",
    isCore: false,
    graph: {
      role: "processing",
      inputs: [
        {
          id: "images",
          label: "图像素材",
          accepts: ["image"],
          required: true,
          multiple: true,
          minConnections: 2,
        },
        {
          id: "prompt",
          label: "文本参数",
          accepts: ["text"],
          required: true,
          minConnections: 1,
        },
      ],
      outputs: [{ id: "render-request", label: "扩展模型执行请求", produces: ["model-config", "render-request"] }],
    },
    template: {
      kind: "model-call",
      label: "模型调用节点",
      description: "添加扩展模型选择节点，保存独立 provider / model 配置。",
    },
    defaultConfig: { providerKey: "", modelKey: "" },
    dialog: {
      editable: true,
      sections: [
        {
          id: "custom-engine-main",
          layout: "main",
          fields: [
            {
              id: "custom-engine-provider",
              type: "select",
              key: "providerKey",
              label: "服务商",
              placeholder: "选择服务商",
              optionsSource: "provider",
            },
            {
              id: "custom-engine-model",
              type: "select",
              key: "modelKey",
              label: "模型",
              placeholder: "选择模型",
              optionsSource: "model",
            },
          ],
        },
        {
          id: "custom-engine-summary",
          layout: "aside",
          surface: "panel",
          fields: [
            {
              id: "custom-engine-summary-card",
              type: "summary",
              title: "当前模型说明",
              description: "扩展模型节点当前只保存配置，不参与主链路执行，后续可以继续把它接入真正的多分支流程。",
              items: [
                { label: "服务商", source: "provider-label", fallback: "未选择" },
                { label: "模型", source: "model-label", fallback: "未选择" },
              ],
            },
          ],
        },
      ],
    },
  },
  "custom-output": {
    binding: "custom-output",
    kind: "output",
    title: "扩展输出节点",
    shortLabel: "扩展输出",
    hint: "扩展节点",
    description: "保存额外输出说明，适合作为后续流程终点或扩展结果槽位。",
    isCore: false,
    graph: {
      role: "terminal",
      inputs: [{ id: "result", label: "结果输入", accepts: ["any"], multiple: true }],
      outputs: [],
    },
    template: {
      kind: "output",
      label: "输出节点",
      description: "添加扩展输出终点，可保存说明文本或用于后续扩展。",
    },
    defaultConfig: { textValue: "" },
    dialog: {
      editable: true,
      sections: [
        {
          id: "custom-output-main",
          layout: "full",
          fields: [
            {
              id: "custom-output-textarea",
              type: "textarea",
              key: "textValue",
              label: "输出说明",
              placeholder: "说明该输出节点承载的结果或用途。",
              description: "该扩展节点当前先保存本地配置，不参与试衣任务主链路执行，可作为后续能力扩展的占位节点。",
              minHeightClassName: "min-h-40",
            },
          ],
        },
      ],
    },
  },
} satisfies Record<WorkflowNodeBinding, WorkflowNodeDefinition>

const coreNodeBindings: WorkflowNodeBinding[] = ["trigger", "model-asset", "garment-asset", "engine", "prompt", "output"]

export function getWorkflowNodeDefinition(binding: WorkflowNodeBinding): WorkflowNodeDefinition {
  return workflowNodeDefinitions[binding]
}

export const workflowNodeTemplates: WorkflowNodeTemplate[] = [
  workflowNodeDefinitions["custom-upload"].template,
  workflowNodeDefinitions["custom-text"].template,
  workflowNodeDefinitions["custom-model-call"].template,
  workflowNodeDefinitions["custom-output"].template,
].filter((template): template is WorkflowNodeTemplate => Boolean(template))

export function getBindingLabel(binding: WorkflowNodeBinding) {
  return workflowNodeDefinitions[binding].shortLabel
}

export function getTemplateBinding(kind: WorkflowNodeTemplateKind): WorkflowNodeBinding {
  if (kind === "upload") return "custom-upload"
  if (kind === "text-input") return "custom-text"
  if (kind === "model-call") return "custom-model-call"
  return "custom-output"
}

export function createBaseNodes(): WorkflowNode[] {
  return coreNodeBindings.map((binding) => {
    const definition = getWorkflowNodeDefinition(binding)
    const config = cloneNodeConfig(definition.defaultConfig)

    return {
      id: binding,
      type: "step",
      deletable: false,
      position: coreNodePositions[binding] ?? { x: 0, y: 0 },
      data: {
        kind: definition.kind,
        binding,
        title: resolveWorkflowNodeTitle(binding, config),
        summary: definition.description,
        hint: definition.hint,
        status: "idle",
        description: definition.description,
        isCore: definition.isCore,
        config,
      },
    }
  })
}

function getCustomNodePosition(index: number) {
  return {
    x: 300 + (index % 3) * 320,
    y: 520 + Math.floor(index / 3) * 220,
  }
}

export function layoutWorkflowNodes(nodes: WorkflowNode[]) {
  let customIndex = 0

  return nodes.map((node) => {
    if (node.data.isCore) {
      return {
        ...node,
        position: coreNodePositions[node.id] ?? node.position,
      }
    }

    const position = getCustomNodePosition(customIndex)
    customIndex += 1
    return {
      ...node,
      position,
    }
  })
}

export function createCustomNode(id: string, kind: WorkflowNodeTemplateKind, customIndex: number): WorkflowNode {
  const binding = getTemplateBinding(kind)
  const definition = getWorkflowNodeDefinition(binding)
  const config = cloneNodeConfig(definition.defaultConfig)

  return {
    id,
    type: "step",
    deletable: false,
    position: getCustomNodePosition(customIndex),
    data: {
      kind: definition.kind,
      binding,
      title: resolveWorkflowNodeTitle(binding, config),
      summary: definition.description,
      hint: definition.hint,
      status: "idle",
      description: definition.description,
      isCore: definition.isCore,
      config,
    },
  }
}