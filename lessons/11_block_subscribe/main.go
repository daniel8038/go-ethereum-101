package main

import (
	"context"
	"fmt"
	"go-evm-101/pkg/eth"
	"log"

	"github.com/ethereum/go-ethereum/core/types"
)

func main() {
	// 使用wss连接节点 订阅区块
	client := eth.NewWssClient()

	headersChan := make(chan *types.Header)

	sub, err := client.SubscribeNewHead(context.Background(), headersChan)
	if err != nil {
		log.Fatal(err)
	}

	for {
		select {
		case err := <-sub.Err():
			log.Fatal(err)
		case header := <-headersChan:
			fmt.Println(header.Number.String())
			block, err := client.BlockByHash(context.Background(), header.Hash())
			if err != nil {
				log.Fatal(err)
			}
			fmt.Println(block.Hash().String())
		}
	}
}
