## AI Try On / AI 试衣项目参考 README

这是一个面向 **AI 试衣 / AI 换衣** 场景的前后端分离项目，当前已经具备完整的 MVP 主链路：

- 前端上传模特图与服饰图
- 选择服务商 / 模型 / 试穿参数
- 创建 AI 试衣任务
- RabbitMQ 异步消费生成
- 查询任务详情与历史记录
- 展示最终结果图并支持预览
- 基于登录态展示当前用户与积分余额

项目当前重点不仅是“能跑通”，还已经具备后续扩展到多模型、多服务商、用户积分体系和更完整运营后台的基础结构。

---

## 1. 技术栈

### 前端

- React 19
- TypeScript
- Vite 7
- Tailwind CSS 4
- `react-router`
- shadcn/ui + Radix UI
- lucide-react

### 后端

- Go 1.24
- GoFrame v2
- MySQL
- RabbitMQ
- OAuth2 登录
- OpenAI 图像能力接入
- Volcengine Ark 图像能力接入

---

## 2. 当前已实现能力

### 2.1 前端体验

- 公共应用壳布局
  - 左侧功能菜单
  - 顶部 sticky 导航
  - 右上角登录 / 用户信息 / 退出登录
  - 基于路由切换内容区
- AI 试衣主工作台
  - 上传模特图
  - 上传服饰图
  - 图片即时预览
  - 提示词输入
  - 服装类型选择
  - 试穿策略选择
  - 强度调节
  - 快速预设
- 结果展示增强
  - 结果图使用 `object-contain`
  - 点击结果图可大图预览
  - 最近历史记录展示缩略图与状态
  - 点击历史记录可回填表单
  - 历史结果也可回填到右侧预览区
  - 历史素材支持直接再次生成，不强制重新上传本地文件
- 移动端适配
  - 左侧菜单抽屉化
  - 上传卡片在手机端保持一行两列

### 2.2 后端能力

- Passport 登录链路
  - `/login`
  - `/login/callback`
  - `/logout`
  - `/api/passport/me`
- AI 试衣业务能力
  - 图片上传
  - provider/model 选项查询
  - provider/model 管理接口
  - 任务创建
  - 任务详情查询
  - 任务列表查询
  - 任务回调更新
- 任务异步处理
  - 创建任务后投递 RabbitMQ
  - Worker 消费消息并执行生成
  - 统一回写状态、结果图、摘要、失败原因
- Provider / Model 架构
  - 服务商与模型存数据库
  - 默认模型从数据库读取
  - 不再做静默 fallback
  - 当前已接入 `openai` 与 `volcengine`
- 用户与积分体系
  - 当前登录用户查询
  - 钱包余额读取
  - 创建试衣任务时自动扣减积分
  - 账本记录积分流水

---

## 3. 业务规则

### 3.1 积分规则

- 每次创建试衣任务固定扣减 **100** 积分
- 常量定义位置：`server/internal/consts/consts.go`
- 常量名：`WalletTaskCostAmount`

### 3.2 任务状态

- `pending`：已创建，等待消费
- `processing`：Worker 处理中
- `succeeded`：生成成功
- `failed`：生成失败

### 3.3 路由约定

- 登录相关接口保留根路径：
  - `/login`
  - `/login/callback`
  - `/logout`
- 其他业务接口统一走 `/api/...`

---

## 4. 默认内置 Provider / Model

当前 SQL 中内置了两组默认能力：

### OpenAI

- provider key: `openai`
- default model key: `v3`

### Volcengine

- provider key: `volcengine`
- default model key: `seedream-4-5`
- 默认模型配置：

```json
{
  "model": "doubao-seedream-4-5-251128",
  "size": "2K",
  "outputFormat": "png",
  "responseFormat": "b64_json",
  "watermark": false
}
```

---

## 5. Provider / Model 配置示例

### provider.ConfigJson 示例

适用于管理端保存服务商扩展配置；未配置时，也可以走 `config.yaml` 中的全局配置。

```json
{
  "apiKey": "your-ark-api-key",
  "baseURL": "https://ark.cn-beijing.volces.com/api/v3"
}
```

### model.ConfigJson 示例

```json
{
  "model": "doubao-seedream-4-5-251128",
  "size": "2K",
  "outputFormat": "png",
  "responseFormat": "b64_json",
  "watermark": false
}
```

### 全局配置示例

参考文件：`server/manifest/config/config.yaml.example`

已支持：

- `tryon.uploadDir`
- `tryon.uploadUrlPrefix`
- `tryon.rabbitmq.*`
- `tryon.openai.*`
- `tryon.volcengine.*`

---

## 6. 项目结构

```text
.
├─ src/
│  ├─ app/                      # 应用壳、布局、导航
│  ├─ components/ui/           # shadcn/ui 基础组件
│  ├─ features/virtual-try-on/ # AI 试衣主功能
│  └─ lib/                     # 工具函数
├─ server/
│  ├─ api/                     # GoFrame API 定义
│  ├─ internal/controller/     # 控制器层
│  ├─ internal/service/        # 服务抽象层
│  ├─ internal/logic/          # 核心业务逻辑
│  ├─ internal/dao/            # DAO
│  ├─ internal/model/          # 业务模型 / entity / do
│  ├─ manifest/config/         # 配置文件
│  └─ manifest/sql/            # SQL 脚本
└─ README.md
```

### 当前关键前端文件

- `src/app/navigation.ts`
- `src/features/virtual-try-on/components/virtual-try-on-page.tsx`
- `src/features/virtual-try-on/components/try-on-form.tsx`
- `src/features/virtual-try-on/components/preview-panel.tsx`
- `src/features/virtual-try-on/api/try-on.ts`

### 当前关键后端文件

- `server/api/passport/v1/passport.go`
- `server/api/tryon/v1/tryon.go`
- `server/internal/logic/tryon/tryon.go`
- `server/internal/logic/tryon/provider_registry.go`
- `server/internal/logic/tryon/openai_adapter.go`
- `server/internal/logic/tryon/volcengine_adapter.go`
- `server/internal/logic/tryon/upload.go`

---

## 7. 前端路由

当前页面路由定义在 `src/app/navigation.ts`，主要页面包括：

- `/try-on`：AI 试衣主页面
- `/wardrobe`：衣橱
- `/history`：历史
- `/studio`：工作室

登录相关 URL 生成规则：

- 登录：`/login?redirect_uri=...`
- 退出：`/logout?redirect_uri=...`

---

## 8. API 概览

### 8.1 Passport

- `GET /login`
- `GET /login/callback`
- `GET /logout`
- `GET /api/passport/me`

### 8.2 Try-On

- `POST /api/try-on/file/upload`
- `GET /api/try-on/provider/options`
- `GET /api/try-on/provider/manage/list`
- `POST /api/try-on/provider/manage/save`
- `GET /api/try-on/model/manage/list`
- `POST /api/try-on/model/manage/save`
- `POST /api/try-on/task/create`
- `GET /api/try-on/task/detail`
- `GET /api/try-on/task/list`
- `POST /api/try-on/task/callback`

---

## 9. 数据库初始化

SQL 文件位于：`server/manifest/sql`

当前包含：

- `ai_provider_model.sql`
- `ai_try_on.sql`
- `ai_try_on_provider_model_upgrade.sql`
- `user_wallet.sql`

### 9.1 全新安装建议顺序

1. `ai_provider_model.sql`
2. `ai_try_on.sql`
3. `user_wallet.sql`

说明：

- `ai_provider_model.sql` 负责 `ai_provider` / `ai_model` 基础表及 OpenAI 默认数据
- `ai_try_on.sql` 负责 try-on 任务表、素材表以及当前默认的 Volcengine 数据
- `user_wallet.sql` 负责用户、钱包、账本相关表

### 9.2 老库升级建议

如果你手上的库已经有旧版 `ai_try_on_task`，但还没有 provider/model 能力，建议执行：

1. `ai_try_on_provider_model_upgrade.sql`
2. 最新版 `ai_try_on.sql`
3. `user_wallet.sql`

---

## 10. 本地开发启动

### 10.1 前置依赖

- Node.js 18+
- pnpm
- Go 1.24+
- MySQL 8+
- RabbitMQ

### 10.2 后端配置

参考：`server/manifest/config/config.yaml.example`

你至少需要准备：

- 数据库连接
- Passport OAuth 配置
- RabbitMQ 配置
- 上传目录配置
- OpenAI 或 Volcengine 的图像生成配置

### 10.3 启动后端

```bash
cd server
go run main.go
```

默认监听地址见配置文件示例：`127.0.0.1:8000`

### 10.4 启动前端

```bash
pnpm install
pnpm dev
```

默认前端开发地址：`http://localhost:5173`

> 如果是首次拉项目，需要先安装前端依赖；本仓库当前使用 `pnpm`。

---

## 11. 前端开发代理

`vite.config.ts` 已配置开发代理到后端 `http://127.0.0.1:8000`：

- `/login`
- `/logout`
- `/api`
- `/uploads`

这意味着前端开发时可以直接请求上述路径，而不需要额外处理跨域。

---

## 12. 上传与结果图说明

- 上传后的文件默认保存到本地目录
- 默认上传目录配置：`tryon.uploadDir`
- 默认访问前缀配置：`tryon.uploadUrlPrefix`
- 当前结果图也统一保存为本地可访问 URL
- 前端通过 `/uploads/...` 访问模特图、服饰图、结果图

Volcengine adapter 额外支持：

- 处理 `b64_json` 返回
- 处理 `url` 返回
- 最终统一转为本地结果图文件，保持前端访问方式一致

---

## 13. 开发约定

### 前端约定

- 路由使用 `react-router`，不是 `react-router-dom`
- 新功能优先放在 `src/features/<feature>`
- 优先复用 `shadcn/ui`
- 视觉风格保持浅色、柔和、轻边框
- 业务请求集中在 feature 的 `api` 目录中

### 后端约定

- 遵循 GoFrame v2 分层：`api / controller / service / logic / dao / model`
- 登录接口保留根路径，其他业务接口统一挂在 `/api/...`
- Provider / Model 选择以数据库记录为准，不做静默 fallback
- 所有业务规则常量统一放在 `server/internal/consts`

---

## 14. 常用验证命令

### 前端

```bash
pnpm lint
pnpm build
```

### 后端

```bash
cd server
go build ./...
```

---

## 15. 当前项目适合继续扩展的方向

- 接入更多图像服务商 / 模型
- 增加 provider/model 的后台管理页面
- 接入对象存储替代本地上传目录
- 增加更完整的历史筛选与分页体验
- 增加积分充值、订单与支付能力
- 增加任务队列监控与失败重试

---

## 16. 一句话总结

这是一个已经具备 **登录态、积分体系、多 provider/model、AI 试衣任务创建、异步生成、结果预览、历史回填再生成** 能力的 AI 试衣项目骨架，适合作为继续迭代真实商业化场景的基础工程。
