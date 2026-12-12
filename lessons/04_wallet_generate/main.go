package main

import (
	"crypto/ecdsa"
	"fmt"
	"log"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"golang.org/x/crypto/sha3"
)

func main() {
	// 生成一个新的钱包
	walletPrivateKey, err := crypto.GenerateKey()
	if err != nil {
		log.Fatal(err)
	}
	// 查看私钥 和 公钥地址
	fmt.Println("私钥：", walletPrivateKey)
	// 转换为字节 使用 ecdsa
	bytesPrivateKey := crypto.FromECDSA(walletPrivateKey)
	fmt.Println("私钥字节：", bytesPrivateKey)
	// 转换为16进制
	hexPrivateKet := hexutil.Encode(bytesPrivateKey)
	fmt.Println("私钥16进制：", hexPrivateKet)
	// 获取公钥
	walletPub := walletPrivateKey.Public()
	fmt.Println("公钥：", walletPub)
	pubECDSA, ok := walletPub.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("公钥转换失败")
	}
	fmt.Println("公钥：", pubECDSA)
	pubBytes := crypto.FromECDSAPub(pubECDSA)
	fmt.Println("公钥字节：", pubBytes)
	// 转换为16进制
	hexPubECDSA := hexutil.Encode(pubBytes)
	fmt.Println("公钥16进制：", hexPubECDSA)
	// 获取公钥地址
	walletAddress := crypto.PubkeyToAddress(*pubECDSA)
	fmt.Println("钱包地址：", walletAddress)
	//地址就是公钥地址hash之后 取最后20字节 再加上0x
	hash := sha3.NewLegacyKeccak256()
	// 从1开始 因为0是0x
	hash.Write(pubBytes[1:])
	// 取最后20字节 再加上0x
	fmt.Println("地址：", hexutil.Encode(hash.Sum(nil)[12:]))

}
