# NimoOS-MessageBus 详解

NimoOS-MessageBus 是整个 NimoOS 的**事件总线**,负责微服务之间的异步通信,类似一个轻量级的内部消息中间件。当前版本 `v1.9.0-alpha1`(`common/constants.go`)。

---

## 核心职责

- 注册 / 管理 Event 和 Action 的类型定义
- 发布事件、触发动作
- 管理订阅者并分发消息
- 支持 WebSocket 和 Socket.IO 两种实时传输协议
- 管理 YSK 卡片(UI 通知系统)

---

## 目录结构

```
NimoOS-MessageBus/
├── main.go          # 启动入口(首行含 go:generate 指令)
├── model/           # 数据结构定义(EventType、Event、ActionType、Action 等)
├── service/         # 核心 pub/sub 逻辑
├── route/           # HTTP 路由 & 处理器(route/adapter/ 为 in/out 模型转换)
├── repository/      # 数据库抽象层(SQLite + GORM)
├── pkg/ysk/         # YSK 卡片管理
├── config/          # 配置管理
├── common/          # 常量和共享类型(版本号、YSK 事件定义)
├── utils/           # 工具函数 + YSK 内置卡片 fixtures
├── cmd/migration-tool/  # 数据迁移工具(当前为 dummy 占位)
├── api/             # OpenAPI 规范(api/message_bus/openapi.yaml)
└── codegen/         # 自动生成的代码(已 gitignore,见「代码生成」)
```

---

## 代码生成(重要:不入库)

- `codegen/message_bus_api.go` 由 `main.go` 首行的 `go:generate` 用 oapi-codegen v1.12.4 从 `api/message_bus/openapi.yaml` 生成(types + server + spec)。
- 生成产物**已从 git 中删除并加入 `.gitignore`**(`codegen/`),fresh clone 后必须先 `go generate ./...` 才能编译。
- **其他服务的 codegen 依赖本仓库的 spec**:如 `NimoOS/main.go` 的 `go:generate` 直接引用 `../NimoOS-MessageBus/api/message_bus/openapi.yaml` 生成 message_bus 客户端。因此 monorepo 全量重新生成时,**MessageBus 必须最先跑 `go generate`**。
- `.github/workflows/sync_openapi.yml` 曾用于同步 OpenAPI spec,现已禁用(依赖 NimoTech 私有 token)。

---

## 核心数据模型

| 模型 | 说明 |
|---|---|
| `EventType` | 事件类型定义,SourceID + Name 为联合主键 |
| `Event` | 实际发布的事件实例,含 Properties 键值对和时间戳 |
| `ActionType` | 动作类型定义,结构与 EventType 并行 |
| `Action` | 实际触发的动作实例 |
| `PropertyType` | 属性元数据定义 |
| `Settings` | 键值对配置存储 |

---

## Pub/Sub 实现原理

用 Go channel 实现内存级发布订阅,核心结构(`service/event_service_websocket.go` / `action_service_websocket.go`):

```
inboundChannel         ← 接收所有发布的事件/动作
subscriberChannels     ← map[SourceID][EventName][]chan Event
```

### 发布流程

1. `Publish(event)` 将事件写入 `inboundChannel`
2. 主循环(goroutine)取出事件
3. 分发给所有匹配 SourceID + Name 的订阅者 channel
4. 每 10 秒(`time.NewTicker`)向所有订阅者发送一次心跳(`message-bus:heartbeat`,SourceID=`message-bus`)保活

### 订阅流程

1. 调用 `Subscribe(sourceID, names)` 创建新的 channel
2. 注册到 `subscriberChannels[sourceID][name]`
3. 返回 channel,调用方持续读取
4. 若 `names` 为空,则订阅该 source 的所有事件类型

> **前置约束**:订阅的每个事件类型必须已注册,否则 `Subscribe` 返回错误(HTTP 层表现为 400)。订阅方需自己处理退避重试(参见 NimoOS-Photos `service/buscreated.go` 的注释)。

### 关键实现细节

- **线程安全**:用 `sync.Mutex` 保护 subscriberChannels map
- **非阻塞**:订阅者 channel buffer=1,满了直接丢弃(`default: continue`),不阻塞发布者——读慢的订阅者会丢事件
- **Context 感知**:支持 context 取消,优雅关闭

---

## 两种传输协议

### WebSocket(原生)

- **端点**:`GET /v2/message_bus/event/{source_id}`、`GET /v2/message_bus/action/{source_id}`
- **库**:`gobwas/ws`(轻量级)
- **流程**:HTTP Upgrade → 建立 WebSocket → 服务端 JSON 推送事件/动作
- **心跳**:发送 WebSocket PING 帧
- **参数**:`?names=type1,type2` 过滤特定事件类型

### Socket.IO

- **端点**:`GET/POST /v2/message_bus/socket.io`(另有带尾斜杠的 `/socket.io/` 兼容端点)
- **库**:`CorrectRoadH/go-socket.io`(v1.8.0-rc.5),transport 支持 WebSocket + HTTP 长轮询自动降级
- **房间机制**:客户端连接后自动加入 `event` 和 `action` 房间(`service/socketio_service.go`)
- **广播**:`BroadcastToRoom("/", "event", eventName, payload)`

---

## HTTP API 一览

基础路径 `/v2/message_bus`(OpenAPI `servers[0].url`),另有 `/doc/v2/message_bus` 提供内嵌 API 文档。

### 事件相关

```
GET  /event_type                         列出所有事件类型
POST /event_type                         注册事件类型
GET  /event_type/{source_id}             查询指定 source 的事件类型
GET  /event_type/{source_id}/{name}      查询指定事件类型

POST /event/{source_id}/{name}           发布一个事件
GET  /event/{source_id}                  WebSocket 订阅(?names= 过滤)
```

### 动作相关

```
GET  /action_type                        列出所有动作类型
POST /action_type                        注册动作类型
GET  /action_type/{source_id}            查询指定 source 的动作类型
GET  /action_type/{source_id}/{name}     查询指定动作类型

POST /action/{source_id}/{name}          触发一个动作
GET  /action/{source_id}                 WebSocket 订阅动作
```

### 其他

```
GET/POST /socket.io  /socket.io/         Socket.IO 端点(支持轮询)
GET      /ysk                            拉取 YSK 卡片列表
DELETE   /ysk/{id}                       删除(不再显示)YSK 卡片
```

---

## 数据库策略(双库)

| 数据库 | 路径 | 用途 |
|---|---|---|
| Runtime DB | `/var/run/nimoos/message-bus.db`(`config.CommonInfo.RuntimePath`) | Event/Action 类型定义,重启即重建 |
| Persistent DB | `/var/lib/nimoos/db/message-bus.db`(`config.AppInfo.DBPath`) | YSK 卡片数据、Settings 配置 |

均使用 **SQLite + GORM**,无外部数据库依赖(路径拼接见 `main.go`)。

---

## YSK 卡片系统

YSK(You Should Know)是给 UI 使用的通知/任务卡片系统(`pkg/ysk/`、`service/ysk.go`)。

### 卡片类型

| 类型 | 说明 |
|---|---|
| `task` | 带进度条的任务卡片 |
| `long-notice` | 长文通知(持久化) |
| `short-notice` | 临时通知(不持久化,`UpsertYSKCard` 直接跳过存储) |

### 渲染类型

- `task`:进度条
- `list-notice`:列表项
- `icon-text-notice`:图标 + 文本
- `markdown-notice`:Markdown 内容

### 工作流程

1. 其他服务发布事件:`source_id=ysk, name=ysk:card:upsert, properties[card:body]=<json>`(删除用 `ysk:card:delete` + `card:id`)
2. YSKService 订阅这两个事件,收到后写入 Persistent DB
3. UI 通过 `GET /ysk` 拉取卡片列表展示
4. 卡片 Footer 按钮点击后触发对应的 MessageBus Action

### 遗留细节(ZimaOS 残留)

- 首次启动(onboarding)会种入三张内置引导卡片,fixtures 仍叫 `ZimaOSDataStationNotice` / `ZimaOSFileManagementNotice` / `ZimaOSRemoteAccessNotice`(`utils/fixtures.go`,文案含 "ZimaOS-HD"),属前身项目残留命名。
- `service/ysk.go` 还代前端注册了 `nimoos-ui:app:mircoapp_communicate` 事件类型(注释自述:本应由调用方注册,是历史 workaround)。

---

## 系统内主要事件流量(核实于各发布方源码)

MessageBus 自身只做管道;类型由各服务启动时注册。目前主要事件:

| SourceID | 事件 | 发布方 → 订阅方 |
|---|---|---|
| `message-bus` | `message-bus:heartbeat` | 本服务 → 所有订阅者(每 10s) |
| `nimoos` | `nimoos:system:utilization` / `nimoos:file:recover` / `nimoos:file:operate` | NimoOS → UI |
| `nimoos` | `nimoos:media:created` / `nimoos:media:deleted` | NimoOS(`service/media_events.go`)→ Photos(`service/buscreated.go` / `busdelete.go`,增量索引/清理),properties["paths"] 为 JSON 路径数组 |
| `local-storage` | `local-storage:<devtype>:<action>`(如 `local-storage:disk:added`) | LocalStorage → UI(磁盘热插拔) |
| `app-management` | `app-store:register-*`、`app:install-begin` 等安装进度事件 | AppManagement → UI |
| `ysk` | `ysk:card:upsert` / `ysk:card:delete` | 任意服务 → 本服务 YSKService |
| `nimoos-ui` | `nimoos-ui:app:mircoapp_communicate` | 前端微应用间通信 |

完整清单以各服务 `common/message.go` 为准。

---

## 典型通信流程

### 服务间事件通知

```
服务A                    MessageBus                  服务B / UI
 │                           │                           │
 │── POST /event/a/my-event ─▶│                           │
 │                           │── WebSocket push ─────────▶│
 │                           │                           │(处理事件)
```

### UI 触发后端动作

```
UI                       MessageBus                  服务B
 │                           │                           │
 │── POST /action/b/do-thing ▶│                           │
 │                           │── WebSocket push ─────────▶│
 │                           │                           │(执行动作)
```

---

## 认证机制

- **方式**:JWT(ECDSA 公钥,经 `external.GetPublicKey` 从运行时目录读取),验证通过后把 `user_id` 写入请求头
- **跳过验证的情况**(`route/routers.go` Skipper):
  - Unix socket 连接(`Host == "unix"`,socket 文件 `/tmp/message-bus.sock`)
  - 来自 localhost(`127.0.0.1`、`::1`)
  - WebSocket Upgrade 请求(`GET` + `Upgrade: websocket` 头)

---

## 启动顺序(`main.go`)

1. 加载配置(Viper)
2. 初始化日志(zap)
3. 初始化双数据库连接
4. 创建各 Service(EventTypeService、EventServiceWS、ActionServiceWS、SocketIOService、YSKService)
5. 启动各 Service goroutine(YSKService 单独 `Start(true)` 做 onboarding)
6. 初始化 Echo HTTP 路由(含 CORS、Gzip、JWT、OpenAPI 校验中间件)+ 内嵌 doc 路由
7. 监听 TCP(localhost 随机端口)+ Unix socket(`/tmp/message-bus.sock`)
8. 向 Gateway 注册 `/v2/message_bus` 与 `/doc/v2/message_bus` 路由,写入 `/var/run/nimoos/message-bus.url`
9. 通知 systemd 就绪

---

## 已知限制 / TODO

- CORS 允许所有来源(`AllowOrigins: ["*"]`)
- Event/Action 属性值暂无类型校验
- SourceID 和 Name 未做 URL 安全性校验
- 订阅者读慢即丢事件(buffer=1 非阻塞发送),重负载订阅方需自行异步消费
- YSK 卡片/事件类型注册逻辑应由发射方负责,而非 MessageBus 内部(代码注释自认)
- fixtures 与个别注释仍残留 ZimaOS/CasaOS 前身命名

---

## 一句话总结

MessageBus 是 NimoOS 的神经中枢,所有服务通过它解耦通信,支持事件驱动架构,UI 和后端均可通过 WebSocket 或 Socket.IO 实时订阅消息。
