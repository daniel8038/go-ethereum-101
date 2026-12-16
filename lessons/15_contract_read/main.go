package main

import (
	"fmt"
	"log"

	"go-evm-101/contracts/bindings/erc20"
	"go-evm-101/pkg/eth"

	"github.com/ethereum/go-ethereum/common"
)

func main() {
	// 只读：CallOpts 传 nil 即可（eth_call，不花 gas）
	client, err := eth.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	token, err := erc20.NewErc20(common.HexToAddress(eth.MockUSDTAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	name, err := token.Name(nil)
	if err != nil {
		log.Fatal(err)
	}
	symbol, err := token.Symbol(nil)
	if err != nil {
		log.Fatal(err)
	}
	decimals, err := token.Decimals(nil)
	if err != nil {
		log.Fatal(err)
	}
	account := eth.NewAccount(eth.LoadConfig().PrivateKey)
	bal, err := token.BalanceOf(nil, account.Address)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("name:", name, "symbol:", symbol, "decimals:", decimals)
	fmt.Println("balance:", bal)
}
