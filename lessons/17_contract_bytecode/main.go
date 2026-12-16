package main

import (
	"context"
	"fmt"
	"log"

	"go-evm-101/pkg/eth"

	"github.com/ethereum/go-ethereum/common"
)

func main() {
	// 读合约 runtime bytecode（不是部署用的 creation bin）
	client, err := eth.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	addr := common.HexToAddress(eth.MockUSDTAddress)

	code, err := client.CodeAt(context.Background(), addr, nil) // nil = latest
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("address:", addr.Hex())
	fmt.Println("code len:", len(code)) // 0 表示不是合约 / 地址无代码
	if len(code) > 10 {
		fmt.Printf("code head: 0x%x...\n", code[:10])
	}
}
