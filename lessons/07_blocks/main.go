package main

import (
	"context"
	"fmt"
	"go-evm-101/pkg/eth"
	"log"
	"math/big"
)

func main() {
	// 获取最新区块
	client, err := eth.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	header, err := client.HeaderByNumber(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}
	// fmt.Println("最新区块:", header)
	fmt.Println("最新区块:", header.Number.String())

	blockNumber := big.NewInt(148173212)

	block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("区块:", block)
	fmt.Println("区块号:", block.Number().String())
	fmt.Println("区块时间:", block.Time())
	fmt.Println("区块难度:", block.Difficulty().String())
	fmt.Println("区块哈希:", block.Hash().String())
	fmt.Println("区块父哈希:", block.ParentHash().String())
	fmt.Println("区块叔哈希:", block.UncleHash().String())
	fmt.Println("区块交易哈希:", block.TxHash().String())
	fmt.Println("区块接收者:", block.Coinbase().String())
	fmt.Println("区块状态根:", block.Root().String())
	fmt.Println("区块交易:", block.Transactions()) //这里是指针数据
	// 或者直接转换为json在打印就是整体的数据
	for i, tx := range block.Transactions() {
		fmt.Println("区块交易", i, ":", tx.Hash().String())
	}

	count, err := client.TransactionCount(context.Background(), block.Hash())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("区块交易数量:", count)
}
