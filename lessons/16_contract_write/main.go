package main

import (
	"context"
	"fmt"
	"log"

	"go-evm-101/contracts/bindings/erc20"
	"go-evm-101/pkg/eth"
	"go-evm-101/pkg/utils"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
)

func main() {
	// 写入：要 TransactOpts（auth），内部签名并 SendTransaction
	client, err := eth.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	account := eth.NewAccount(eth.LoadConfig().PrivateKey)
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	auth, err := bind.NewKeyedTransactorWithChainID(account.PrivateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}

	token, err := erc20.NewErc20(common.HexToAddress(eth.MockUSDTAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	to := common.HexToAddress("0x0000000000000000000000000000000000000001")
	tx, err := token.Transfer(auth, to, utils.ToWei(1, 18)) // decimals 按实际 token 改
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("tx:", tx.Hash().Hex())
}
