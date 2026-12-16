# go-ethereum-101

用 Go + go-ethereum 对照 [go-ethereum-book](https://goethereumbook.org/) 的个人练习仓库。

```bash
go mod tidy
go run ./lessons/01_client
```

说明：

- 13–18 为 AI 生成：13 不重要；14–18 与前面章节有重复
- Book 里「使用模拟客户端」一节已改成：**真实测试网 RPC 上的合约交易预检（eth_call）**（见 22）
- `pkg/eth/tx.go`：把模拟 / 广播收成可复用的 `Exec` + `TxMode`（见 23）

## Lessons 目录

| 目录                   | 含义                                   | 运行                                                 |
| ---------------------- | -------------------------------------- | ---------------------------------------------------- |
| `01_client`            | 连接 RPC 节点                          | `go run ./lessons/01_client`                         |
| `02_account_balances`  | 查原生币余额                           | `go run ./lessons/02_account_balances`               |
| `03_token_balances`    | 查 ERC20 余额 / abigen                 | `go run ./lessons/03_token_balances`                 |
| `04_wallet_generate`   | 生成钱包                               | `go run ./lessons/04_wallet_generate`                |
| `05_keystore`          | Keystore                               | `go run ./lessons/05_keystore`                       |
| `06_address_check`     | 地址校验                               | `go run ./lessons/06_address_check`                  |
| `07_blocks`            | 读区块                                 | `go run ./lessons/07_blocks`                         |
| `08_transactions`      | 读交易                                 | `go run ./lessons/08_transactions`                   |
| `09_transfer_eth`      | 转原生币                               | `go run ./lessons/09_transfer_eth`                   |
| `10_transfer_tokens`   | 转 ERC20                               | `go run ./lessons/10_transfer_tokens`                |
| `11_block_subscribe`   | 订阅新区块                             | `go run ./lessons/11_block_subscribe`                |
| `12_raw_transaction`   | 手写组 tx / calldata 并发送            | `go run ./lessons/12_raw_transaction`                |
| `13_contract_deploy`   | 合约部署                               | `go run ./lessons/13_contract_deploy`                |
| `14_contract_load`     | 加载已部署合约                         | `go run ./lessons/14_contract_load`                  |
| `15_contract_read`     | 合约只读调用                           | `go run ./lessons/15_contract_read`                  |
| `16_contract_write`    | 合约写入                               | `go run ./lessons/16_contract_write`                 |
| `17_contract_bytecode` | 读合约 bytecode                        | `go run ./lessons/17_contract_bytecode`              |
| `18_erc20_read`        | ERC20 只读                             | `go run ./lessons/18_erc20_read`                     |
| `19_event_subscribe`   | 实时订阅事件（Flap）                   | `go run ./lessons/19_event_subscribe/01_bound_watch` |
| `20_event_read`        | 历史事件查询 FilterLogs                | `go run ./lessons/20_event_read/01_bound_filter`     |
| `21_signature`         | 消息签名与恢复                         | `go run ./lessons/21_signature`                      |
| `22_simulated_client`  | eth_call 模拟交易预检（Pancake swap）  | `go run ./lessons/22_simulated_client`               |
| `23-tx-build-utils`    | 使用 `pkg/eth.Exec` + `TxMode`         | `go run ./lessons/23-tx-build-utils`                 |
