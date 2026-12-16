package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"go-evm-101/lessons/19_event_subscribe/flapcreated"
	"go-evm-101/pkg/eth"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// 手写 FilterQuery + SubscribeFilterLogs + ABI.UnpackIntoInterface
// 和 01 听的是同一件事，只是自己管 topic0 和解码。
func main() {
	wssClient := eth.NewWssClient()
	// topic0 = keccak256("TokenCreated(uint256,address,uint256,address,string,string,string)")

	parsedABI, err := abi.JSON(strings.NewReader(flapcreated.ABI))
	if err != nil {
		log.Fatal(err)
	}

	// ethereum.FilterQuery
	//   Addresses：合约地址列表
	//   Topics：二维，Topics[0] 一般是事件 topic0 列表；本事件无 indexed，只滤 topic0
	//   FromBlock/ToBlock：历史查询用；实时订阅通常不设（听新块）
	filter := ethereum.FilterQuery{
		Addresses: []common.Address{flapcreated.Portal},
		Topics:    [][]common.Hash{{flapcreated.TokenCreatedTopic0}},
	}

	logs := make(chan types.Log)

	// Client.SubscribeFilterLogs(ctx, query, ch)
	//   ctx：取消上下文
	//   query：FilterQuery
	//   ch：你提供的 channel（和 WatchLogs 相反，这里要自己 make）
	//   返回：(Subscription, error) —— 只有两个返回值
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
			var ev flapcreated.Event
			// abi.ABI.UnpackIntoInterface(out, name, data)
			//   out：结构体指针
			//   name：事件/方法名
			//   data：通常是 log.Data（仅 non-indexed；有 indexed 时要用 UnpackLog 或自己拼 topics）
			//   返回：error
			// 非 indexed 字段都在 Data 里；这个事件全是 non-indexed
			if err := parsedABI.UnpackIntoInterface(&ev, flapcreated.EventName, vLog.Data); err != nil {
				fmt.Println("unpack:", err)
				continue
			}
			fmt.Println(ev)
		}
	}
}
