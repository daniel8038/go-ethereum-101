# 22 发交易前的模拟调用（eth_call）

## 这节学什么

业务里发一笔 **Swap** 之前，后端通常先做和 viem `simulateContract` 一样的事：

```text
组 calldata → eth_call 模拟 →（可选）EstimateGas → 签名广播
```

本课用 **BSC 测试网 + PancakeSwap V2**：用 **0.001 tBNB** 换测试网 BUSD。

> 注意：go-ethereum 书里的 `SimulatedBackend` 是**内存假链（单测用）**。  
> 本课讲的是**对着真实测试网 RPC 做 eth_call 预检**，更贴近线上后端。

## 和 viem 对照

| viem | 本课 Go |
|------|---------|
| `simulateContract` | `client.CallContract`（eth_call） |
| `estimateContractGas` | `client.EstimateGas` |
| `writeContract` | `SignTx` + `SendTransaction`（可选，默认不广播） |

## 业务流程（本课代码顺序）

1. 连测试网 `NewClient()`（读你的 `.env` / 默认 BSC testnet RPC）
2. `getAmountsOut` 询价：0.001 BNB 大概能换多少 BUSD
3. `Pack(swapExactETHForTokens, ...)` 组 swap calldata
4. **`CallContract` 模拟**：带上 `From` / `To` / `Value` / `Data`，不上链
5. **`EstimateGas`**：估 gas（模拟通过后再估更靠谱）
6. 默认到此结束；设环境变量 `SEND_TX=1` 才会真签名广播

## 测试网地址

| 名称 | 地址 |
|------|------|
| Pancake V2 Router | `0xD99D1c33F9fC3444f8101754aBC46c52416550D1` |
| WBNB | `0xae13d989daC2f0dEbFf460aC112a837C89BAa7cd` |
| BUSD | `0xeD24FC36d5Ee211Ea25A80239Fb8C4Cfd80f12Ee` |

路径：`WBNB → BUSD`（BNB 兑换时 path 第一个仍是 WBNB）。

## 运行

```bash
# 只要模拟（推荐先跑这个）
go run ./lessons/22_simulated_client

# 模拟通过后真发一笔（需要 PRIVATE_KEY，账户有少量 tBNB）
SEND_TX=1 go run ./lessons/22_simulated_client
```

## 生产注意（本课简化了）

- `amountOutMin`：本课为了好跑可用询价结果打滑点；线上务必按滑点算，不要随意 `0`
- 模拟成功 ≠ 广播一定成功（状态会变、gas 竞价、MEV 等）
- 托管热钱包发交易：模拟失败应直接拒绝，不要盲发
