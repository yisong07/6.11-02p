# 短视频脚本分镜协作与拍摄交付运营结算复核 API

## 项目简介

本项目是一个纯后端 API 服务，专注于短视频脚本分镜协作与拍摄交付运营结算复核的领域规则和数据服务。技术栈采用 Go + Echo + SQLite，提供可靠的记录、批量预检、异常判定和统计聚合功能。

## 技术栈

- **语言**: Go 1.21+
- **Web框架**: Echo v4
- **数据库**: SQLite
- **架构**: 分层架构（Handler -> Service -> Repository -> Model）

## 核心数据实体（8个）

1. **脚本段落 (ScriptParagraph)**: 编号、名称、状态、负责人、截止时间、来源渠道、风险等级
2. **分镜卡 (StoryboardCard)**: 编号、名称、状态、负责人、来源渠道、风险等级、处理结论
3. **拍摄场次 (Scene)**: 编号、名称、状态、负责人、风险等级、处理结论、复核意见
4. **道具清单 (PropList)**: 编号、名称、状态、负责人、处理结论、复核意见、版本号
5. **演员档期 (ActorSchedule)**: 编号、名称、状态、负责人、复核意见、版本号、金额
6. **交付片段 (DeliveryClip)**: 编号、名称、状态、负责人、版本号、金额、证据别名
7. **补拍请求 (ReshootRequest)**: 编号、名称、状态、负责人、金额、证据别名
8. **短视频记录 (ShortVideoRecord)**: 编号、名称、状态、负责人、证据别名

## 核心功能模块（8个）

1. **脚本段落与分镜卡资源模型 API**: 分页、筛选、排序、详情、状态流转
2. **拆分分镜服务层**: 领域动作、状态校验、变更日志、异常原因输出
3. **分镜缺道具异常判定 API**: 阈值、时间窗口、历史记录、对象等级、解释结果
4. **批量导入预检 API**: 重复、缺失、字段格式、引用关系、业务冲突检测
5. **分镜完成率统计聚合 API**: 按负责人、批次、状态、渠道、时间范围聚合，含分项解释
6. **规则配置 API**: 本地规则、权重、阈值、版本号、生效窗口
7. **审计快照 API**: 旧值、新值、操作原因、处理结论、回滚建议
8. **Seed 初始化与接口测试**: 初始化脚本、样例数据、curl/HTTP 文件、重置接口

## 领域专属业务规则（5条）

1. **分镜完成率计算**: 综合脚本段落状态、分镜卡完整度、拍摄场次处理进度和历史异常次数，输出可解释分项
2. **异常阻塞归档**: 分镜缺道具或演员档期冲突时，阻止进入最终归档，输出责任对象、影响范围、建议动作、处理时限
3. **版本快照保留**: 拆分分镜不覆盖历史记录，生成版本快照，保留旧值、新值、原因、操作者别名、复核结论
4. **批次冲突检测**: 同批次内拍摄场次与道具清单存在时间窗口、额度、容量、版本或状态冲突时，进入异常队列并给出冲突解释
5. **优先级计算**: 根据分镜完成率、补拍率、交付准时率和关闭时长计算优先级，用于排序、颜色标记、SLA 倒计时或批量处理顺序

## 安装与初始化

### 1. 安装依赖

```bash
go mod download
```

### 2. 初始化数据库

```bash
# 方式一：使用脚本
chmod +x scripts/init.sh
./scripts/init.sh

# 方式二：使用命令
go run ./src/cmd seed
```

### 3. 启动服务

```bash
# 方式一：使用脚本
chmod +x scripts/start.sh
./scripts/start.sh

# 方式二：使用命令
go run ./src/cmd

# 服务将在 http://localhost:8080 启动
```

## 数据重置

```bash
# 方式一：使用脚本
chmod +x scripts/reset.sh
./scripts/reset.sh

# 方式二：使用命令
go run ./src/cmd reset

# 方式三：使用 API
curl -X POST http://localhost:8080/api/v1/seed/reset
```

## API 端点（12+）

### 脚本段落 API
- `POST /api/v1/script-paragraphs` - 创建脚本段落
- `GET /api/v1/script-paragraphs` - 获取脚本段落列表（分页、筛选、排序）
- `GET /api/v1/script-paragraphs/:id` - 获取单个脚本段落详情
- `PUT /api/v1/script-paragraphs/:id` - 更新脚本段落
- `DELETE /api/v1/script-paragraphs/:id` - 删除脚本段落
- `POST /api/v1/script-paragraphs/status-transition` - 状态流转

### 分镜卡 API
- `POST /api/v1/storyboard-cards` - 创建分镜卡
- `GET /api/v1/storyboard-cards` - 获取分镜卡列表
- `GET /api/v1/storyboard-cards/:id` - 获取单个分镜卡详情
- `PUT /api/v1/storyboard-cards/:id` - 更新分镜卡
- `DELETE /api/v1/storyboard-cards/:id` - 删除分镜卡
- `POST /api/v1/storyboard-cards/split` - 从脚本段落拆分分镜卡

### 拍摄场次 API
- `POST /api/v1/scenes` - 创建拍摄场次
- `GET /api/v1/scenes` - 获取拍摄场次列表
- `GET /api/v1/scenes/:id` - 获取单个拍摄场次详情
- `PUT /api/v1/scenes/:id` - 更新拍摄场次
- `DELETE /api/v1/scenes/:id` - 删除拍摄场次

### 道具清单 API
- `POST /api/v1/prop-lists` - 创建道具清单
- `GET /api/v1/prop-lists` - 获取道具清单列表
- `GET /api/v1/prop-lists/:id` - 获取单个道具清单详情
- `PUT /api/v1/prop-lists/:id` - 更新道具清单
- `DELETE /api/v1/prop-lists/:id` - 删除道具清单

### 演员档期 API
- `POST /api/v1/actor-schedules` - 创建演员档期
- `GET /api/v1/actor-schedules` - 获取演员档期列表
- `GET /api/v1/actor-schedules/:id` - 获取单个演员档期详情
- `PUT /api/v1/actor-schedules/:id` - 更新演员档期
- `DELETE /api/v1/actor-schedules/:id` - 删除演员档期

### 交付片段 API
- `POST /api/v1/delivery-clips` - 创建交付片段
- `GET /api/v1/delivery-clips` - 获取交付片段列表
- `GET /api/v1/delivery-clips/:id` - 获取单个交付片段详情
- `PUT /api/v1/delivery-clips/:id` - 更新交付片段
- `DELETE /api/v1/delivery-clips/:id` - 删除交付片段

### 补拍请求 API
- `POST /api/v1/reshoot-requests` - 创建补拍请求
- `GET /api/v1/reshoot-requests` - 获取补拍请求列表
- `GET /api/v1/reshoot-requests/:id` - 获取单个补拍请求详情
- `PUT /api/v1/reshoot-requests/:id` - 更新补拍请求
- `DELETE /api/v1/reshoot-requests/:id` - 删除补拍请求

### 短视频记录 API
- `POST /api/v1/short-video-records` - 创建短视频记录
- `GET /api/v1/short-video-records` - 获取短视频记录列表
- `GET /api/v1/short-video-records/:id` - 获取单个短视频记录详情
- `PUT /api/v1/short-video-records/:id` - 更新短视频记录
- `DELETE /api/v1/short-video-records/:id` - 删除短视频记录

### 统计聚合 API
- `GET /api/v1/statistics/completion-rate` - 获取分镜完成率（含分项解释）
- `GET /api/v1/statistics/priority` - 获取优先级计算结果

### 异常检测 API
- `GET /api/v1/anomaly/detect` - 检测异常
- `GET /api/v1/anomaly/archive-blocking` - 检测归档阻塞

### 批量导入预检 API
- `POST /api/v1/batch/import` - 批量导入（含预检）

### 规则配置 API
- `POST /api/v1/rules` - 创建规则配置
- `GET /api/v1/rules` - 获取规则配置列表
- `GET /api/v1/rules/:id` - 获取单个规则配置详情
- `GET /api/v1/rules/name/:name` - 按名称获取规则配置
- `PUT /api/v1/rules/:id` - 更新规则配置
- `DELETE /api/v1/rules/:id` - 删除规则配置
- `GET /api/v1/rules/active` - 获取活跃规则

### 审计快照 API
- `GET /api/v1/audit` - 获取审计快照列表
- `GET /api/v1/audit/:id` - 获取单个审计快照详情
- `GET /api/v1/audit/:id/rollback-hint` - 获取回滚建议
- `GET /api/v1/audit/entity/:entity_type/:entity_id` - 按实体获取审计快照
- `GET /api/v1/audit/entity/:entity_type/:entity_id/history` - 获取实体历史记录

### Seed 重置 API
- `POST /api/v1/seed/reset` - 重置数据库并初始化 seed 数据

## 接口测试

### 使用 curl 测试

```bash
# 获取分镜完成率（含分项解释）
curl -X GET http://localhost:8080/api/v1/statistics/completion-rate

# 检测道具异常
curl -X GET "http://localhost:8080/api/v1/anomaly/detect?entity_type=prop_list&threshold=0.3"

# 批量导入
curl -X POST http://localhost:8080/api/v1/batch/import \
  -H "Content-Type: application/json" \
  -d '{"entity_type":"script_paragraph","items":[{"code":"SP-TEST-001","name":"测试段落","status":"pending","responsible":"测试负责人","deadline":"2026-06-15","source_channel":"测试渠道","risk_level":"low"}]}'
```

### 使用 HTTP 文件测试

使用 VS Code REST Client 或 IntelliJ IDEA HTTP Client 打开 `http-examples/api.http` 文件，直接运行请求。

## Seed 数据说明

Seed 数据包含贴近业务的样例数据，覆盖以下状态：

- **正常状态**: 已完成的脚本段落、分镜卡、拍摄场次等
- **异常状态**: 存在道具缺失、演员档期冲突的记录
- **历史状态**: 已归档的记录
- **待复核状态**: 正在审核中的记录
- **已归档状态**: 完成归档的记录

示例数据包括：
- 张策划、李导演助理、王统筹、赵审核、钱策划、孙导演助理等真实负责人名称
- 抖音官方、内部策划、小红书合作、快手合作等真实来源渠道

## 测试命令

```bash
# 运行所有测试
go test ./tests/... -v

# 运行 API 测试
go test ./tests/api -v

# 运行单元测试
go test ./tests/unit -v

# 运行集成测试
go test ./tests/integration -v
```

## 环境变量配置

可通过环境变量配置服务：

```bash
export SERVER_PORT=8080
export DATABASE_PATH=./data/shortvideo.db
export DEBUG_MODE=false
export MAX_BATCH_SIZE=100
export DEFAULT_LIMIT=20
export MAX_LIMIT=100
```


1. ✅ 服务可启动
2. ✅ Seed 可初始化
3. ✅ 接口可通过 curl/HTTP 文件测试
4. ✅ 领域计算 API 返回可解释结果（分镜完成率含分项解释）
5. ✅ 批量预检能识别重复、缺失和业务冲突

## 文件数量统计

项目包含超过 30 个有效代码文件（不含 README、锁文件、数据库文件）：

- 配置文件: 1
- 数据库文件: 1
- 模型文件: 1
- Schema 文件: 1
- Repository 文件: 10
- Service 文件: 11
- Handler 文件: 12
- Router 文件: 1
- Validator 文件: 1
- Seed 文件: 1
- Utils 文件: 1
- 入口文件: 1
- 测试文件: 3
- HTTP 示例: 1
- 脚本文件: 3

## 许可证

MIT License