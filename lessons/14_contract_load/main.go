package main

import (
	"fmt"
	"log"

	"go-evm-101/contracts/bindings/erc20"
	"go-evm-101/pkg/eth"

	"github.com/ethereum/go-ethereum/common"
)

func main() {
	// 加载已部署合约 = 地址 + abigen 实例（前面章节已做过）
	client, err := eth.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	addr := common.HexToAddress(eth.MockUSDTAddress)
	token, err := erc20.NewErc20(addr, client) // 只读/读写都靠这个 instance
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("loaded:", addr.Hex())
	_ = token
}
