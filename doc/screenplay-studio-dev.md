## Screenplay Studio 开发设计文档（v1.0）

### 目录

1. 文档信息  
2. 总体技术方案概述  
3. 系统架构设计  
4. 领域建模与数据库设计  
5. 接口设计（后端为主）  
6. AI 编排与模型适配层设计  
7. WebSocket 与实时通知设计  
8. 权限与安全设计  
9. 性能、可靠性与可观测性  
10. 部署与运维（Kubernetes）  
11. 开发里程碑与任务拆解  
12. 后续扩展与开放问题  

---

## 1. 文档信息

| 项目       | 内容                                       |
|------------|--------------------------------------------|
| **文档名称** | Screenplay Studio 开发设计文档             |
| **关联 PRD** | `doc/screenplay-studio-prd.md`             |
| **版本**     | v1.0.0                                    |
| **作者**     | 技术架构师 + 开发团队                       |
| **创建日期** | 2026-03-16                                |
| **最后更新** | 2026-03-16                                |
| **文档状态** | 草案（Draft）                              |

### 1.1 面向读者

- 后端开发（Golang/Gin + WebSocket）
- AI 编排层开发（Python/FastAPI）
- 前端开发（Vue 3 + TS）
- DevOps / 运维（Kubernetes）
- 架构师 / Tech Lead

### 1.2 目标

- 将 PRD 中的业务需求转化为可落地的技术设计与开发任务；
- 统一系统架构、技术栈、数据模型与接口规范；
- 为后续代码实现、测试和部署提供参考依据。

---

## 2. 总体技术方案概述

### 2.1 技术栈确认（参考 Lemon 项目）

- **前端**：Vue 3 + TypeScript + Pinia + Tailwind CSS / Element Plus  
- **核心业务后端（screenplay-api）**：Golang + Gin（整体风格参考 `lemon` 项目）  
  - CLI：`cobra` + `viper`（`screenplay serve` 启动 HTTP 服务）  
  - Web 框架：`gin-gonic/gin`  
  - 日志：`rs/zerolog`（结构化日志，与 Lemon 一致）  
  - 配置：`viper` + `yaml`  
  - 数据访问：MongoDB 官方驱动（与 Lemon 一致，不使用 ORM）  
  - 缓存 / 队列：`redis/go-redis/v9`（后续可扩展为 Stream / List 队列）  
  - 提供 REST API + WebSocket 实时通知（任务进度、生成状态）  
  - 负责权限与数据访问控制、任务创建与状态管理  
- **AI 编排层（screenplay-orchestrator）**：暂不落地，仅作为后续扩展预留  
  - 当前阶段由 `screenplay-api` 直接调用内部/外部 AI 服务完成关键生成步骤  
  - 后续若复杂度提升，再拆分为独立的 Python/FastAPI 服务  
- **任务队列**：Redis（Stream/List）或 MQ（RabbitMQ / NATS）  
- **数据存储**：MongoDB（业务数据）、对象存储（COS/S3，用于图片/视频）、Redis（缓存 & 队列）  

### 2.2 后端项目目录结构（参考 Lemon）

后端整体遵循类似 Lemon 的 Clean Architecture 分层，目录初版规划如下：

```text
screenplay/
├── cmd/                        # CLI 命令入口（参考 lemon/cmd）
│   ├── root.go                 # 根命令：screenplay
│   └── serve.go                # 启动 HTTP API 服务
│
├── internal/                   # 私有应用代码
│   ├── config/                 # 配置管理（Server/DB/Redis/Log 等）
│   ├── server/                 # HTTP Server + 路由 + 中间件
│   ├── handler/                # 接口层（Project/Screenplay/Asset/Task/Team 等）
│   ├── service/                # 业务服务层（聚合领域逻辑）
│   ├── repository/             # 数据访问层（MongoDB，参考 lemon/internal/repository）
│   ├── model/                  # 领域模型（实体/DTO）
│   └── pkg/                    # 通用基础设施（日志、错误码、Redis、ID 等）
│
├── configs/                    # 配置文件（config.yaml / dev.yaml / prod.yaml）
├── deployments/                # Docker / K8s / docker-compose
├── scripts/                    # 脚本（DB 迁移、初始化等）
├── go.mod / go.sum             # Go 模块定义
└── main.go                     # 程序入口（调用 cmd.Execute）
```

> 说明：当前仓库中已创建 `screenplay` Go 模块，并提供了最小可运行骨架（`main.go` + `cmd/root.go` + `cmd/serve.go` + `internal/config` + `internal/server`），后续会按照本节结构逐步完善。

### 2.3 模块边界（v1）

- **screenplay-api（Golang，单体服务）**  
  - 用户/团队/项目/资产/分镜/视频的全部 CRUD 接口；  
  - 权限控制、Scope 规则（组长/组员）；  
  - 任务管理 `GenerationTask` 与队列投递：  
    - 提供创建 / 查询任务的 HTTP 接口；  
    - 将任务写入 Redis 队列；  
    - 内嵌 Worker Goroutine 从队列消费并执行简化的一键短剧编排（见第 6 章）。  
  - WebSocket 推送任务状态与资产生成状态。  

- **（预留）screenplay-orchestrator（Python）**  
  - v1 不实现，仅作为未来需求增长时的扩展点；  
  - 演进方向：将目前内嵌在 `screenplay-api` 的 Worker / 编排逻辑迁移为独立服务，通过 HTTP + 队列与 `screenplay-api` 交互。  
---

## 3. 系统架构设计

### 3.1 系统架构图（文字版）

```text
用户浏览器 (Vue 3 SPA + WebSocket)
    ↓ HTTPS/REST + WebSocket
API Gateway (Nginx/Kong)
    ↓
screenplay-api (Golang/Gin)
    ├── REST API
    ├── WebSocket (任务/状态推送)
    ├── 访问 MongoDB / Redis / 对象存储
    └── 调用内部 AI 客户端（预留独立编排层扩展能力）
        ↓
AI Worker (Python)
    ├── 文本生成 (Kimi)
    ├── 图像生成 (NanoBanana / 备选模型)
    └── 视频生成 (SeeDance2.0 / KLingAI)
        ↓
MongoDB / 对象存储 / Redis
```

### 3.2 服务间调用关系（当前阶段）

- 前端通过 API Gateway 访问 `screenplay-api`；  
- `screenplay-api`：  
  - 直接读写 MongoDB / Redis；  
  - 通过内部 AI Client/SDK 调用 Kimi / NanoBanana / 视频模型等服务；  
  - 可选：通过 Redis/MQ 投递具体生成任务（如重新生成单个场景图）；  
  - 接收 Worker / 回调服务更新 `GenerationTask` 与资产状态，并通过 WebSocket 推送前端。  

---

## 4. 领域建模与数据库设计

> 本章基于 PRD 第 11 章的数据模型，并补充字段与索引，**逻辑上仍以“表”形式描述实体关系，实际落地采用 MongoDB 集合与索引设计**（实现方式参考 `lemon/internal/model` 与 `lemon/internal/repository`）。

### 4.1 核心实体与关系

简化 ER：

```text
User (N)──(1) Team    User.role = lead | member
Team (1)──(N) Project

Project (1)──(1) GlobalSetting
Project (1)──(1) Screenplay
Project (1)──(N) ScreenplayVersion
Project (1)──(N) GenerationTask

Project (1)──(N) Scene──(N) SceneImage[4视角]
Project (1)──(N) Character──(N) CharacterForm──(N) CharacterImage + (1) VoiceSetting
Project (1)──(N) Prop──(N) PropImage
Project (1)──(N) Storyboard──(1) StoryboardVideo
Storyboard (N)──(N) Scene/Character/Prop [关联]
```

### 4.2 集合设计（逻辑表概要）

#### 4.2.1 Team / User

- `team`  
  - id(UUID), name, created_at, updated_at  
- `user`  
  - id(UUID), display_name, avatar_url, team_id, role(`lead|member`), created_at, updated_at  

索引（Mongo 示例）：

- `user` 集合：`{ team_id: 1, role: 1 }`（团队成员查询）  

#### 4.2.2 Project / GlobalSetting / Screenplay

- `project`  
  - id, owner_id(FK→user), team_id(FK→team)  
  - name, cover_url, current_step(1-5), status(`draft|generating|completed|failed`)  
  - created_at, updated_at, deleted_at  

- `global_setting`  
  - id, project_id(FK, Unique)  
  - aspect_ratio(`9:16|16:9|1:1`)  
  - asset_prompt_model, storyboard_prompt_model, video_models(string[])  
  - scene_prompt_template, character_prompt_template, prop_prompt_template, storyboard_prompt_template  
  - created_at, updated_at  

- `screenplay` / `screenplay_version`  
  - 当前稿件与历史版本（保留最近 20 个）  

索引（Mongo 示例）：

- `project` 集合：  
  - `{ owner_id: 1, updated_at: -1 }`：组员项目列表  
  - `{ team_id: 1, updated_at: -1 }`：组长项目列表  
  - `{ team_id: 1, status: 1 }`：检查并发生成限制  
- `screenplay_version` 集合：  
  - `{ screenplay_id: 1, version_number: -1 }`：历史版本查询  

#### 4.2.3 资产与分镜

- `scene` / `scene_image`  
- `character` / `character_form` / `character_image`  
- `prop` / `prop_image`  
- `storyboard` / `storyboard_video`  

均包含：

- `status` 枚举：`pending|generating|completed|failed`  
- `prompt_data`：JSONB，用于存储提示词编辑系统表单数据  

排序索引（Mongo 示例）：

- `scene` 集合：`{ project_id: 1, order: 1 }`  
- `character` 集合：`{ project_id: 1, order: 1 }`  
- `storyboard` 集合：`{ project_id: 1, order: 1 }`  

#### 4.2.4 GenerationTask

- 字段：  
  - id, project_id  
  - type(`full_pipeline|scene|character|prop|storyboard|video`)  
  - status(`queued|running|completed|failed|cancelled`)  
  - progress(0-100)  
  - started_at, completed_at  
  - error_message, retry_count, max_retries(默认3)  
  - created_at, updated_at  

索引（Mongo 示例）：

- `generation_task` 集合：`{ project_id: 1, status: 1 }`：查询项目任务状态  

#### 4.2.5 通用规范

- 所有核心实体：`created_at`, `updated_at`, `deleted_at`（软删除），MongoDB 中使用 `Date` 类型字段  
- 软删除数据 30 天后由定时任务物理清理（按集合和 `deleted_at` 过滤）  

---

## 5. 接口设计（后端为主）

> 以 REST 风格为主，后续可根据需要生成 OpenAPI/Swagger 文档。

### 5.1 通用约定

- Base URL：`/api`  
- 响应格式：  

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

- 失败时 `code != 0`，`message` 为错误描述。  
- 所有接口从 Gateway 注入的 Header 中获取用户信息：  
  - `X-User-Id`, `X-Team-Id`, `X-User-Role`。  

### 5.2 项目管理（首页）

- `GET /api/projects`  
  - 组员：仅返回 `owner_id = 当前用户` 的项目  
  - 组长：支持 `?scope=team` 返回当前团队所有项目  
- `POST /api/projects`  
  - Body：`{ "name": "短剧标题" }`  
  - 逻辑：  
    - 限制单用户项目数 ≤ 50  
    - 创建时自动绑定 `owner_id` 与 `team_id`  
- `GET /api/projects/:id`  
- `DELETE /api/projects/:id`  
  - 软删除，标记 `deleted_at`  
- `PATCH /api/projects/:id`  
  - 支持更新 `name`、`cover_url`、`current_step`、`status` 等  

### 5.3 全局设定（步骤 1）

- `GET /api/projects/:id/settings`  
- `PUT /api/projects/:id/settings`  
  - 校验：画面比例、模型枚举、video_models 非空  

### 5.4 剧本模块（步骤 2）

- `GET /api/projects/:id/screenplay`  
- `PUT /api/projects/:id/screenplay`  
  - 自动写入 `screenplay` 与新增一条 `screenplay_version`  
  - 文本限制 ≤ 10000 字  
- `GET /api/projects/:id/screenplay/versions`  
- `POST /api/projects/:id/screenplay/versions/:versionNumber/restore`  
  - 将指定版本内容恢复为当前版本  
- `POST /api/projects/:id/screenplay/import`  
  - 上传 `.txt` / `.docx`，后端解析为文本写入剧本  

### 5.5 资产模块（步骤 3）

- 场景  
  - `GET /api/projects/:id/scenes`  
  - `POST /api/projects/:id/scenes/regenerate_all`  
  - `POST /api/projects/:id/scenes/:sceneId/regenerate`  
- 角色  
  - `GET /api/projects/:id/characters`  
  - `POST /api/projects/:id/characters/:characterId/regenerate`  
  - 形态/图片相关接口：`/character_forms` `/character_images`  
- 道具  
  - `GET /api/projects/:id/props`  
  - `POST /api/projects/:id/props`（添加自定义道具）  
  - `POST /api/projects/:id/props/:propId/regenerate`  

所有「重新生成」接口仅创建 `GenerationTask` 与队列任务，不直接同步调用 AI。

### 5.6 分镜脚本（步骤 4）

- `GET /api/projects/:id/storyboards`  
- `POST /api/projects/:id/storyboards`（手动添加）  
- `PATCH /api/storyboards/:id`（编辑内容）  
- `PATCH /api/projects/:id/storyboards/reorder`  
  - Body：`[{ "id": "uuid", "order": 1 }, ...]`  
  - 同时自动更新 `shot_id`（镜号）  
- `POST /api/projects/:id/storyboards/regenerate`  
  - 触发分镜脚本整体重生成任务  

### 5.7 分镜视频（步骤 5）

- `GET /api/projects/:id/storyboard_videos`  
- `POST /api/storyboards/:id/video/regenerate`  
- `POST /api/storyboards/:id/video/replace`  
  - 上传自定义视频，更新 `video_url`  
- `GET /api/storyboards/:id/video/download`  
  - 302 重定向到对象存储签名 URL  

### 5.8 一键短剧与任务系统

- `POST /api/projects/:id/full_pipeline`  
  - 校验：  
    - 已配置 `GlobalSetting`  
    - `Screenplay` 非空  
    - 当前团队没有其他 `status='generating'` 的项目（或按 PRD 约束仅允许一个）  
  - 行为：  
    - 创建 `GenerationTask(type='full_pipeline', status='queued')`  
    - 写入 Redis 队列一条全流程任务消息（包含 `task_id` / `project_id` 等）  
    - 由 `screenplay-api` 内部的 Worker（Goroutine 池）从队列消费并执行一键短剧编排  
- `GET /api/projects/:id/tasks`  
- `GET /api/tasks/:id`  

### 5.9 团队管理与管理面板

- 成员管理（仅 `role=lead`）  
  - `GET /api/team/members`  
  - `POST /api/team/members/invite`  
  - `DELETE /api/team/members/:userId`  
  - `PATCH /api/team/members/:userId/role`  
- 项目与资源统计  
  - `GET /api/team/projects`（支持按成员/状态筛选）  
  - `GET /api/team/stats`（项目数量、完成度、本周产出趋势）  
  - `GET /api/team/resources`（AI 调用量、存储用量等）  

---

## 6. AI 集成与后续编排层设计（预留）

> 当前阶段：不单独拆出 AI 编排服务，由 `screenplay-api` 内部通过 Go Client 调用各类模型服务；本章主要描述接口与扩展点，供后续需要时演进为独立编排层。

### 6.1 当前阶段的 AI 集成方式（Go 内嵌）

- 在 `internal/pkg/ai`（预留目录）中封装：  
  - 文本模型客户端（如 Kimi/OpenAI 兼容接口）  
  - 图像模型客户端（NanoBanana）  
  - 视频模型客户端（SeeDance/KLingAI）  
- Service 层调用上述 Client 完成：剧本解析、资产生成、分镜脚本生成、分镜视频生成等能力。  
- 超时与重试：统一在 Client 内部封装（可借鉴 Lemon 中 Eino 的封装思想，但这里直接用 HTTP Client 实现）。  

### 6.2 后续可选的编排层抽象（仅保留思路）

- 若后续需要拆分为独立的 `screenplay-orchestrator` 服务，可参考：  
  - 保留一个语言无关的 `ModelAdapter` 抽象（文本/图像/视频）；  
  - 将当前 `internal/pkg/ai` 中的 Go Client 演进为调用编排层 HTTP API；  
  - 在编排层内部实现完整的“一键短剧”流程编排和回调。  

---

## 7. WebSocket 与实时通知设计

### 7.1 连接与订阅

- 入口：`GET /ws`（由 `screenplay-api` 提供）  
- 协议：  
  - 鉴权沿用 HTTP（从 Cookie / Header 中提取用户信息）；  
  - 客户端可发送：  

```json
{ "action": "subscribe", "project_id": "uuid" }
{ "action": "unsubscribe", "project_id": "uuid" }
```

### 7.2 消息类型

- `task_update`：任务状态/进度更新  
- `asset_update`：单个资产（场景/角色/道具/分镜/视频）状态更新  
- `project_update`：项目整体状态变更（如从 generating → completed）  

示例：

```json
{
  "type": "task_update",
  "project_id": "xxx",
  "task_id": "yyy",
  "payload": {
    "status": "running",
    "progress": 40,
    "message": "分镜脚本生成中"
  }
}
```

### 7.3 服务端实现要点（Golang）

- 维护连接 Hub：  
  - `map[userID]*Connection`  
  - `map[projectID][]*Connection`  
- 提供通用推送方法：  
  - `NotifyTaskUpdate(projectID, taskID, payload)`  
  - `NotifyAssetUpdate(projectID, assetType, assetID, payload)`  
- 心跳机制：  
  - 前端每 30s 发送 `ping`，后端 `pong`；  
  - 超时后清理连接。  

---

## 8. 权限与安全设计

### 8.1 身份认证

- 统一由公司内部 SSO/LDAP 完成；  
- API Gateway 在请求头中注入用户与团队信息；  
- `screenplay-api` 不实现登录，但通过中间件统一解析并校验 Header。  

### 8.2 授权与 Scope

- 角色：`lead`（组长） / `member`（组员）  
- 权限矩阵与 PRD 10.1.1 保持一致：  
  - 组员只能访问与操作 `owner_id = 自己` 的项目；  
  - 组长可按 `team_id` 维度访问全组项目与统计，并可进行成员管理。  
- 中间件：  
  - `RequireRole(lead)`：仅组长可访问的接口；  
  - `CheckOwnershipOrLead(resourceOwnerID)`：资源操作时校验 owner 或 lead。  

### 8.3 安全控制

- 全站 HTTPS（TLS 1.2+），由 Gateway 终结；  
- 接口层限流（按用户 / 团队 / IP）；  
- 审计日志：记录关键操作（成员管理、项目删除、角色变更等）。  

---

## 9. 性能、可靠性与可观测性

### 9.1 性能

- 符合 PRD 9.1 中指标：  
  - API P95 ≤ 200ms；  
  - WebSocket 延迟 ≤ 1s；  
  - 编辑器操作延时 ≤ 50ms（主要在前端）。  
- 数据库层：  
  - 按 PRD 11.4 索引策略添加复合索引；  
  - 高频列表（项目列表、统计）通过 Redis 做轻量缓存（TTL 30–60s）。  

### 9.2 可靠性

- 自动保存：前端每 30s 提交剧本内容，后端增量写入；  
- 任务容错：  
  - 超时 → 等待 + 重试（最多 3 次）；  
  - 单步失败不影响其他步骤，支持断点续跑。  

### 9.3 可观测性

- 接入 APM（如 Sentry / Prometheus + Grafana）：  
  - 监控 API 错误率、AI 成功率、队列积压情况；  
  - 告警规则：错误率 > 1% / AI 成功率 < 90% 时报警。  

---

## 10. 部署与运维（Kubernetes）

### 10.1 资源规划（初版）

- `screenplay-api`（Golang）  
  - 副本：3  
  - HPA：CPU > 60% / QPS 指标自动扩容至最多 10 副本  
- `screenplay-orchestrator`（Python）  
  - 副本：2，按任务量水平扩展  
- `ai-worker-text` / `ai-worker-image` / `ai-worker-video`  
  - 按 PRD 9.1.1 并发目标（AI Worker 并发 20）分配 Pod 数与并发度  

### 10.2 关键 K8s 资源

- `Deployment`：各服务部署  
- `Service`：内部访问（ClusterIP）  
- `Ingress`：暴露前端与 `screenplay-api` HTTP/WS  
- `ConfigMap`：非敏感配置（模型列表、超时、QPS 限制）  
- `Secret`：AI API Key、DB 密钥、对象存储密钥等  

---

## 11. 开发里程碑与任务拆解

### 11.1 里程碑划分（与 PRD 17.2 对齐）

1. **基础框架**  
   - 项目脚手架（前后端）  
   - 数据库集合与索引设计（MongoDB）  
   - 权限系统骨架（角色/Scope 中间件）  
2. **核心流水线**  
   - 全局设定  
   - 剧本编辑器（含历史版本）  
   - 资产生成集成（NanoBanana）  
   - 分镜脚本 + 分镜图  
   - 分镜视频生成（SeeDance/KLingAI）  
3. **权限与团队**  
   - 组长/组员角色逻辑  
   - 管理面板（成员/项目/资源统计）  
4. **体验打磨**  
   - Onboarding、空状态、提示词编辑  
   - 视图切换、历史版本优化  
5. **AI 模型扩展（可选）**  
   - 丰富 AI Client/适配层，实现更多模型接入与灰度发布，如有需要再拆分独立编排服务。  

### 11.2 后端任务示例（M1-M2）

- 初始化 `screenplay-api` 项目结构与通用组件（配置、日志、中间件、错误码）  
- 实现 User/Team/Project/GlobalSetting/Screenplay 相关 Mongo 集合与 Repository  
- 完成：  
  - 项目列表/创建/删除接口  
  - 全局设定接口  
  - 剧本编辑 + 历史版本接口  
- 搭建 WebSocket 服务与简单任务推送 Demo  
- 实现 `GenerationTask` 相关表与基础接口  
- 实现基础 AI Client：Kimi 文本调用 + NanoBanana 图像调用的适配器骨架（在 `screenplay-api` 内部）。  

---

## 12. 后续扩展与开放问题

- 多团队 / 多租户扩展：当前按单团队设计，未来是否需要组织维度？  
- AI 模型灰度与 A/B 实验：是否需要在适配层引入流量分配与实验框架？  
- 内容审核与合规：生成内容是否需要接入内部审核服务？  
- 日志与数据脱敏：对内部敏感剧本和资产访问的审计要求？  

> 以上为 Screenplay Studio 的首版开发设计文档，将在实际开发过程中根据反馈持续更新和细化（特别是接口字段与数据库 DDL）。  

