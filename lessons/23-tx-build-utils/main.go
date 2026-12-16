package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
	"time"

	"go-evm-101/pkg/eth"
	"go-evm-101/pkg/utils"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

// 复用 22 课同一套 BSC 测试网 Pancake 地址，重点演示 pkg/eth.Exec + TxMode。
const (
	pancakeRouter = "0xD99D1c33F9fC3444f8101754aBC46c52416550D1"
	wbnbAddress   = "0xae13d989daC2f0dEbFf460aC112a837C89BAa7cd"
	busdAddress   = "0xeD24FC36d5Ee211Ea25A80239Fb8C4Cfd80f12Ee"
)

const routerABI = `[
  {
    "name": "getAmountsOut",
    "type": "function",
    "stateMutability": "view",
    "inputs": [
      { "name": "amountIn", "type": "uint256" },
      { "name": "path", "type": "address[]" }
    ],
    "outputs": [{ "name": "amounts", "type": "uint256[]" }]
  },
  {
    "name": "swapExactETHForTokens",
    "type": "function",
    "stateMutability": "payable",
    "inputs": [
      { "name": "amountOutMin", "type": "uint256" },
      { "name": "path", "type": "address[]" },
      { "name": "to", "type": "address" },
      { "name": "deadline", "type": "uint256" }
    ],
    "outputs": [{ "name": "amounts", "type": "uint256[]" }]
  }
]`

func main() {
	ctx := context.Background()

	client, err := eth.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	account := eth.NewAccount(eth.LoadConfig().PrivateKey)

	router := common.HexToAddress(pancakeRouter)
	wbnb := common.HexToAddress(wbnbAddress)
	busd := common.HexToAddress(busdAddress)
	parsed, err := abi.JSON(strings.NewReader(routerABI))
	if err != nil {
		log.Fatal(err)
	}

	amountIn := utils.ToWei(0.001, 18)
	path := []common.Address{wbnb, busd}

	fmt.Println("========== 23：用 eth.Exec 统一模拟 / 广播 ==========")
	fmt.Println("from:", account.Address.Hex())

	// ---------- 1. 询价（业务层仍自己做；utils 不管业务） ----------
	quoteData, err := parsed.Pack("getAmountsOut", amountIn, path)
	if err != nil {
		log.Fatal(err)
	}
	quoteOut, err := client.CallContract(ctx, ethereum.CallMsg{To: &router, Data: quoteData}, nil)
	if err != nil {
		log.Fatal("询价失败: ", err)
	}
	var amountsOut []*big.Int
	if err := parsed.UnpackIntoInterface(&amountsOut, "getAmountsOut", quoteOut); err != nil {
		log.Fatal(err)
	}
	expected := amountsOut[len(amountsOut)-1]
	amountOutMin := new(big.Int).Mul(expected, big.NewInt(99))
	amountOutMin.Div(amountOutMin, big.NewInt(100))
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())

	fmt.Println("---------- 1) 询价 ----------")
	fmt.Println("expected:", utils.ToDecimal(expected, 18), "BUSD")
	fmt.Println("min out: ", amountOutMin.String())

	// ---------- 2. 组 calldata ----------
	swapData, err := parsed.Pack(
		"swapExactETHForTokens",
		amountOutMin,
		path,
		account.Address,
		deadline,
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("---------- 2) calldata 已组好 ----------")
	fmt.Println("data len:", len(swapData))

	// ---------- 3. 选 Mode，交给 eth.Exec ----------
	// TX_MODE=
	//   simulate            → 只 eth_call（默认，安全）
	//   simulate_and_send   → 模拟通过后再广播
	//   send                → 跳过预检，直接广播
	mode := parseTxMode(os.Getenv("TX_MODE"))
	fmt.Println("---------- 3) eth.Exec ----------")
	fmt.Println("mode:", modeName(mode))

	res, err := eth.Exec(ctx, eth.TxOpts{
		Client:  client,
		Account: account,
		To:      &router,
		Value:   amountIn,
		Data:    swapData,
		Mode:    mode,
		// From / Nonce / GasLimit / GasPrice / ChainID 都可省略，Exec 内部补齐
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("gasLimit:", res.GasLimit)
	fmt.Println("gasPrice:", res.GasPrice.String())

	if len(res.CallOut) > 0 {
		var simulated []*big.Int
		if err := parsed.UnpackIntoInterface(&simulated, "swapExactETHForTokens", res.CallOut); err != nil {
			log.Fatal(err)
		}
		fmt.Println("simulated out:", utils.ToDecimal(simulated[len(simulated)-1], 18), "BUSD")
	} else {
		fmt.Println("simulated out: (skipped, Mode=send)")
	}

	if res.Tx != nil {
		fmt.Println("tx hash:", res.Tx.Hash().Hex())
	} else {
		fmt.Println("未广播。真发示例：")
		fmt.Println("  TX_MODE=simulate_and_send go run ./lessons/23-tx-build-utils")
		fmt.Println("  TX_MODE=send go run ./lessons/23-tx-build-utils   # 跳过预检（不推荐）")
	}
}

func parseTxMode(s string) eth.TxMode {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "simulate_and_send", "send_after_sim", "broadcast":
		return eth.TxModeSimulateAndSend
	case "send", "skip_sim", "direct":
		return eth.TxModeSend
	default:
		// 空字符串 / simulate / 其它 → 只模拟
		return eth.TxModeSimulate
	}
}

func modeName(m eth.TxMode) string {
	switch m {
	case eth.TxModeSimulate:
		return "TxModeSimulate（只模拟）"
	case eth.TxModeSimulateAndSend:
		return "TxModeSimulateAndSend（模拟+广播）"
	case eth.TxModeSend:
		return "TxModeSend（跳过预检直接发）"
	default:
		return fmt.Sprintf("unknown(%d)", m)
	}
}
