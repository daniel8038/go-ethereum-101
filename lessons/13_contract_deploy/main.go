package main

import (
	"context"
	"fmt"
	"log"
	"time"

	simpleerc20 "go-evm-101/contracts/bindings/simple_erc20"
	"go-evm-101/pkg/eth"
	"go-evm-101/pkg/utils"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
)

func main() {
	// 这是ai写的 感觉是没必要 很少情况这么做
	// 这一节：用 Go 部署一个最小 ERC20（不是用 Foundry create）。
	//
	// 前置（只需做一次，产物已放进仓库）：
	//   1. 有 Solidity 源码 + 编译出 abi / bytecode
	//   2. abigen --abi=... --bin=... 生成 DeploySimpleERC20
	// 业务里合约常由 Foundry/Hardhat 发；这里只学 Go 侧怎么 Deploy。
	//
	// Go 部署需要：
	//   - backend：ethclient
	//   - auth：TransactOpts（from、私钥签名、chainID、nonce/gas 可自动填）
	//   - 构造函数参数：name / symbol / initialSupply
	// 部署交易的 to 为空，data = bytecode + 构造函数 ABI 编码。

	client, err := eth.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	account := eth.NewAccount(eth.LoadConfig().PrivateKey)

	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// TransactOpts =「谁来发、怎么签」；Deploy / 写合约都用它
	auth, err := bind.NewKeyedTransactorWithChainID(account.PrivateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}
	// 下面几项不设时，bind 会自己 SuggestGas / 用 PendingNonce
	// auth.Nonce = big.NewInt(int64(nonce))
	// auth.GasLimit = 0  // 0 = 自动 EstimateGas
	// auth.GasPrice = nil
	auth.Context = context.Background()

	name := "DemoUSDT"
	symbol := "dUSDT"
	initialSupply := utils.ToWei(1_000_000, 18) // 100 万枚，18 decimals

	fmt.Println("deployer:", account.Address.Hex())
	fmt.Println("chainId: ", chainID.String())

	// DeploySimpleERC20：广播一笔创建合约交易，返回地址 + tx + 合约实例
	address, tx, instance, err := simpleerc20.DeploySimpleERC20(auth, client, name, symbol, initialSupply)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("tx hash:        ", tx.Hash().Hex())
	fmt.Println("contract (pending address):", address.Hex())

	// 等上链（公开测试网可能较慢）
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	deployedAt, err := bind.WaitDeployed(ctx, client, tx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("deployed at:    ", deployedAt.Hex())

	// 用实例读一下，确认部署成功
	onchainName, err := instance.Name(&bind.CallOpts{Context: context.Background()})
	if err != nil {
		log.Fatal(err)
	}
	bal, err := instance.BalanceOf(&bind.CallOpts{Context: context.Background()}, account.Address)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("name:           ", onchainName)
	fmt.Println("deployer balance:", bal.String()) // 应等于 initialSupply
}
