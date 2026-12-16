package main

import (
	"fmt"
	"log"

	"go-evm-101/contracts/bindings/erc20"
	"go-evm-101/pkg/eth"
	"go-evm-101/pkg/utils"

	"github.com/ethereum/go-ethereum/common"
)

func main() {
	// ERC20 常用只读：和 03/15 一样，标准 IERC20 abigen
	client, err := eth.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	token, err := erc20.NewErc20(common.HexToAddress(eth.MockUSDTAddress), client)
	if err != nil {
		log.Fatal(err)
	}
	owner := eth.NewAccount(eth.LoadConfig().PrivateKey).Address

	decimals, _ := token.Decimals(nil)
	bal, err := token.BalanceOf(nil, owner)
	if err != nil {
		log.Fatal(err)
	}
	supply, err := token.TotalSupply(nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("balance raw:", bal)
	fmt.Println("balance:", utils.ToDecimal(bal, int(decimals)))
	fmt.Println("totalSupply:", utils.ToDecimal(supply, int(decimals)))
}
