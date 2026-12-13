# 区块 Header 里有什么

一个完整区块大致是：

```text
Block
├── Header   ← 元数据摘要（本课重点）
├── Body
│   ├── Transactions
│   ├── Uncles（PoW 遗留）
│   └── Withdrawals（PoS 提款）等
```

`Header` **不塞**完整交易列表，而是用哈希把交易、收据、状态等挂起来——和账户里的 `codeHash` / `storageRoot` 同一思路。

本课代码用 `HeaderByNumber(ctx, nil)` 取**最新区块**的 Header；`nil` 表示 latest。

```go
header, err := client.HeaderByNumber(context.Background(), nil)
fmt.Println(header.Number.String()) // 区块高度
```

---

## 经典字段

| 字段 | JSON 名 | 含义 |
|------|---------|------|
| `ParentHash` | `parentHash` | 上一个区块哈希，串成链 |
| `UncleHash` | `sha3Uncles` | 叔块列表哈希（PoS 后通常是空列表哈希） |
| `Coinbase` | `miner` | 出块收益地址 |
| `Root` | `stateRoot` | 执行完本块后的**世界状态根** |
| `TxHash` | `transactionsRoot` | 本块交易 Merkle 根 |
| `ReceiptHash` | `receiptsRoot` | 收据 Merkle 根 |
| `Bloom` | `logsBloom` | 日志布隆过滤器，加速按 event 搜索 |
| `Difficulty` | `difficulty` | 难度（PoS 后基本为 0） |
| `Number` | `number` | 区块高度 |
| `GasLimit` | `gasLimit` | 本块 gas 上限 |
| `GasUsed` | `gasUsed` | 本块实际消耗的 gas |
| `Time` | `timestamp` | 时间戳 |
| `Extra` | `extraData` | 额外数据（客户端标识等） |
| `MixDigest` | `mixHash` | PoW mixHash；合并后作兼容字段 |
| `Nonce` | `nonce` | PoW 挖矿 nonce；PoS 后基本无意义 |

结构关系：

```text
Header
├── 链关系：ParentHash, Number, Time
├── 出块：Coinbase, Difficulty, Nonce, MixDigest, Extra
├── 执行结果摘要：Root / TxHash / ReceiptHash / Bloom / Gas*
└── 新特性：BaseFee, Withdrawals, Blob, Beacon...
```

---

## 后续升级字段（`rlp:"optional"`）

老区块没有这些字段；新分叉后的 Header 才会带。

| 字段 | 来源 | 含义 |
|------|------|------|
| `BaseFee` | EIP-1559 | 本块基础费用 `baseFeePerGas` |
| `WithdrawalsHash` | EIP-4895 | 提款列表根（信标链 → 执行层提款） |
| `BlobGasUsed` | EIP-4844 | 本块用掉的 blob gas |
| `ExcessBlobGas` | EIP-4844 | 累计多余 blob gas（影响下一块 blob 费用） |
| `ParentBeaconRoot` | EIP-4788 | 父信标块根，合约可读共识层信息 |
| `RequestsHash` | EIP-7685 | 协议请求哈希 |
| `BlockAccessListHash` | EIP-7928 | 区块访问列表哈希 |
| `SlotNumber` | EIP-7843 | 槽位号 |

---

## 三个「根哈希」记清楚

| Header 字段 | 指向什么 |
|-------------|---------|
| `Root`（stateRoot） | 执行后全网账户状态树 |
| `TxHash`（transactionsRoot） | 本块交易列表 |
| `ReceiptHash`（receiptsRoot） | 本块每笔交易的执行回执 |

和账户状态类似：

```text
账户：{ nonce, balance, codeHash, storageRoot }  →  code / storage 在别处
区块：Header 里的 *Root / *Hash               →  交易 / 收据 / 状态在别处
```

---

## 常用 API

| 方法 | 作用 |
|------|------|
| `HeaderByNumber(ctx, number)` | 只取 Header；`number == nil` 为最新 |
| `HeaderByHash(ctx, hash)` | 按区块哈希取 Header |
| `BlockByNumber(ctx, number)` | 取完整区块（含交易等） |
| `BlockByHash(ctx, hash)` | 按哈希取完整区块 |

只要高度、时间、stateRoot 等元数据时，优先用 `HeaderBy*`，更轻。
