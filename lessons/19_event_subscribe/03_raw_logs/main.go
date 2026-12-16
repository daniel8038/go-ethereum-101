package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"go-evm-101/lessons/19_event_subscribe/flapcreated"
	"go-evm-101/pkg/eth"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// 只订阅、打印原始 Log（data 仍是 hex，未解码）
func main() {
	// 监听事件是一个很重要的功能
	// 1. 创建一个wss连接
	wssClient := eth.NewWssClient()
	// 2. 创建一个filter
	// flap 的 launchpad 合约地址 以及 tokenCreated 事件的 topic

	filter := ethereum.FilterQuery{
		Addresses: []common.Address{flapcreated.Portal},
		Topics:    [][]common.Hash{{flapcreated.TokenCreatedTopic0}}, // 只有 topic0
	}

	logs := make(chan types.Log)

	sub, err := wssClient.SubscribeFilterLogs(context.Background(), filter, logs)
	if err != nil {
		log.Fatal(err)
	}
	defer sub.Unsubscribe()

	for {
		select {
		case err := <-sub.Err():
			log.Fatal(err)
		case vLog := <-logs:
			// 这里解析 出来了 但是 data还是字节码 因为不知道要转换成什么结构
			jsonLog, err := json.MarshalIndent(vLog, "", "  ")
			if err != nil {
				continue
			}
			fmt.Println(string(jsonLog)) // 打印json格式的log
		}
	}
}
