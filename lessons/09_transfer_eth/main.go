package main

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"go-evm-101/pkg/eth"
	"go-evm-101/pkg/utils"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func transferEth(client *ethclient.Client, from common.Address, to common.Address, amount *big.Int, prv *ecdsa.PrivateKey) (*types.Transaction, error) {
	chainId, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatal(err)
		return nil, err
	}
	// 一个交易需要的结构
	nonce, err := client.NonceAt(context.Background(), from, nil)
	if err != nil {
		log.Fatal(err)
		return nil, err
	}
	gasLimit := uint64(21000)
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
		return nil, err
	}
	data := []byte{}
	tx := types.NewTransaction(nonce, to, amount, gasLimit, gasPrice, data)
	signer := types.LatestSignerForChainID(chainId)
	signedTx, err := types.SignTx(tx, signer, prv)
	if err != nil {
		log.Fatal("error signing tx: ", err)
		return nil, err
	}
	return signedTx, client.SendTransaction(context.Background(), signedTx)
}
func main() {
	// 转移eth
	client, err := eth.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	// go-ethereum 本身还是给底层用的 所以很多东西是没有封装的 不像viem 已经封装好了很多东西  连walletclient都没有
	// 这里先按照book来 然后在尝试封装相关的用法
	// 私钥只要 64 个 hex 字符，不要带 0x（.env 由 pkg/eth 的 godotenv 自动加载）
	pkHex := eth.LoadConfig().PrivateKey
	if pkHex == "" {
		log.Fatal("PRIVATE_KEY 为空：请在项目根目录 .env 里配置")
	}
	privateKey, err := crypto.HexToECDSA(pkHex)
	if err != nil {
		log.Fatalf("解析 PRIVATE_KEY 失败（长度需 64 hex）: %v", err)
	}
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("error casting public key to ECDSA")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	toAddress := common.HexToAddress("0x9b5b877f1ab05f576ad27462c04874c6a0d0f44a")
	amount := utils.ToWei(0.001, 18)
	tx, err := transferEth(client, fromAddress, toAddress, amount, privateKey)
	if err != nil {
		log.Fatal("error transferring eth: ", err)
	}
	fmt.Println("交易hash:", tx.Hash().String())
	// Send 只是进交易池；receipt 要等出块后才有，立刻查会 not found
	fmt.Println("等待上链...")
	// TransactionReceipt 方法是获取已上链的交易回执 而 WaitMined 是等待交易上链并返回回执
	// WaitMined 本质上也是做的一个TransactionReceipt 轮询 只不过是封装了 所以不需要自己再做轮询了
	receipt, err := bind.WaitMined(context.Background(), client, tx.Hash())
	if err != nil {
		log.Fatal("error waiting mined: ", err)
	}
	b, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("交易回执:", string(b))
}
