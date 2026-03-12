# AI 视频大师工作台 (Video Studio)

AI 视频大师是一个专业的 AI 视频创作工具，允许用户通过配置时间轴、角色和场景来生成由 AI 驱动的视频内容。其工作流程类似 Adobe Premiere，但核心生成能力由 AI 驱动。

## 核心功能

1.  **项目管理**：
    *   **项目列表**：展示所有视频项目，支持查看基本信息（比例、时长等）。
    *   **引导式创建**：通过弹窗快速创建项目，预设项目名称、描述及画幅比例（16:9, 9:16, 1:1）。
    *   **状态持久化**：支持草稿自动保存与后端同步。

2.  **可视化时间轴 (Timeline)**：
    *   **多断点管理**：在时间轴上自由添加和管理视频断点（镜号）。
    *   **精准对时**：支持时间轴缩放和当前时间指示器。
    *   **轨道视图**：独立的视觉轨道和旁白轨道，方便管理镜头节奏。

3.  **镜头检查器 (Shot Inspector)**：
    *   **参数微调**：针对每个镜头细化配置构图（镜头类型）、摄像机运动、视觉提示词 (Prompt) 及文字配音 (Narration)。
    *   **快照生成**：支持为单个镜头实时生成 AI 快照预览。

4.  **预览监视器 (Preview Monitor)**：
    *   **实时监视**：根据当前项目比例展示镜头渲染效果。
    *   **合成预览**：预览角色与场景结合后的视觉表现。

## 技术栈

*   **前端**：React 19, TypeScript, Radix UI (Shadcn), Lucide Icons, Tailwind CSS.
*   **后端**：GoFrame v2 (Go 1.24), MySQL (持久化项目数据).
*   **AI 接口**：整合 OpenAI / Volcengine Ark 图像生成能力处理。

## 目录结构

```text
src/features/video-studio/
├── api/             # 视频与快照相关 API 封装
├── components/      # UI 核心组件 (Timeline, Inspector, etc.)
├── data/            # 预设配置与 Mock 数据
├── types.ts         # 类型定义文件 (Project, Shot)
└── index.ts         # 模块导出入口
```
