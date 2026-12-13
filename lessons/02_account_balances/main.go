package main

import (
	"context"
	"fmt"
	"go-evm-101/pkg/eth"
	"go-evm-101/pkg/utils"
	"log"

	"github.com/ethereum/go-ethereum/common"
)

func main() {
	// 使用client获取cz的bnb余额
	client, err := eth.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	cz_address := common.HexToAddress("0x0000000000000000000000000000000000000000")
	fmt.Println("CZ的地址 common.Address类型：", cz_address)
	fmt.Println("CZ的地址 string类型：", cz_address.Hex())
	// 第三个参数为 区块号 获取指定区块的 地址的余额 为nil表示获取最新区块
	balance, err := client.BalanceAt(context.Background(), cz_address, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("CZ的余额：", balance)

	formatCzBalance := utils.ToDecimal(balance, 18)
	fmt.Println("CZ的余额：", formatCzBalance)
	// 最新块 + 节点内存池里还未上链的交易影响后的余额
	pendingBalance, err := client.PendingBalanceAt(context.Background(), cz_address)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("CZ的pending余额：", pendingBalance)

	formatPendingBalance := utils.ToDecimal(pendingBalance, 18)
	fmt.Println("CZ的pending余额：", formatPendingBalance)

}
