package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"strings"

	"go-evm-101/lessons/19_event_subscribe/flapcreated"
	"go-evm-101/pkg/eth"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

// 手写 FilterQuery + client.FilterLogs + UnpackIntoInterface
// 最直观的「query logs」：一次返回 []Log，不是 channel。
func main() {
	client, err := eth.Dial("https://bsc-rpc.publicnode.com")
	if err != nil {
		log.Fatal(err)
	}

	parsedABI, err := abi.JSON(strings.NewReader(flapcreated.ABI))
	if err != nil {
		log.Fatal(err)
	}

	latest, err := client.BlockNumber(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	const lookback uint64 = 200
	from := new(big.Int).SetUint64(latest - lookback)
	to := new(big.Int).SetUint64(latest)

	// ethereum.FilterQuery
	//   FromBlock / ToBlock：历史区间（和订阅不同，这里一定要设）
	//   Addresses：合约地址
	//   Topics：Topics[0]=事件 topic0；本事件无 indexed，只滤 topic0
	filter := ethereum.FilterQuery{
		FromBlock: from,
		ToBlock:   to,
		Addresses: []common.Address{flapcreated.Portal},
		Topics:    [][]common.Hash{{flapcreated.TokenCreatedTopic0}},
	}

	// Client.FilterLogs(ctx, query)
	//   参数：上下文 + FilterQuery
	//   返回：([]types.Log, error) —— 一次性切片，查完就结束
	//   对应 RPC：eth_getLogs
	logs, err := client.FilterLogs(context.Background(), filter)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("range [%d, %d] hit %d logs\n", latest-lookback, latest, len(logs))

	for _, vLog := range logs {
		var ev flapcreated.Event
		// abi.ABI.UnpackIntoInterface(out, name, data)
		//   out：结构体指针
		//   name：事件名
		//   data：log.Data（本事件全是 non-indexed）
		//   返回：error
		if err := parsedABI.UnpackIntoInterface(&ev, flapcreated.EventName, vLog.Data); err != nil {
			fmt.Println("unpack:", err)
			continue
		}
		fmt.Printf("block=%d token=%s name=%s symbol=%s creator=%s\n",
			vLog.BlockNumber, ev.Token.Hex(), ev.Name, ev.Symbol, ev.Creator.Hex())
	}
}
