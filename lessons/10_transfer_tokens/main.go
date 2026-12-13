package main

import (
	"context"
	"encoding/json"
	"go-evm-101/contracts/bindings/erc20"
	"go-evm-101/pkg/eth"
	"go-evm-101/pkg/utils"
	"log"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func main() {

	pkHex := eth.LoadConfig().PrivateKey
	if pkHex == "" {
		log.Fatal("PRIVATE_KEY 为空：请在项目根目录 .env 里配置")
	}
	privateKey, err := crypto.HexToECDSA(pkHex)
	if err != nil {
		log.Fatalf("解析 PRIVATE_KEY 失败（长度需 64 hex）: %v", err)
	}
	// 代币转账就是交互erc20合约的transfer方法 这里本质上还是合约交互
	mockUSDTAddress := common.HexToAddress(eth.MockUSDTAddress)
	toAddress := common.HexToAddress("0x9b5b877f1ab05f576ad27462c04874c6a0d0f44a")
	client, err := eth.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	amount := utils.ToWei(1, 18)
	// 这里就不做那种自己组装交易 做calldata的了  直接使用abigen生成的
	mockUsdt, err := erc20.NewErc20(mockUSDTAddress, client)
	if err != nil {
		log.Fatal(err)
	}
	auth, err := eth.NewAuth(context.Background(), client, privateKey)
	if err != nil {
		log.Fatal(err)
	}
	tx, err := mockUsdt.Transfer(auth, toAddress, amount)
	if err != nil {
		log.Fatal(err)
	}

	// v1 WaitMined 要 *Transaction；v2 是传 Hash
	receipt, err := bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		log.Fatal(err)
	}
	b, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	log.Println("交易回执:", string(b))
}
