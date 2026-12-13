package main

import (
	"context"
	"fmt"
	"go-evm-101/pkg/eth"
	"log"
	"regexp"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// 使用正则表达式判断
func IsValidAddress(iaddress interface{}) bool {
	re := regexp.MustCompile("^0x[0-9a-fA-F]{40}$")
	switch v := iaddress.(type) {
	case string:
		return re.MatchString(v)

	case common.Address:
		// 将common.Address转换为字符串 再使用正则表达式判断
		return re.MatchString(v.Hex())
	default:
		return false
	}
}
func IsContractAddress(client *ethclient.Client, address common.Address) bool {
	// 一个地址 正常包含这几项
	// nonce 交易计数标识 防止双花
	// balance 余额
	// codeHash 合约代码哈希 合约字节码的 Keccak 哈希
	// storageHash 存储哈希  合约存储 Merkle Patricia Trie 的根哈希
	// 下边两个数据都是用hash挂在别的地方的 然后用hash指向位置 可以想象成指针 但不是指针 合约代码变化 hash也会变化 即作为校验 也作为指向
	// code 合约代码 EOA地址的code是空
	// storage 存储 EOA地址的storage是空

	// 如果一个地址含有字节码 就是合约地址
	code, err := client.CodeAt(context.Background(), address, nil)
	if err != nil {
		return false
	}
	return len(code) > 0
}
func main() {
	// 检查一个地址是否有效
	fmt.Println("CZ的地址是否有效：", IsValidAddress("0x0000000000000000000000000000000000000000"))
	// 判断一个地址是不是合约地址
	client, err := eth.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("CZ的地址是否是合约地址：", IsContractAddress(client, common.HexToAddress("0x0000000000000000000000000000000000000000")))
	fmt.Println("真实合约地址：", IsContractAddress(client, common.HexToAddress("0xae13d989daC2f0dEbFf460aC112a837C89BAa7cd")))
}
