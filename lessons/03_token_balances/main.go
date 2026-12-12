package main

import (
	"fmt"
	"go-evm-101/contracts/bindings/erc20"
	"go-evm-101/pkg/eth"
	"go-evm-101/pkg/utils"
	"log"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
)

const erc20ABI = `[
  {"name":"balanceOf","type":"function","stateMutability":"view",
   "inputs":[{"name":"account","type":"address"}],
   "outputs":[{"name":"","type":"uint256"}]},
  {"name":"decimals","type":"function","stateMutability":"view",
   "inputs":[],"outputs":[{"name":"","type":"uint8"}]},
  {"name":"symbol","type":"function","stateMutability":"view",
   "inputs":[],"outputs":[{"name":"","type":"string"}]}
]`

func main() {
	// 这里涉及智能合约的 balance函数的交互
	// 在gmgn找一个地址 查询bsc链上的wbnb的余额
	// 就用 afeng的地址吧 0xbf004bff64725914ee36d03b87d6965b0ced4903
	// bsc 主网
	client, err := eth.Dial("https://bsc-dataseed.bnbchain.org")
	if err != nil {
		log.Fatal(err)
	}
	afeng_address := common.HexToAddress("0xbf004bff64725914ee36d03b87d6965b0ced4903")
	wbnb_address := common.HexToAddress("0xbb4CdB9CBd36B01bD1cBaEBF2De08d9173bc095c")
	// 需要先创建合约实例
	// 先把abi解析为go需要的结构
	parsed, err := abi.JSON(strings.NewReader(erc20ABI))
	if err != nil {
		log.Fatal(err)
	}
	// 这是自己手写的 但是这也是不必要的 也很麻烦  abigen是可以生成相关的代码直接使用的 这里是为了解释这个函数参数
	// 	func NewBoundContract(
	//     address common.Address,   // 合约地址
	//     abi abi.ABI,              // 解析后的 ABI（注意是值，不是 *abi.ABI）
	//     caller ContractCaller,    // 只读：eth_call jsonrpc-client 也就是合约的view方法
	//     transactor ContractTransactor, // 写：发交易 wallet-client 也就是合约的非view方法
	//     filterer ContractFilterer,     // 事件 Filter/Subscribe  合约的事件订阅 日志获取
	// ) *BoundContract
	wbnbContract := bind.NewBoundContract(wbnb_address, parsed, client, client, client)
	var balance *big.Int
	out := []any{&balance}
	err = wbnbContract.Call(nil, &out, "balanceOf", afeng_address)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("手写合约实例并查询AFENG的WBNB Token 余额：", balance)
	// 使用 abigen 生成的相关函数来做调用

	wbnbContract1, err1 := erc20.NewErc20(wbnb_address, client)
	if err1 != nil {
		log.Fatal(err1)
	}
	balance1, err2 := wbnbContract1.BalanceOf(nil, afeng_address)
	if err2 != nil {
		log.Fatal(err2)
	}
	fmt.Println("abigen 生成的相关函数来做调用 AFENG的WBNB Token 余额：", balance1, utils.ToDecimal(balance1, 18))
	// 其他函数 使用 abigen 生成的相关函数来做调用
	symbol, err3 := wbnbContract1.Symbol(nil)
	if err3 != nil {
		log.Fatal(err3)
	}
	fmt.Println("abigen 生成的相关函数来做调用 WBNB Token 符号：", symbol)
	decimals, err4 := wbnbContract1.Decimals(nil)
	if err4 != nil {
		log.Fatal(err4)
	}
	fmt.Println("abigen 生成的相关函数来做调用 WBNB Token 小数位：", decimals)
	totalSupply, err5 := wbnbContract1.TotalSupply(nil)
	if err5 != nil {
		log.Fatal(err5)
	}
	fmt.Println("abigen 生成的相关函数来做调用 WBNB Token 总供应量：", totalSupply, utils.ToDecimal(totalSupply, 18))
}
