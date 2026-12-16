# 19 事件订阅（Flap TokenCreated）

三种写法，由浅到深：

| 目录 | 含义 | 运行 |
|------|------|------|
| `01_bound_watch` | BoundContract + WatchLogs + UnpackLog | `go run ./lessons/19_event_subscribe/01_bound_watch` |
| `02_manual_filter` | FilterQuery + SubscribeFilterLogs + Unpack | `go run ./lessons/19_event_subscribe/02_manual_filter` |
| `03_raw_logs` | 只订阅，打印原始 Log | `go run ./lessons/19_event_subscribe/03_raw_logs` |

公共常量/结构体在 `flapcreated/`。
