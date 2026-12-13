package main

import (
	"context"
	"encoding/json"
	"fmt"
	"go-evm-101/pkg/eth"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

func getFrom(client *ethclient.Client, tx *types.Transaction, chainId *big.Int) (common.Address, error) {
	// book这本书里 写的 AsMessage是已经过时的api 所以使用Sender
	singer := types.LatestSignerForChainID(chainId)
	from, err := singer.Sender(tx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("发送者:", from.String())
	return from, nil
}
func main() {
	// 查询一个交易信息
	client, err := eth.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	blockNumber := big.NewInt(148173212)

	block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		log.Fatal(err)
	}

	for i, tx := range block.Transactions() {
		// Transaction 实现了 MarshalJSON，直接打 JSON 比 Println(tx) 看指针友好
		b, err := json.MarshalIndent(tx, "", "  ")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("区块交易 %d:\n%s\n", i, b)
	}
	//		{
	//	  "type": "0x0",
	//	  "chainId": "0x61",
	//	  "nonce": "0xa6d034",
	//	  "to": "0x0000000000000000000000000000000000001000",
	//	  "gas": "0x7fffffffffffffff",
	//	  "gasPrice": "0x0",
	//	  "maxPriorityFeePerGas": null,
	//	  "maxFeePerGas": null,
	//	  "value": "0x10bc546bd8900",
	//    calldata就是input 也就是合约调用数据 非合约调用calldata会是 0x / []byte{}）
	//	  "input": "0xf340fa0100000000000000000000000053387f3321fd69d1e030bb921230dfb188826aff",
	//	  "v": "0xe5",
	//	  "r": "0x1973f16a6e49dc9d06fb418b7e70962b599f063f1e6df7a95e56ebbd0999bfd1",
	//	  "s": "0x25f76fd8c3fa92b6fe31a8eacef9add0b53b7ed4f2257fab9792a30e0a3eb37b",
	//	  "hash": "0x701c081a9ef4d14caa3769e8aedb718b4edf2759c2858f697082b2030d662e8c"
	//	}
	// 但是交易里是不存from的 所以需要自己计算 流程是：签名 → 恢复公钥 → 再变成地址

	chainId, err := client.NetworkID(context.Background())

	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("链ID:", chainId.String())

	for _, tx := range block.Transactions() {
		// Transaction 实现了 MarshalJSON，直接打 JSON 比 Println(tx) 看指针友好
		_, err := getFrom(client, tx, chainId)
		if err != nil {
			log.Fatal(err)
		}
	}
	// 获取交易的回执
	receipt, err := client.TransactionReceipt(context.Background(), common.HexToHash("0x701c081a9ef4d14caa3769e8aedb718b4edf2759c2858f697082b2030d662e8c"))
	if err != nil {
		log.Fatal(err)
	}
	// 转换为json打印
	b, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("交易回执:", string(b))
	// 同时也可以通过区块hash来查询相关数据
	blockHash := common.HexToHash("0x04996baeca41348fbf97e06ef7dc9cca70bd2758e2d39b5ad6bb6f52faf3e952")
	count, err := client.TransactionCount(context.Background(), blockHash)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("区块交易数量:", count)
	// 同时也可以通过区块hash来查询相关数据
	for i := 0; i < int(count); i++ {
		tx, err := client.TransactionInBlock(context.Background(), blockHash, uint(i))
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("区块交易:", tx.Hash().String())
	}
	// 同时也可以通过交易hash来查询相关数据
	tx, isPending, err := client.TransactionByHash(context.Background(), common.HexToHash("0x701c081a9ef4d14caa3769e8aedb718b4edf2759c2858f697082b2030d662e8c"))
	if err != nil {
		log.Fatal(err)
	}
	if isPending {
		fmt.Println("交易是pending的")
	} else {
		fmt.Println("交易是已确认的")
	}
	txjson, err := json.MarshalIndent(tx, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("交易:", string(txjson))
}
