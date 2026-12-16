package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"go-evm-101/lessons/19_event_subscribe/flapcreated"
	"go-evm-101/pkg/eth"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
)

// BoundContract + FilterLogs + UnpackLog
// 和第 19 课 01_bound_watch 几乎一样，只是 Watch→Filter：查历史区间，不是一直听。
func main() {
	// 历史查询 HTTP 即可（不必 WSS）；Flap 在 BSC 主网
	client, err := eth.Dial("https://bsc-rpc.publicnode.com")
	if err != nil {
		log.Fatal(err)
	}

	// abi.JSON(reader)
	//   参数：ABI JSON
	//   返回：abi.ABI（编解码用），error
	//   说明：只解析，不能查询；查询要再 NewBoundContract
	parsedABI, err := abi.JSON(strings.NewReader(flapcreated.ABI))
	if err != nil {
		log.Fatal(err)
	}

	// bind.NewBoundContract(address, abi, caller, transactor, filterer)
	//   filterer：FilterLogs 走 eth_getLogs，HTTP client 即可
	//   返回：*BoundContract（无 error）
	portalContract := bind.NewBoundContract(flapcreated.Portal, parsedABI, nil, nil, client)

	latest, err := client.BlockNumber(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	// 只查最近一小段，避免公开 RPC 报 query 过大
	const lookback uint64 = 200
	start := latest - lookback
	end := latest

	// BoundContract.FilterLogs(opts, name, query...)
	//   opts：*bind.FilterOpts
	//     Start：起始块（必填语义上要用）
	//     End：结束块指针，nil=一直到 latest
	//     Context：可选
	//   name：事件名，如 "TokenCreated"
	//   query：按 indexed 过滤；本事件无 indexed，不传
	//   返回：(logs chan types.Log, sub event.Subscription, err error)
	//   说明：内部先 eth_getLogs 拉历史，再通过 channel 吐给你；拉完 sub 会结束
	logs, sub, err := portalContract.FilterLogs(&bind.FilterOpts{
		Start:   start,
		End:     &end,
		Context: context.Background(),
	}, flapcreated.EventName)
	if err != nil {
		log.Fatal(err)
	}

	for {
		select {
		case err := <-sub.Err():
			if err != nil {
				log.Fatal(err)
			}
			return // 历史拉完，订阅结束
		case vLog, ok := <-logs:
			if !ok {
				return
			}
			var ev flapcreated.Event
			// BoundContract.UnpackLog(out, event, log)
			//   out：结构体指针
			//   event：事件名
			//   log：原始 types.Log
			//   返回：error
			// 从全部日志中 提取出对应事件 我们需要的字段
			if err := portalContract.UnpackLog(&ev, flapcreated.EventName, vLog); err != nil {
				fmt.Println("unpack:", err)
				continue
			}
			fmt.Printf("block=%d token=%s name=%s symbol=%s\n",
				vLog.BlockNumber, ev.Token.Hex(), ev.Name, ev.Symbol)
		}
	}
}
