package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"

	token "go-evm-101/contracts/bindings/erc20"
	"go-evm-101/pkg/eth"
	"go-evm-101/pkg/utils"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
)

// 这里写了 构建 与 发送 以及 使用calldata来发送合约交易
func main() {
	// BuildAndSend() // 原生币转账，data 为空
	// ERC20：后端 Pack calldata；本课无前端，脚本代签代发
	// BuildAndSendErc20()
}
func BuildAndSend() {
	// 一笔（Legacy）转账交易需要这些就够了：
	// 1. nonce     发送方已发交易计数，防重放
	// 2. to        收款地址（合约调用也是 to=合约地址）
	// 3. value     转多少原生币（wei）
	// 4. gasLimit  最多消耗多少 gas（普通转账 21000）
	// 5. gasPrice  单价（wei/gas）；EIP-1559 则换成 maxFee/maxPriorityFee
	// 6. data      calldata；纯转账为空
	// 签名还需要：chainID + 私钥（EIP-155，防止跨链重放）

	client, err := eth.NewClient()
	if err != nil {
		log.Fatal(err)
		panic(err)
	}
	account := eth.NewAccount(eth.LoadConfig().PrivateKey)
	fmt.Println(account.Address.String())

	// 1. nonce
	nonce, err := client.PendingNonceAt(context.Background(), account.Address)
	if err != nil {
		log.Fatal(err)
		panic(err)
	}
	fmt.Println(nonce)

	// 5. gasPrice
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
		panic(err)
	}
	fmt.Println(gasPrice)

	// 4. gasLimit
	gasLimit := uint64(21000)

	// 2. to / 3. value / 6. data
	toAddress := common.HexToAddress("0x0000000000000000000000000000000000000000")
	value := utils.ToWei(0.001, 18)
	var data []byte
	tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, data)

	// chainID + 私钥签名
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
		panic(err)
	}
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), account.PrivateKey)
	if err != nil {
		log.Fatal(err)
		panic(err)
	}

	// raw tx（书里的 Transactions.GetRlp 已废弃，改用 MarshalBinary）
	// 这里感觉是没什么用 所以也不纠结什么api  反正都是用sendTx方法 ye s不用这个
	rawTxBytes, err := signedTx.MarshalBinary()
	if err != nil {
		log.Fatal(err)
	}
	rawTxHex := hex.EncodeToString(rawTxBytes)
	fmt.Println(rawTxHex)
	// 发送交易
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		log.Fatal(err)
		panic(err)
	}
	fmt.Println(signedTx.Hash().String())
}

func BuildAndSendErc20() {
	// 业务形态：后端只负责组「给前端签」的字段 —— to / data / value / chainId
	// 本脚本没有前端，所以组完 calldata 后仍用私钥 SignTx + SendTransaction 自己发。

	client, err := eth.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	account := eth.NewAccount(eth.LoadConfig().PrivateKey)

	tokenAddr := common.HexToAddress(eth.MockUSDTAddress)
	recipient := common.HexToAddress("0x0000000000000000000000000000000000000001") // 改成你要转给谁
	amount := utils.ToWei(1, 18)                                                   // 按该 token decimals 调整

	// 1) 后端：Pack calldata（= 前端 eth_sendTransaction 的 data）
	abi, err := token.Erc20MetaData.GetAbi()
	if err != nil {
		log.Fatal(err)
	}
	data, err := abi.Pack("transfer", recipient, amount)
	if err != nil {
		log.Fatal(err)
	}

	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// 假前端拿到的 payload（真实项目这里 JSON 返回给浏览器钱包）
	fmt.Println("--- 给前端的字段 ---")
	fmt.Println("to:     ", tokenAddr.Hex())      // 合约地址，不是收款人
	fmt.Println("data:   ", hexutil.Encode(data)) // transfer(to,amount) 编码
	fmt.Println("value:  ", "0x0")                // ERC20 转账原生币为 0
	fmt.Println("chainId:", chainID.String())
	fmt.Println("from:   ", account.Address.Hex()) // 前端钱包自带；这里仅演示

	// 2) 无前端：脚本自己签名并发送（托管/脚本场景）
	nonce, err := client.PendingNonceAt(context.Background(), account.Address)
	if err != nil {
		log.Fatal(err)
	}
	// 这里gas也可以让前端自己模拟交易 自己处理gas 不过现在只要是有名的公链的话 gas都是钱包自行处理的  只有垃圾链 才需要自己填进去gas
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	gasLimit, err := client.EstimateGas(context.Background(), ethereum.CallMsg{
		From: account.Address,
		To:   &tokenAddr,
		Data: data,
	})
	if err != nil {
		log.Fatal(err)
	}
	// 一样的操作 组装交易发送交易
	tx := types.NewTransaction(nonce, tokenAddr, big.NewInt(0), gasLimit, gasPrice, data)
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), account.PrivateKey)
	if err != nil {
		log.Fatal(err)
	}
	if err := client.SendTransaction(context.Background(), signedTx); err != nil {
		log.Fatal(err)
	}
	fmt.Println("tx hash:", signedTx.Hash().Hex())
}
