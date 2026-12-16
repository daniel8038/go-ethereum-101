# 20 历史事件查询（FilterLogs / query）

和第 19 课对照：19 是**实时订阅**，20 是**查过去一段区块**。

仍用 Flap `TokenCreated`，公共定义复用 `../19_event_subscribe/flapcreated`。

| 目录 | 含义 | 运行 |
|------|------|------|
| `01_bound_filter` | BoundContract + FilterLogs + UnpackLog | `go run ./lessons/20_event_read/01_bound_filter` |
| `02_manual_filter` | FilterQuery + client.FilterLogs + Unpack | `go run ./lessons/20_event_read/02_manual_filter` |
| `03_raw_logs` | 只查询，打印原始 Log | `go run ./lessons/20_event_read/03_raw_logs` |

注意：
- 历史查询用 **HTTP** 即可（不必 WSS）
- Flap 在 **BSC 主网**；区间别太大，公开节点常限制一次查的块数
