package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/big"

	"go-evm-101/lessons/19_event_subscribe/flapcreated"
	"go-evm-101/pkg/eth"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

// 只查询、打印原始 Log（data 仍是 hex，未解码）
// 对应第 19 课 03_raw_logs，这里是历史版。
func main() {
	client, err := eth.Dial("https://bsc-rpc.publicnode.com")
	if err != nil {
		log.Fatal(err)
	}

	latest, err := client.BlockNumber(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	const lookback uint64 = 200

	// 2. 创建一个 filter（带 FromBlock/ToBlock）
	filter := ethereum.FilterQuery{
		FromBlock: big.NewInt(int64(latest - lookback)),
		ToBlock:   big.NewInt(int64(latest)),
		Addresses: []common.Address{flapcreated.Portal},
		Topics:    [][]common.Hash{{flapcreated.TokenCreatedTopic0}}, // 只有 topic0
	}

	logs, err := client.FilterLogs(context.Background(), filter)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("hit %d logs\n", len(logs))

	for _, vLog := range logs {
		// data 还是字节码，因为没有 ABI Unpack
		jsonLog, err := json.MarshalIndent(vLog, "", "  ")
		if err != nil {
			continue
		}
		fmt.Println(string(jsonLog)) // 打印 json 格式的 log
	}
}
