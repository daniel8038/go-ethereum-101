# abigen 是什么

`abigen` 是 go-ethereum 自带的代码生成工具：把合约的 **ABI JSON**（可选再加 bytecode）转成 **类型安全的 Go 包**。

没有它时，你要自己：

1. `abi.JSON` 解析
2. `bind.NewBoundContract` 建实例
3. `Call("balanceOf", ...)` 用字符串调方法、自己准备返回值容器

有了它之后，变成类似 ethers 的体验：

```go
token, _ := erc20.NewErc20(addr, client)
bal, _ := token.BalanceOf(nil, owner) // 方法名、参数类型都是生成好的
```

书里的 `store.NewStore` 就是对示例合约 `Store` 跑完 abigen 的结果，不是 geth 内置 API。

## 它解决什么问题

| | 手工 BoundContract | abigen 生成绑定 |
|--|-------------------|-----------------|
| 方法名 | 字符串，易拼错 | 编译期检查 |
| 参数/返回值 | 自己 Pack/Unpack | 生成好的 Go 类型 |
| 和 Solidity 对齐 | 靠人对照 ABI | ABI 变了重新生成 |

工作流本质：

```text
.sol ──编译──► ABI(+bin) ──abigen──► xxx.go ──业务代码 import
                 ↑
            合约工程师给你的产物；Go 后端一般不直接编译 .sol
```

## 生成了什么（打开生成文件能看到）

对 `--type=Erc20` 大致会有：

- `Erc20` 结构体：包着内部的 `BoundContract`
- `NewErc20(address, backend)`：加载已部署合约（读/写都靠它）
- 每个 view/pure → 形如 `BalanceOf(opts *bind.CallOpts, ...) (*big.Int, error)`
- 每个非 view → 形如 `Transfer(opts *bind.TransactOpts, ...) (*types.Transaction, error)`
- 事件相关：`FilterTransfer` / `WatchTransfer` 等（后面事件章节再用）
- 若提供了 `--bin`：还会有 `DeployErc20(...)` 部署函数

**生成文件不要手改**；ABI 更新就重新跑 abigen 覆盖。

## 两个 Opts（先记住）

- `*bind.CallOpts`：只读（`eth_call`）。传 `nil` = 默认 latest、无 context。
- `*bind.TransactOpts`：发交易（要私钥/signer、nonce、gas…）。本课只读，先不用。

## 安装

```bash
go install github.com/ethereum/go-ethereum/cmd/abigen@latest
```

建议和项目依赖的 go-ethereum 大版本对齐，例如：

```bash
go install github.com/ethereum/go-ethereum/cmd/abigen@v1.17.11
```

## 对本仓库 ERC20 生成

```bash
mkdir -p contracts/bindings/erc20

abigen \
  --abi=contracts/abi/erc20.json \
  --pkg=erc20 \
  --type=Erc20 \
  --out=contracts/bindings/erc20/erc20.go
```

| 参数 | 含义 |
|------|------|
| `--abi` | ABI JSON |
| `--pkg` | 生成代码的 package 名 |
| `--type` | 类型名 → 得到 `NewErc20`、`Erc20` |
| `--out` | 输出路径 |
| `--bin` | （可选）bytecode；要 `DeployXxx` 才需要 |

## 生成后调用（只读）

```go
import "go-evm-101/contracts/bindings/erc20"

token, err := erc20.NewErc20(tokenAddr, client)
if err != nil {
	log.Fatal(err)
}

balance, err := token.BalanceOf(nil, ownerAddr)
decimals, err := token.Decimals(nil)
symbol, err := token.Symbol(nil)
```

## 和 ethers 对照

| ethers.js | abigen 产物 |
|-----------|-------------|
| `new Contract(addr, abi, provider)` | `erc20.NewErc20(addr, client)` |
| `contract.balanceOf(addr)` | `token.BalanceOf(nil, addr)` |
| ABI 运行时传入 | ABI 已编进生成的 Go 代码里 |
