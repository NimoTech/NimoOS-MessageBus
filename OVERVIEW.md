# NimoOS-MessageBus 详解

NimoOS-MessageBus 是整个 NimoOS 的**事件总线**，负责微服务之间的异步通信，类似一个轻量级的内部消息中间件。

---

## 核心职责

- 注册 / 管理 Event 和 Action 的类型定义
- 发布事件、触发动作
- 管理订阅者并分发消息
- 支持 WebSocket 和 Socket.IO 两种实时传输协议
- 管理 YSK 卡片（UI 通知系统）

---

## 目录结构

```
NimoOS-MessageBus/
├── main.go          # 启动入口
├── model/           # 数据结构定义（EventType、Event、ActionType、Action 等）
├── service/         # 核心 pub/sub 逻辑
├── route/           # HTTP 路由 & 处理器
├── repository/      # 数据库抽象层（SQLite + GORM）
├── pkg/ysk/         # YSK 卡片管理
├── config/          # 配置管理
├── common/          # 常量和共享类型
├── utils/           # 工具函数
├── api/             # OpenAPI 规范
└── codegen/         # 从 OpenAPI 自动生成的代码
```

---

## 核心数据模型

| 模型 | 说明 |
|---|---|
| `EventType` | 事件类型定义，SourceID + Name 为联合主键 |
| `Event` | 实际发布的事件实例，含 Properties 键值对和时间戳 |
| `ActionType` | 动作类型定义，结构与 EventType 并行 |
| `Action` | 实际触发的动作实例 |
| `PropertyType` | 属性元数据定义 |
| `Settings` | 键值对配置存储 |

---

## Pub/Sub 实现原理

用 Go channel 实现内存级发布订阅，核心结构：

```
inboundChannel         ← 接收所有发布的事件/动作
subscriberChannels     ← map[SourceID][EventName][]chan Event
```

### 发布流程

1. `Publish(event)` 将事件写入 `inboundChannel`
2. 主循环（goroutine）取出事件
3. 分发给所有匹配 SourceID + Name 的订阅者 channel
4. 每 10 秒发送一次心跳（`message-bus:heartbeat`）保活

### 订阅流程

1. 调用 `Subscribe(sourceID, names)` 创建新的 channel
2. 注册到 `subscriberChannels[sourceID][name]`
3. 返回 channel，调用方持续读取
4. 若 `names` 为空，则订阅该 source 的所有事件类型

### 关键实现细节

- **线程安全**：用 `sync.Mutex` 保护 subscriberChannels map
- **非阻塞**：订阅者 channel buffer=1，满了直接丢弃，不阻塞发布者
- **Context 感知**：支持 context 取消，优雅关闭

---

## 两种传输协议

### WebSocket（原生）

- **端点**：`GET /v2/message_bus/event/{source_id}`、`GET /v2/message_bus/action/{source_id}`
- **库**：`gobwas/ws`（轻量级）
- **流程**：HTTP Upgrade → 建立 WebSocket → 服务端 JSON 推送事件/动作
- **心跳**：发送 WebSocket PING 帧
- **参数**：`?names=type1,type2` 过滤特定事件类型

### Socket.IO

- **端点**：`GET/POST /v2/message_bus/socket.io`
- **库**：`CorrectRoadH/go-socket.io`
- **优势**：支持 WebSocket + HTTP 长轮询自动降级
- **房间机制**：客户端连接后自动加入 `event` 和 `action` 房间
- **广播**：`BroadcastToRoom("/", "event", eventName, payload)`

---

## HTTP API 一览

### 事件相关

```
GET  /event_type                         列出所有事件类型
POST /event_type                         注册事件类型
GET  /event_type/{source_id}             查询指定 source 的事件类型
GET  /event_type/{source_id}/{name}      查询指定事件类型

POST /event/{source_id}/{name}           发布一个事件
GET  /event/{source_id}                  WebSocket 订阅（?names= 过滤）
```

### 动作相关

```
GET  /action_type                        列出所有动作类型
POST /action_type                        注册动作类型
GET  /action_type/{source_id}            查询指定 source 的动作类型

POST /action/{source_id}/{name}          触发一个动作
GET  /action/{source_id}                 WebSocket 订阅动作
```

### 其他

```
GET/POST /socket.io                      Socket.IO 端点（支持轮询）
GET/POST/DELETE /ysk/card                YSK 卡片管理
```

---

## 数据库策略（双库）

| 数据库 | 路径 | 用途 |
|---|---|---|
| Runtime DB | `/tmp/message-bus.db`（临时目录） | Event/Action 类型定义，注重性能 |
| Persistent DB | 配置目录 `message-bus.db` | YSK 卡片数据、Settings 配置 |

均使用 **SQLite + GORM**，无外部数据库依赖。

---

## YSK 卡片系统

YSK（You Should Know）是给 UI 使用的通知/任务卡片系统。

### 卡片类型

| 类型 | 说明 |
|---|---|
| `task` | 带进度条的任务卡片 |
| `long-notice` | 长文通知（持久化） |
| `short-notice` | 临时通知（不持久化） |

### 渲染类型

- `task`：进度条
- `list-notice`：列表项
- `icon-text-notice`：图标 + 文本
- `markdown-notice`：Markdown 内容

### 工作流程

1. 其他服务发布事件：`source_id=ysk, name=ysk:card:upsert, properties[card:body]=<json>`
2. YSKService 订阅该事件，收到后存入 Persistent DB
3. UI 通过 REST 接口拉取卡片列表展示
4. 卡片 Footer 按钮点击后触发对应的 MessageBus Action

---

## 典型通信流程

### 服务间事件通知

```
服务A                    MessageBus                  服务B / UI
 │                           │                           │
 │── POST /event/a/my-event ─▶│                           │
 │                           │── WebSocket push ─────────▶│
 │                           │                           │（处理事件）
```

### UI 触发后端动作

```
UI                       MessageBus                  服务B
 │                           │                           │
 │── POST /action/b/do-thing ▶│                           │
 │                           │── WebSocket push ─────────▶│
 │                           │                           │（执行动作）
```

---

## 认证机制

- **方式**：JWT（ECDSA 公钥，从 Gateway 共享）
- **跳过验证的情况**：
  - Unix socket 连接（`/tmp/message-bus.sock`）
  - 来自 localhost（`127.0.0.1`、`::1`）
  - WebSocket Upgrade 请求（`GET` + `Upgrade: websocket` 头）

---

## 启动顺序

1. 加载配置（Viper）
2. 初始化日志（zap）
3. 初始化双数据库连接
4. 创建各 Service（EventTypeService、EventServiceWS、ActionServiceWS、SocketIOService、YSKService）
5. 启动各 Service goroutine
6. 初始化 Echo HTTP 路由（含 CORS、Gzip、JWT、OpenAPI 校验中间件）
7. 监听 TCP（随机端口）+ Unix socket
8. 向 Gateway 注册路由，写入运行时地址文件
9. 通知 systemd 就绪

---

## 已知限制 / TODO

- Socket.IO CORS 允许所有来源（标注为 debug，待修复）
- Event/Action 属性值暂无类型校验
- SourceID 和 Name 未做 URL 安全性校验
- YSK 卡片注册逻辑应由发射方负责，而非 MessageBus 内部

---

## 一句话总结

MessageBus 是 NimoOS 的神经中枢，所有服务通过它解耦通信，支持事件驱动架构，UI 和后端均可通过 WebSocket 或 Socket.IO 实时订阅消息。
