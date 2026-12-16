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
	"github.com/ethereum/go-ethereum/core/types"
)

// BSC Testnet — PancakeSwap V2（官方 periphery 测试网 Router）
const (
	pancakeRouter = "0xD99D1c33F9fC3444f8101754aBC46c52416550D1"
	wbnbAddress   = "0xae13d989daC2f0dEbFf460aC112a837C89BAa7cd"
	busdAddress   = "0xeD24FC36d5Ee211Ea25A80239Fb8C4Cfd80f12Ee" // 测试网 BUSD，和 WBNB 有池子
)

// 只要 Router 里本课用到的方法即可（最小 ABI）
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

	// ---------- 0. 准备客户端与账户 ----------
	// 使用项目统一的 BSC 测试网 client（.env 的 RPC_URL / 默认 testnet）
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

	// 花 0.001 BNB 买 BUSD；path 第一个必须是 WBNB（Router 约定）
	amountIn := utils.ToWei(0.001, 18)
	path := []common.Address{wbnb, busd}

	fmt.Println("========== 业务：BNB → BUSD Swap 预检 ==========")
	fmt.Println("from:   ", account.Address.Hex())
	fmt.Println("router: ", router.Hex())
	fmt.Println("amount: ", "0.001 BNB")
	fmt.Println("path:   ", wbnb.Hex(), "->", busd.Hex())

	// ---------- 1. 询价 getAmountsOut（只读 view，也是一种 call） ----------
	// 作用：知道大概能换出多少，后面用来设 amountOutMin / 打印预期
	quoteData, err := parsed.Pack("getAmountsOut", amountIn, path)
	if err != nil {
		log.Fatal(err)
	}
	quoteOut, err := client.CallContract(ctx, ethereum.CallMsg{
		To:   &router,
		Data: quoteData,
	}, nil)
	if err != nil {
		log.Fatal("询价失败（池子/路径不对？）: ", err)
	}
	var amountsOut []*big.Int
	if err := parsed.UnpackIntoInterface(&amountsOut, "getAmountsOut", quoteOut); err != nil {
		log.Fatal(err)
	}
	// amountsOut[0]=amountIn, amountsOut[1]=预计得到的 BUSD
	expectedBUSD := amountsOut[len(amountsOut)-1]
	fmt.Println("---------- 1) 询价 getAmountsOut ----------")
	fmt.Println("expected out:", expectedBUSD.String(), "wei BUSD")
	fmt.Println("human:       ", utils.ToDecimal(expectedBUSD, 18), "BUSD")

	// 简单滑点：允许少拿 1%（生产按产品配置；不要用 0 除非明确接受任意成交价）
	amountOutMin := new(big.Int).Mul(expectedBUSD, big.NewInt(99))
	amountOutMin.Div(amountOutMin, big.NewInt(100))
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())

	// ---------- 2. 组 swap calldata（和给前端签的 data 一样） ----------
	// swapExactETHForTokens(amountOutMin, path, to, deadline)
	// BNB 数量不在参数里，而在交易的 value 字段
	swapData, err := parsed.Pack(
		"swapExactETHForTokens",
		amountOutMin,
		path,
		account.Address, // 代币打给自己
		deadline,
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("---------- 2) 组 calldata ----------")
	fmt.Println("to:           ", router.Hex())
	fmt.Println("value:        ", amountIn.String(), "(0.001 BNB in wei)")
	fmt.Println("amountOutMin:", amountOutMin.String())
	fmt.Println("data len:    ", len(swapData))

	// ---------- 3. 模拟调用 eth_call（核心，对应 viem simulateContract） ----------
	// CallContract = eth_call：节点用当前链上状态「假装执行」这笔交易
	//   - 不上链、不扣真 gas（只消耗你的 RPC）
	//   - From / Value / Data 要和真发时一致，模拟才有意义
	//   - 返回 ok + 返回值字节；revert 时 err != nil
	simMsg := ethereum.CallMsg{
		From:  account.Address,
		To:    &router,
		Value: amountIn, // payable：带上 0.001 BNB
		Data:  swapData,
	}
	simOut, err := client.CallContract(ctx, simMsg, nil)
	if err != nil {
		// 业务上：这里就应该打回，不要继续 Sign/Send
		log.Fatal("模拟失败，中止广播: ", err)
	}
	var simulatedAmounts []*big.Int
	if err := parsed.UnpackIntoInterface(&simulatedAmounts, "swapExactETHForTokens", simOut); err != nil {
		log.Fatal(err)
	}
	fmt.Println("---------- 3) eth_call 模拟成功 ----------")
	fmt.Println("simulated out:", simulatedAmounts[len(simulatedAmounts)-1].String(), "wei BUSD")
	fmt.Println("（模拟成功 ≠ 广播后一定成功，但能挡住大部分 revert）")

	// ---------- 4. EstimateGas（模拟过后再估更靠谱） ----------
	gasLimit, err := client.EstimateGas(ctx, simMsg)
	if err != nil {
		log.Fatal("EstimateGas 失败: ", err)
	}
	gasPrice, err := client.SuggestGasPrice(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("---------- 4) EstimateGas ----------")
	fmt.Println("gasLimit:", gasLimit)
	fmt.Println("gasPrice:", gasPrice.String())
	fmt.Println("gasFee≈: ", new(big.Int).Mul(gasPrice, new(big.Int).SetUint64(gasLimit)).String(), "wei")

	// ---------- 5. 可选：真广播（默认不做，避免误花测试币） ----------
	if os.Getenv("SEND_TX") != "1" {
		fmt.Println("---------- 5) 跳过广播 ----------")
		fmt.Println("若模拟通过且要真发：SEND_TX=1 go run ./lessons/22_simulated_client")
		return
	}

	fmt.Println("---------- 5) 签名并 SendTransaction ----------")
	nonce, err := client.PendingNonceAt(ctx, account.Address)
	if err != nil {
		log.Fatal(err)
	}
	chainID, err := client.NetworkID(ctx)
	if err != nil {
		log.Fatal(err)
	}
	// Legacy tx：to=Router，value=BNB，data=swap calldata
	tx := types.NewTransaction(nonce, router, amountIn, gasLimit, gasPrice, swapData)
	signed, err := types.SignTx(tx, types.NewEIP155Signer(chainID), account.PrivateKey)
	if err != nil {
		log.Fatal(err)
	}
	if err := client.SendTransaction(ctx, signed); err != nil {
		log.Fatal(err)
	}
	fmt.Println("tx hash:", signed.Hash().Hex())
}
