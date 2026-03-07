
## 项目功能总结

这是一个面向 **AI 试衣 / AI 换衣** 的前后端分离项目，目前已经完成了一版 MVP 基础链路。

### 前端功能
前端是一个三栏式 AI 试衣工作台：

- **左栏：功能菜单**
  - 当前主功能是 `AI 试穿`
  - 结构上已预留未来扩展，如衣橱、历史、工作室等

- **中栏：输入区**
  - 上传模特图
  - 上传服装图
  - 输入试穿提示词
  - 选择服装类型
  - 选择生成策略
  - 调整服装保留强度
  - 使用快速预设一键填充参数

- **右栏：预览区**
  - 展示当前上传素材
  - 展示任务状态
  - 展示生成摘要
  - 展示最终结果图
  - 展示最近任务历史

### 后端功能
后端基于 GoFrame v2，已经完成 AI 试衣任务的核心接口：

- **图片上传**
  - 上传模特图 / 服装图
  - 校验图片类型、大小、扩展名
  - 保存到本地静态目录并返回访问 URL

- **任务创建**
  - 前端先上传素材
  - 再创建试衣任务
  - 保存任务和素材记录到数据库

- **异步生成**
  - 创建任务后，将任务投递到 RabbitMQ
  - Worker 消费消息并执行试衣生成流程
  - 当前是 MVP 占位实现，结果图先复用上传素材，便于打通链路
  - 后续可替换成真实 AI 模型推理

- **任务查询**
  - 查询任务详情
  - 查询任务列表
  - 回写任务状态和结果

### 当前状态流转
任务状态：

- `pending`：已创建，待消费
- `processing`：Worker 处理中
- `succeeded`：生成成功
- `failed`：生成失败

整体链路已经是：

- 上传图片
- 创建任务
- RabbitMQ 异步处理
- 状态回写
- 前端轮询展示结果

---

## 项目结构总结

### 前端结构
前端采用 **feature-first** 的组织方式，便于后续扩展更多 AI 能力。

#### 主要目录职责
- `src/app`
  - 放页面级布局和应用壳
  - 例如三栏工作区布局

- `src/features/virtual-try-on`
  - AI 试衣功能主目录
  - 包含组件、类型、接口请求、模拟数据等
  - 这是当前最核心的业务模块

- `src/components/ui`
  - `shadcn/ui` 基础通用组件
  - 如 `Card`、`Badge`、`Select`、`Slider`、`Textarea`

- `src/lib`
  - 公共工具函数
  - 如类名合并工具等

### 后端结构
后端遵循 **GoFrame v2 标准分层**。

#### 主要目录职责
- `server/api`
  - 对外接口定义
  - 定义 `Req/Res`

- `server/internal/controller`
  - HTTP 控制器
  - 参数接收与 service 调用

- `server/internal/service`
  - 服务接口定义
  - 逻辑层对外暴露能力

- `server/internal/logic`
  - 核心业务实现
  - 例如创建任务、上传文件、MQ 投递、Worker 消费

- `server/internal/dao`
  - 数据表访问对象

- `server/internal/model/entity`
  - 数据库表实体

- `server/internal/model/do`
  - DAO 读写对象

- `server/internal/model`
  - 业务层输入输出模型
  - 如 `Input/Output/Message`

- `server/internal/consts`
  - 业务常量
  - 如任务状态、素材类型

- `server/manifest/config`
  - 配置文件
  - 数据库、RabbitMQ、上传目录等

- `server/manifest/sql`
  - 数据库建表 SQL

### 当前核心文件分布
#### 前端
- `src/features/virtual-try-on/components/virtual-try-on-page.tsx`
- `src/features/virtual-try-on/components/try-on-form.tsx`
- `src/features/virtual-try-on/components/preview-panel.tsx`
- `src/features/virtual-try-on/api/try-on.ts`
- `src/features/virtual-try-on/types.ts`

#### 后端
- `server/api/tryon/...`
- `server/internal/controller/tryon/...`
- `server/internal/service/tryon.go`
- `server/internal/logic/tryon/tryon.go`
- `server/internal/logic/tryon/upload.go`
- `server/internal/logic/tryon/mq.go`
- `server/internal/logic/tryon/worker.go`
- `server/manifest/sql/ai_try_on.sql`

---

## 开发规范总结

下面这份可以作为这个项目当前的开发规范。

### 一、前端开发规范

#### 1. 目录规范
- 新功能优先放在 `src/features/<feature-name>` 下
- 页面级布局放 `src/app`
- 通用 UI 组件放 `src/components/ui`
- 公共工具放 `src/lib`

#### 2. 组件规范
- 功能组件尽量按职责拆分：
  - 页面容器组件
  - 表单组件
  - 预览组件
  - 侧栏组件
- 避免把上传、请求、轮询、状态展示全堆在一个组件里
- 复杂状态应优先在页面容器组件集中管理

#### 3. UI 规范
- 优先复用 `shadcn/ui`
- 已采用的基础组件包括：
  - `Card`
  - `Badge`
  - `Select`
  - `Slider`
  - `Textarea`
- 风格基调保持：
  - 浅色
  - 绿色主色
  - 无渐变
  - 中间输入区较窄，右侧预览区较宽

#### 4. 类型规范
- 所有业务数据优先显式定义 TypeScript 类型
- 接口返回结构单独定义
- 任务状态、服装类型、策略类型优先使用联合字面量类型

#### 5. 接口调用规范
- 在 feature 内单独建立 `api` 目录
- 不在 UI 组件里直接散写 `fetch`
- 请求层负责：
  - URL 拼装
  - 返回值解析
  - 错误统一抛出

#### 6. 状态管理规范
- 当前用组件内状态即可
- 上传状态、排队状态、生成状态、成功失败状态要明确区分
- 对轮询、定时器、`blob:` URL 要做好清理，防止泄漏

---

### 二、后端开发规范

#### 1. 分层规范
严格遵循 GoFrame v2 分层：

- `api`：接口定义
- `controller`：接口适配
- `service`：服务抽象
- `logic`：业务实现
- `dao/entity/do/model`：数据访问与模型映射

不要把 SQL、HTTP、业务逻辑全部混在 controller 中。

#### 2. 命名规范
- 请求/响应对象使用：
  - `XXXReq`
  - `XXXRes`
- 业务输入输出使用：
  - `XXXInput`
  - `XXXOutput`
- MQ 消息体使用单独 message struct
- 常量统一放 `internal/consts`

#### 3. 接口规范
当前 try-on 相关接口统一收敛在同一业务域下：

- `/try-on/file/upload`
- `/try-on/task/create`
- `/try-on/task/detail`
- `/try-on/task/list`
- `/try-on/task/callback`

接口命名要围绕业务动作，不要过度抽象。

#### 4. 数据模型规范
当前核心表：

- `ai_try_on_task`
- `ai_try_on_asset`

建议保持：

- 任务主表记录流程状态
- 素材表记录输入/输出资产
- 结果图也作为素材的一种类型处理

#### 5. 状态流转规范
任务状态必须可追踪、可回写：

- 创建后：`pending`
- Worker 开始处理：`processing`
- 成功：`succeeded`
- 失败：`failed`

不要跳过中间状态，前端依赖这些状态做展示。

#### 6. MQ 规范
RabbitMQ 负责异步生成流程：

- `CreateTask` 只负责创建任务 + 投递消息
- 真正生成逻辑由 Worker 执行
- Worker 负责回写状态和结果
- 如果投递失败，要及时标记任务失败并记录原因

#### 7. 上传规范
上传文件当前规则：

- 仅允许图片
- 限制大小
- 校验扩展名 / `Content-Type`
- 保存到日期目录
- 返回可直接访问的静态 URL

后续若改 OSS，也应保持返回 URL 的调用方式不变。

---

### 三、数据库与配置规范

#### 1. SQL 文件规范
- 所有表结构放在 `server/manifest/sql`
- 建表脚本与业务功能对应清晰
- 新增字段时优先补 SQL 而不是只改代码

#### 2. 配置规范
统一使用 `config.yaml` 管理：

- 数据库连接
- RabbitMQ 连接
- 上传目录
- 上传 URL 前缀

不要把这些硬编码到业务逻辑中。

---

### 四、验证规范

#### 前端
修改前端后至少执行：

- `pnpm lint`
- `pnpm build`

#### 后端
修改后端后至少执行：

- `go test ./...`

#### 当前项目已完成的验证
这次实现我已经跑过：

- `go test ./...` ✅
- `pnpm lint` ✅
- `pnpm build` ✅

---

## 一句话概括

这是一个已经具备 **“上传素材 + 创建试衣任务 + RabbitMQ 异步处理 + 前端轮询展示结果”** 基础能力的 AI 试衣 MVP，前端采用 feature-first 结构，后端遵循 GoFrame v2 标准分层，整体已经具备继续接入真实 AI 模型、对象存储、用户体系和历史管理的扩展基础。

## 如果你愿意
我下一步可以再帮你补一份更正式的：

- `README.md` 项目说明
- 接口文档摘要
- 数据库表设计说明
- 开发规范文档

如果要，我可以直接整理成可落库的文档版本。
