package main

import (
	"fmt"
	"log"
	"strings"

	"go-evm-101/lessons/19_event_subscribe/flapcreated"
	"go-evm-101/pkg/eth"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
)

// BoundContract + WatchLogs（推荐理解这条）
// 不用手写 topic0；事件名用字符串 "TokenCreated"（无 IDE 补全，这是运行时 ABI 的限制）。
func main() {
	wssClient := eth.NewWssClient() // 订阅必须 WSS

	// abi.JSON(reader)
	//   参数：ABI JSON
	//   返回：abi.ABI（编解码用），error
	//   说明：只解析，不能订阅；订阅要再 NewBoundContract
	parsedABI, err := abi.JSON(strings.NewReader(flapcreated.ABI))
	if err != nil {
		log.Fatal(err)
	}

	// bind.NewBoundContract(address, abi, caller, transactor, filterer)
	//   address：合约地址（Flap Portal）
	//   abi：上面解析的 ABI
	//   caller：只读 eth_call，本课不用可 nil
	//   transactor：发交易，本课不用可 nil
	//   filterer：Filter/Subscribe 日志，必须能订阅 → 传 wssClient
	//   返回：*BoundContract（无 error）
	portalContract := bind.NewBoundContract(flapcreated.Portal, parsedABI, nil, nil, wssClient)

	// BoundContract.WatchLogs(opts, name, query...)
	//   opts：*bind.WatchOpts，nil=默认（从最新开始听）；可设 Context / Start 起始块
	//   name：事件名字符串，须与 ABI 里一致，如 "TokenCreated"
	//   query：可选，按 indexed 参数过滤；本事件全是 non-indexed，一般不传
	//   返回：(logs chan types.Log, sub event.Subscription, err error)
	//   注意：channel 由内部 make，不要自己造 channel 再传进去（和 SubscribeFilterLogs 不同）
	logs, sub, err := portalContract.WatchLogs(nil, flapcreated.EventName)
	if err != nil {
		log.Fatal(err)
	}
	defer sub.Unsubscribe() // 退出时取消订阅

	for {
		select {
		case err := <-sub.Err(): // 订阅断开/节点错误
			if err != nil {
				log.Fatal(err)
			}
		case vLog := <-logs:
			var ev flapcreated.Event
			// BoundContract.UnpackLog(out, event, log)
			//   out：解码目标（结构体指针）
			//   event：事件名
			//   log：原始 types.Log（会校验 topic0，并解 Data + indexed topics）
			//   返回：error
			if err := portalContract.UnpackLog(&ev, flapcreated.EventName, vLog); err != nil {
				fmt.Println("unpack:", err)
				continue
			}
			fmt.Println(ev)
		}
	}
}
