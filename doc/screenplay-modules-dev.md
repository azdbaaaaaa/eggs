## Screenplay Studio 功能模块开发文档（v1）

### 目录

1. 模块概览与依赖关系  
2. 项目模块（Project）  
3. 全局设定模块（Global Setting）  
4. 剧本模块（Screenplay）  
5. 资产模块（Scene / Character / Prop）  
6. 分镜脚本模块（Storyboard Script）  
7. 分镜视频模块（Storyboard Video）  
8. 一键短剧与任务模块（Full Pipeline & GenerationTask）  
9. 团队与权限模块（Team & Permission）  
10. 管理面板模块（Management Dashboard）  
11. 通知与实时模块（Notification & WebSocket）  
12. 推荐开发顺序（按依赖）  

---

## 1. 模块概览与依赖关系

> 本文从功能视角拆分模块，底层技术细节（Mongo/Redis/队列/状态机等）参见 `screenplay-studio-dev.md`。

### 1.1 模块一览

- 项目模块（Project）  
- 全局设定模块（Global Setting）  
- 剧本模块（Screenplay）  
- 资产模块（Scene / Character / Prop）  
- 分镜脚本模块（Storyboard Script）  
- 分镜视频模块（Storyboard Video）  
- 一键短剧与任务模块（Full Pipeline & GenerationTask）  
- 团队与权限模块（Team & Permission）  
- 管理面板模块（Management Dashboard）  
- 通知与实时模块（Notification & WebSocket）  

### 1.2 依赖关系（来自 PRD 10.5）

```text
项目(Project)
  └→ 全局设定(GlobalSetting)       # 必须先于所有生成操作完成
       └→ 剧本(Screenplay)         # 必须先于资产生成
            ├→ 场景资产(Scene) ─┐
            ├→ 角色资产(Character) ─┤  # 可并行，但均依赖剧本解析完成
            └→ 道具资产(Prop) ────┘
                    └→ 分镜脚本(Storyboard)   # 依赖所有 Must 资产完成
                         └→ 分镜视频(StoryboardVideo) # 依赖分镜脚本完成

权限系统（Team & Permission）：所有模块公共依赖  
管理面板（Management Dashboard）：依赖项目/任务/资产等核心数据  
通知模块（WebSocket）：依赖任务/资产/项目模块的状态变化  
```

---

## 2. 项目模块（Project）

### 2.1 功能范围（对应 PRD 6.2.1, US-001, US-011）

- 创建短剧项目：输入项目名称，绑定创建者（owner）与所属团队（team）。  
- 项目列表展示：按更新时间倒序卡片展示，组员仅见自己的项目，组长可见全组项目。  
- 项目详情入口：点击卡片进入五步流水线（根据 current_step 定位当前步骤）。  
- 项目删除：软删除（标记 `deleted_at`），组长和项目 owner 可操作。  

### 2.2 主要接口（后端）

- `GET /api/projects`：  
  - 组员：仅返回 `owner_id = 当前用户` 的项目；  
  - 组长：支持 `?scope=team` 返回当前团队所有项目。  
- `POST /api/projects`：创建项目，自动填充 `owner_id` / `team_id`。  
- `GET /api/projects/:id`：项目详情。  
- `PATCH /api/projects/:id`：更新名称、封面、当前步骤、整体状态。  
- `DELETE /api/projects/:id`：软删除。  

### 2.3 业务约束

- 单用户最多 50 个项目（PRD 6.2.1）。  
- 同一团队同一时刻仅允许 1 个项目处于 `generating` 状态（与任务模块联动）。  

---

## 3. 项目设置模块（Project Settings）

### 3.1 功能范围（PRD 6.2.2, US-002）

- 配置画面比例（9:16，预留 16:9/1:1）。  
- 选择资产提示词模型 / 分镜提示词模型（当前为 Kimi）。  
- 选择视频模型（SeeDance2.0 / KLingAI，可多选）。  
- 配置四类提示词模板：场景 / 人物 / 道具 / 分镜（弹窗编辑）。  

### 3.2 接口

- `GET /api/projects/:id/settings`  
- `PUT /api/projects/:id/settings`  

### 3.3 业务约束

- aspect_ratio：枚举，必填，默认 `9:16`。  
- video_models：至少 1 个。  
- 模板文本长度 ≤ 5000 字。  
- 一键短剧前置条件：对应项目必须存在有效的项目设置（Project Settings）。  

---

## 4. 剧本模块（Screenplay）

### 4.1 功能范围（PRD 6.2.3, US-003）

- 文本编辑器：输入 ≤ 10000 字的剧本内容。  
- 自动保存：每 30s 自动保存当前稿。  
- 历史版本：保留最近 20 个版本，可恢复指定版本为当前稿。  
- 导入剧本：上传 `.txt` / `.docx` 文件，后台解析为文本。  
- 一键短剧入口：从剧本页面触发全流程。  

### 4.2 接口

- `GET /api/projects/:id/screenplay`：获取当前稿。  
- `PUT /api/projects/:id/screenplay`：更新当前稿，并写入一条 `ScreenplayVersion`。  
- `GET /api/projects/:id/screenplay/versions`：列出历史版本。  
- `POST /api/projects/:id/screenplay/versions/:versionNumber/restore`：恢复版本。  
- `POST /api/projects/:id/screenplay/import`：导入文件。  

### 4.3 业务约束

- 文本长度 ≤ 10000 字，超限阻止输入或保存。  
- 历史版本超过 20 个时自动清理最旧记录。  
- 一键短剧必须在剧本非空的前提下才允许触发。  

---

## 5. 资产模块（Scene / Character / Prop）

### 5.1 通用说明（PRD 6.2.4, US-005/006/007）

- 三类资产共用顶部 Tab：场景 N / 角色 N / 道具 N。  
- 所有资产有统一状态：`pending|generating|completed|failed`（用于圆点标记和重试）。  
- 所有资产支持提示词弹窗编辑（字段见 PRD 6.2.7）。  

### 5.2 场景资产（Scene & SceneImage）

- 功能：  
  - 生成并管理每个场景的四视角图（东/南/西/北）。  
  - 预览大图、下载单张 PNG（2048×2048）。  
  - 单场景重生成 / 全部场景批量重生成。  
- 接口示例：  
  - `GET /api/projects/:id/scenes`  
  - `POST /api/projects/:id/scenes/regenerate_all`  
  - `POST /api/projects/:id/scenes/:sceneId/regenerate`  

### 5.3 角色资产（Character / CharacterForm / CharacterImage）

- 功能：  
  - 按角色列表展示，每个角色支持多形态（服装/表情）。  
  - 每个形态包含三视图（正/侧/背）+ 全身照。  
  - 预览 / 下载 / 替换图片；配置配音音色并试听。  
  - 基于提示词重新生成角色图。  
- 接口示例：  
  - `GET /api/projects/:id/characters`  
  - `POST /api/projects/:id/characters/:characterId/regenerate`  
  - 相关子接口：`/character_forms`, `/character_images`。  

### 5.4 道具资产（Prop / PropImage）

- 功能：  
  - 管理道具列表及多形态图片。  
  - 添加自定义道具（名称 + 上传图片）。  
  - 基于提示词重新生成。  
- 接口示例：  
  - `GET /api/projects/:id/props`  
  - `POST /api/projects/:id/props`  
  - `POST /api/projects/:id/props/:propId/regenerate`  

---

## 6. 分镜脚本模块（Storyboard Script）

### 6.1 功能范围（PRD 6.2.5, US-008）

- 分镜列表视图：展示所有分镜条目及整体进度。  
- 分镜内容：每条分镜包含分镜图（线稿）、关联资产、脚本信息（shot_id、content、scene_description、dialogue、action_status 等）。  
- 视图切换：列表 / 卡片视图。  
- 编辑与生成：编辑分镜内容并重新生成分镜脚本 & 分镜图。  
- 排序与新增：拖拽排序自动重编 `shot_id`，可手动新增分镜。  

### 6.2 接口

- `GET /api/projects/:id/storyboards`  
- `POST /api/projects/:id/storyboards`（手动添加）  
- `PATCH /api/storyboards/:id`（编辑内容）  
- `PATCH /api/projects/:id/storyboards/reorder`（排序）  
- `POST /api/projects/:id/storyboards/regenerate`（整体重生成）  

### 6.3 业务约束

- 单项目最大 100 个分镜；新增时若达上限返回错误。  
- 拖拽排序后自动更新 `order` 和 `shot_id`。  

---

## 7. 分镜视频模块（Storyboard Video）

### 7.1 功能范围（PRD 6.2.6, US-009）

- 分镜视频列表：展示每条分镜的视频生成状态和进度。  
- 视频生成：基于分镜图和脚本调用视频模型生成视频（图生视频）。  
- 预览与下载：支持在线预览、下载单条视频（MP4 1080×1920 30fps）或批量下载为 ZIP。  
- 替换与重生成：允许上传自定义视频替换，或触发重新生成。  

### 7.2 接口

- `GET /api/projects/:id/storyboard_videos`  
- `POST /api/storyboards/:id/video/regenerate`  
- `POST /api/storyboards/:id/video/replace`  
- `GET /api/storyboards/:id/video/download`（302 跳转到对象存储 URL）  

---

## 8. 一键短剧与任务模块（Full Pipeline & GenerationTask）

### 8.1 功能范围（PRD 6.2.3, 6.2.4, 6.2.5, 6.2.6, 8.3, US-004）

- 一键触发从剧本到视频的完整流水线：  
  - 预检查（设定 + 剧本）；  
  - 剧本解析（Kimi）；  
  - 场景/角色/道具资产并行生成（NanoBanana）；  
  - 分镜脚本 + 分镜图生成（Kimi + 图像模型）；  
  - 分镜视频生成（SeeDance/KLingAI）。  
- 任务管理：  
  - 记录每次一键短剧或单步重试为一条 `GenerationTask`；  
  - 使用状态机控制任务状态与重试。  

### 8.2 接口

- `POST /api/projects/:id/full_pipeline`：创建 `GenerationTask(type='full_pipeline', status='queued')` 并写入队列。  
- `GET /api/projects/:id/tasks`：按项目列出任务。  
- `GET /api/tasks/:id`：任务详情。  
- 各资产/分镜/视频重试接口统一创建对应类型的 `GenerationTask` 并入队。  

### 8.3 状态机（概念）

- 任务状态：`queued → running → completed | failed | cancelled`。  
- 每个资产也有自己的状态：`pending → generating → completed | failed`，失败可重试回到 `generating`。  
- 实现细节在代码层使用 FSM 库（如 `looplab/fsm`）和条件更新完成。  

---

## 9. 团队与权限模块（Team & Permission）

### 9.1 功能范围（PRD 6.2.1, 6.2.8, 10.1.1）

- 角色：  
  - 组长（lead）：团队管理者，拥有全组可视和管理权限。  
  - 组员（member）：普通成员，仅可操作和查看自己的项目。  
- 团队成员管理：邀请成员、移除成员、变更角色。  
- 数据访问 Scope：组员按 `owner_id` 过滤，组长可按 `team_id` 查看全组数据。  

### 9.2 接口

- `GET /api/team/members`  
- `POST /api/team/members/invite`  
- `DELETE /api/team/members/:userId`  
- `PATCH /api/team/members/:userId/role`  
- `GET /api/team/projects`（全组项目）  
- `GET /api/team/stats` / `GET /api/team/resources`（统计）。  

---

## 10. 管理面板模块（Management Dashboard）

### 10.1 功能范围（PRD 6.2.8）

- 成员管理：成员列表、邀请/移除、角色变更。  
- 项目总览：按成员/状态筛选全组项目，查看本周产出等。  
- 资源用量统计：AI 调用次数、存储用量、趋势图。  

### 10.2 权限

- 仅 `role = lead` 的用户可访问管理面板；组员访问返回 403。  

---

## 11. 通知与实时模块（Notification & WebSocket）

### 11.1 功能范围（PRD 6, 7 章）

- WebSocket 长连接：`GET /ws`。  
- 订阅管理：前端基于 `project_id` 订阅/取消订阅。  
- 消息类型：  
  - `task_update`：任务状态/进度更新；  
  - `asset_update`：资产状态更新；  
  - `project_update`：项目整体状态变更。  

### 11.2 消息结构（建议）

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
    "message": "分镜脚本生成中",
    "error_code": null,
    "error_message": null
  }
}
```

---

## 12. 推荐开发顺序（按功能模块依赖）

> 基于 PRD RICE 排序和依赖关系，建议后端按以下顺序交付：

1. **项目模块 + 团队与权限模块**  
   - Project CRUD、首页项目列表；  
   - Team/User 基础模型与角色鉴权（lead/member）。  
2. **全局设定模块**  
   - GlobalSetting 接口与校验逻辑。  
3. **剧本模块**  
   - 文本编辑、自动保存、历史版本、导入接口。  
4. **资产模块（场景/角色/道具）**  
   - 数据结构 + 基础 CRUD；  
   - 先接简单的重新生成占位逻辑，再逐步接入 AI Client。  
5. **分镜脚本模块**  
   - Storyboard 数据结构 + CRUD + 排序；  
   - 接入分镜脚本生成。  
6. **分镜视频模块**  
   - StoryboardVideo 模型 + 生成/预览/下载接口。  
7. **一键短剧与任务模块**  
   - GenerationTask 状态机 + Redis 队列 + Worker；  
   - 串起 2-6 的调用链路。  
8. **通知与实时模块**  
   - WebSocket Hub + 与任务/资产/项目集成。  
9. **管理面板模块**  
   - 团队成员管理、项目总览、统计接口。  

