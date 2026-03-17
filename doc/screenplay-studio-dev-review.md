## Screenplay Studio 开发文档评审与修改建议（v1）

> 评审对象：`doc/screenplay-studio-dev.md`  
> 参考文档：`doc/screenplay-studio-prd.md`  
> 评审角色：Golang 后端 & 微服务架构师视角  

---

## 1. 总体评价与结论

- **总体匹配度**：当前开发设计文档与 PRD v2.1.0 的核心功能范围、架构思路和里程碑顺序基本对齐，尤其是：
  - 五步流水线（设定 → 剧本 → 资产 → 分镜 → 视频）
  - 权限模型（`lead/member` + Scope 规则）
  - 一键短剧（`GenerationTask` + WebSocket 实时推送）
- **工程落地度**：整体采用「单体 + 清晰分层 + 预留编排层扩展」的思路，适合作为 M1/M2 快速落地的技术方案。
- **主要风险点**：存在几处关键不一致和模糊点，如果不在 M1 之前统一，后续实现和重构成本会较高：
  - 数据存储：MongoDB vs PostgreSQL / SQL 风格表设计混用；
  - `screenplay-api` 职责边界与 AI/任务编排方式不够清晰；
  - 任务队列与 `GenerationTask` 的流转关系未完全落地。

> **建议**：在正式开始 M1 实现前，按本文建议对开发文档做一次集中修订，作为后续实现和 Code Review 的基准版本。

---

## 2. 存储层设计：MongoDB / PostgreSQL 一致性（已按 MongoDB 修正）

### 2.1 当前状态

- 开发文档 2.1 技术栈中，已明确：
  - 数据访问：MongoDB 官方 Go Driver（与 Lemon 一致，不使用 ORM）；
  - 数据存储：MongoDB（业务数据）+ COS/S3（图片/视频）+ Redis（缓存 & 队列）。
- 第 4 章「领域建模与数据库设计」中，已增加说明：
  - 使用「逻辑表结构」描述实体关系，实际实现为 Mongo 集合 + 索引；
  - 给出了 `user` / `project` / `screenplay_version` / `scene` / `character` / `storyboard` / `generation_task` 等集合的 Mongo 索引示例。

### 2.2 后续建议（作为补充而非必须修改）

- 如未来需要 PostgreSQL：
  - 建议在新版本文档中将其定位为**分析型/统计型数据库**（BI/报表/归档），与在线事务型 Mongo 库解耦，通过 ETL 或异步任务同步；
  - 不建议在 v1 将业务读写拆到双主库，以免增加复杂度。

---

## 3. `screenplay-api` 职责边界与 AI/任务编排（P0 必须澄清）

### 3.1 当前设计描述

- PRD 中一键短剧链路：

  预检查（设定 + 剧本）  
  → 剧本解析（Kimi）  
  → 资产并行生成（NanoBanana：场景/角色/道具）  
  → 分镜脚本生成（Kimi）  
  → 分镜视频生成（SeeDance/KLingAI）

- 开发文档 6.1：
  - 在 `internal/pkg/ai` 中封装文本/图像/视频模型客户端；
  - Service 层直接调用这些 Client 完成各步骤；
  - 超时与重试在 Client 内部封装。

- 2.2 / 6 章对任务队列的描述：
  - 可选 Redis Stream/List 或 MQ（RabbitMQ/NATS）；
  - 任务系统有 `GenerationTask` 模型，但「谁消费任务、在哪里执行编排」未写清。

### 3.2 存在的问题

- **`screenplay-api` 的角色略显模糊**：
  - 仅为「同步 API + 简单后台任务」吗？
  - 还是在 v1 里就担当「简化版 orchestrator」（串/并行执行整个一键流程）？

- **`GenerationTask` 与队列/Worker 关系未完全落地：**
  - 创建任务后，是由：
    - 内部 Goroutine 消费（同一进程）？
    - 还是由另一个独立进程/服务消费？

如果不在文档中统一，后续团队成员很容易实现出多种风格，导致可运维性下降。

### 3.3 建议的 v1 最小实现方案

**整体建议：v1 采用「单体服务 + 内嵌 Worker + Redis 队列」模式，由 `screenplay-api` 既负责 API，又负责后台任务消费和简化编排。未来需要时再演进为独立 orchestrator 服务。**

**建议在开发文档中增加一个小节，例如「6.3 GenerationTask 流转与队列集成（v1 实现）」：**

1. **队列选型：**
   - 使用 Redis List 或 Stream：
     - 简化为：初版可以使用 List（`BRPOP` / `BLPOP`）；
     - 若后续需要消费组/多消费者，则升级为 Stream + Consumer Group。

2. **任务创建（以一键短剧为例）：**
   - `POST /api/projects/:id/full_pipeline`：
     - 校验：
       - `GlobalSetting` 已配置；
       - `Screenplay` 非空；
       - 当前团队没有其他 `status = generating` 的项目（或按 PRD 的并发限制）；
     - 创建一条 `GenerationTask`：
       - `type="full_pipeline"`, `status="queued"`, `progress=0`；
     - 写入 Redis 队列一条消息：
       - 包含 `task_id`, `project_id`, `type`, `created_at` 等。

3. **Worker/Goroutine 模式：**
   - 在 `screenplay-api` 内部封装一个 Worker Manager：
     - 启动时按配置（如 `WORKER_CONCURRENCY=5`）起若干个 Goroutine；
     - 每个 Goroutine 阻塞监听 Redis 队列，取到任务后：
       - 将 `GenerationTask.status` 更新为 `running`；
       - 执行一键短剧编排逻辑；
       - 逐步更新 `progress` 字段（例如：0/20/40/60/80/100）。
   - 部署多个 `screenplay-api` 副本时，只要保证队列消费是互斥的（Redis 队列天然支持），即可水平扩展 Worker 能力。

4. **编排逻辑（简化版）：**
   - 定义一个 `FullPipelineRunner`（在 service 层）：
     - `RunFullPipeline(ctx, task *GenerationTask) error`
   - 内部按照 PRD 描述的依赖顺序执行：
     - 剧本解析（Kimi）；
     - 并行调用图像生成（场景/角色/道具）；
     - 等待全部资产完成后生成分镜脚本/分镜图；
     - 最后发起分镜视频生成请求。
   - 每步出错：
     - 写入 `error_message`；
     - 根据模型类型决定是否重试（结合 8.3 的超时和重试策略）；
     - 不回滚已成功生成的资产，允许后续「断点续跑」。

5. **状态机（建议落地到文档中，类似）：**
   - `queued → running → completed | failed | cancelled`；
   - 对每个 `type`（scene/character/prop/storyboard/video/full_pipeline）使用同一套状态机。

> 通过上述约束，可以将「`screenplay-api` = 核心 API 服务 + 简化任务编排 + Worker」这一角色在文档中明确下来，并为未来拆出 `screenplay-orchestrator` 预留空间（届时只需要把 Worker/Runner 迁移出去）。

---

## 4. HTTP / WebSocket 接口与错误处理（P1 建议补充）

### 4.1 HTTP 响应与错误码规范

当前文档中：

- 已定义统一响应结构：

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

建议在开发文档中补充一小节「错误码与 HTTP 状态码规范」，减少实现阶段的歧义。

**建议内容示例：**

- 基本规则：
  - 正常：`HTTP 2xx + code = 0`；
  - 业务/参数错误：`HTTP 4xx + code != 0`；
  - 系统/依赖错误：`HTTP 5xx + code != 0`。

- 错误码命名（示例）：
  - 1xxx：请求/参数级错误
    - 1001：InvalidArgument（参数校验失败）；
    - 1002：Unauthorized（认证信息缺失/无效）；
    - 1003：PermissionDenied（无访问权限）。
  - 2xxx：业务规则错误
    - 2001：ProjectLimitExceeded（用户项目数达到上限）；
    - 2002：StepDependencyNotSatisfied（前置步骤未完成）；
    - 2003：ConcurrentGenerationNotAllowed（已有生成中的项目）。
  - 3xxx：系统/外部依赖错误
    - 3001：AIServiceUnavailable（AI 服务不可用/超时）；
    - 3002：QueuePublishFailed（消息队列写入失败）。

> 实现时可在 `internal/pkg/errors` 抽象一层错误码到 HTTP Status 的映射，避免在 handler 里散落硬编码。

### 4.2 WebSocket 消息规范

文档中已列出 `task_update` / `asset_update` / `project_update` 等消息类型，建议进一步明确消息 Envelope 结构与与 HTTP 接口的一致性：

1. **统一 Envelope：**

   建议所有 WebSocket 消息使用统一包裹结构：

   ```json
   {
     "type": "task_update",
     "ts": 1710000000,
     "request_id": "uuid-optional",
     "project_id": "project-uuid",
     "payload": {
       "task_id": "task-uuid",
       "status": "running",
       "progress": 40,
       "message": "分镜脚本生成中"
     }
   }
   ```

   - `type`：消息类型；
   - `ts`：服务器时间戳；
   - `request_id`：可选，请求链路追踪；
   - `project_id`：用于前端做多项目订阅过滤；
   - `payload`：与具体资源相关的数据。

2. **与 HTTP 接口对齐：**
   - `GET /api/tasks/:id` 返回的字段结构，尽量与 `task_update.payload` 保持一致；
   - WebSocket 仅做「推送」，不引入新的字段语义。

3. **错误/异常情况：**
   - 对于任务失败场景，`task_update` 建议包含：
     - `status = "failed"`；
     - `error_message`（简短可读描述）；
     - 可选 `error_code`（与 HTTP 错误码对应）。

---

## 5. 权限 / Scope / 中间件设计（P1 建议补充）

PRD 中已经定义了角色矩阵与 Scope 规则，开发文档也有对应说明。为了减少后端实现差异，建议在开发文档中增加 **Golang 级别的最小接口约定**。

### 5.1 建议的中间件与上下文模型

1. **用户上下文结构：**

   在 `internal/pkg/auth`（或 `internal/model`）中定义：

   ```go
   type UserRole string

   const (
     RoleLead   UserRole = "lead"
     RoleMember UserRole = "member"
   )

   type UserContext struct {
     UserID string
     TeamID string
     Role   UserRole
   }
   ```

2. **从 Gin Context 中获取：**

   ```go
   func MustUser(ctx *gin.Context) *UserContext {
     // 从 context 中读取，不存在则 panic 或返回 500
   }
   ```

3. **中间件建议：**
   - `AuthContextMiddleware()`：
     - 从 Gateway 注入的 Header 中读取：`X-User-Id`, `X-Team-Id`, `X-User-Role`；
     - 构造 `UserContext` 注入到 `gin.Context`。
   - `RequireRole(roles ...UserRole)`：
     - 检查当前用户是否属于指定角色，否则返回 403。

4. **权限校验位置：**
   - Handler 负责「粗粒度」校验（如 RequireRole）；
   - Service 层负责「细粒度」资源校验：
     - 例如：组员只能操作 `owner_id == 当前用户` 的项目；
     - 组长可以按 `team_id` 维度查看/操作。

> 建议将这些约定以「示意代码」形式写入开发文档，有利于后续团队成员统一风格。

---

## 6. Go 工程结构与实现细节（P1 建议补充）

当前目录结构已较清晰（参考 Lemon），这里补充一些可写入文档的小建议，用于统一实现风格：

### 6.1 配置管理（`internal/config`）

- 建议采用**强类型 Config 结构**，由 `viper` 反序列化，避免在业务代码中直接调用 `viper.GetXxx`。
- 示例结构：

  ```go
  type ServerConfig struct {
    Address      string
    ReadTimeout  time.Duration
    WriteTimeout time.Duration
  }

  type MongoConfig struct {
    URI      string
    Database string
  }

  type RedisConfig struct {
    Addr     string
    Password string
    DB       int
  }

  type AIConfig struct {
    KimiEndpoint       string
    NanoBananaEndpoint string
    // ...
  }

  type Config struct {
    Server ServerConfig
    Mongo  MongoConfig
    Redis  RedisConfig
    AI     AIConfig
  }
  ```

### 6.2 Handler / Service / Repository 分层约定

- `handler`：
  - 负责 HTTP 路由、参数解析、调用 service；
  - 不直接访问数据库或 AI Client。
- `service`：
  - 聚合业务逻辑、权限校验、事务/一致性处理；
  - 调用 repository / AI Client。
- `repository`：
  - 封装 Mongo/Redis 访问；
  - 暴露领域友好的方法（如 `FindProjectsByOwner(ctx, ownerID)`）。

建议在开发文档中增加一个「典型请求链路示例」，如 `POST /api/projects`：

1. Handler 解析参数 + 获取 `UserContext`；
2. 调用 `ProjectService.CreateProject(ctx, user, req)`；
3. Service 中校验项目数上限等业务规则；
4. Repository 写入 `project` 集合；
5. 返回标准响应。

---

## 7. AI Client 与非功能（P2 可迭代补充）

### 7.1 AI Client 超时/重试策略

PRD 8.3 已给出每个模型的超时/并发/降级策略，建议在开发文档 6 章中增加一张简化表格，将这些规则映射到 Go Client 的实现约定，例如：

- Kimi 文本（剧本解析/分镜生成）：
  - 超时：60–90s；
  - 重试：3 次，指数退避；
  - 失败：标记任务/资产为 `failed`，允许重试。
- NanoBanana 图像：
  - 超时：120s；
  - 重试策略：第一次失败尝试降低分辨率，仍失败则切换备选模型或标记失败。
- 视频模型（SeeDance/KLingAI）：
  - 超时：300s；
  - 主模型失败时，自动切换备选模型（如配置中允许）。

### 7.2 可观测性指标

开发文档已提到 Sentry / Prometheus / Grafana，建议补充一张「最小监控指标」表，例如：

- API：
  - QPS、P95 延时、5xx 比例；
- 任务：
  - `GenerationTask` 各状态数量（queued/running/completed/failed）；
- AI 调用：
  - 每个模型的调用成功率、超时次数、平均延时；
- 队列：
  - Redis 队列长度、消费延时。

---

## 8. 修订优先级建议汇总

- **P0（M1 开发前必须完成）**
  - 明确并统一数据库选型（优先推荐 MongoDB），调整技术栈和 4 章描述保持一致；
  - 明确 `screenplay-api` 在 v1 中的职责：
    - API + 任务系统 + 内嵌 Worker + 简化编排；
  - 补充 `GenerationTask` 与队列/Worker 的流转方案（状态机 + 简单序列图/文字流程）。

- **P1（建议在核心接口开发前完成）**
  - 增补错误码与 HTTP Status 规范；
  - 增补权限中间件/`UserContext` 的 Golang 级接口约定；
  - 增补 Handler/Service/Repository 分层示例与典型请求链路。

- **P2（可在迭代中逐步补充）**
  - 细化 AI Client 的超时/重试/降级策略表；
  - 列出第一版可观测性指标清单。

> 按以上建议修订后，`screenplay-studio-dev.md` 将更好地对齐 PRD，并为后续 Golang 实现、任务系统与 AI 集成提供清晰的工程约束，减少实现阶段的沟通与返工成本。

