# 23 交易构建工具（pkg/eth.Exec）

## 这节学什么

第 22 课把「询价 → 组 data → eth_call → EstimateGas → 广播」手写了一遍。  
本课把后半段收进 `pkg/eth.Exec`，用 **`TxMode`** 让调用方显式选择行为：

| Mode | 行为 |
|------|------|
| `TxModeSimulate` | 只 `eth_call` + 估 gas，不上链（默认） |
| `TxModeSimulateAndSend` | 模拟通过后再签名广播 |
| `TxModeSend` | 跳过预检，直接估 gas 并广播 |

业务层仍自己负责：询价、滑点、`Pack` calldata。  
工具层只负责：补齐 `From/Nonce/Gas/ChainID`，按 Mode 模拟和/或发送。

## 运行

```bash
# 只模拟（默认）
go run ./lessons/23-tx-build-utils

# 模拟通过后真发
TX_MODE=simulate_and_send go run ./lessons/23-tx-build-utils

# 跳过预检直接发（一般不建议）
TX_MODE=send go run ./lessons/23-tx-build-utils
```

`TX_MODE` 是环境变量（和 22 课的 `SEND_TX=1` 同理），不是 `go run` 的命令行 flag。

## 和 22 课对照

| 22 手写 | 23 `eth.Exec` |
|---------|----------------|
| `CallContract` | Mode 含 Simulate 时内部调用 |
| `EstimateGas` + `SuggestGasPrice` | 空缺时自动补 |
| `PendingNonceAt` + `SignTx` + `SendTransaction` | Mode 含 Send 时内部完成 |
