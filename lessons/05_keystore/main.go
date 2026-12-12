package main

import (
	"fmt"
	"log"
	"os"

	"github.com/ethereum/go-ethereum/accounts/keystore"
)

const (
	file = "./keystore/ks.json"
)

func CreateKeystore(file string) {

	ks := keystore.NewKeyStore(file, keystore.StandardScryptN, keystore.StandardScryptP)
	password := "111111"
	account, err := ks.NewAccount(password)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("账户：", account)
}

// 获取密钥库
func GetKeystore() {
	var file = "./keystore/ks.json/UTC--2026-12-12T13-11-59.260866000Z--5c731b7c0a387465f5eea65b834eb5ee2eb62281"
	password := "111111"
	ks := keystore.NewKeyStore("./keystore", keystore.StandardScryptN, keystore.StandardScryptP)

	jsonBytes, err := os.ReadFile(file)
	if err != nil {
		log.Fatal(err)
	}

	account, err := ks.Import(jsonBytes, password, password)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("账户：", account)
}
func main() {
	// 密钥库（Keystore） = 把私钥用密码加密后存成一个 JSON 文件，避免明文落盘。
	// 里面有什么  加密后的私钥 + 地址等信息（不是明文私钥）
	// 干什么用  本地保管账户：要用时输入密码解密，再签名/发交易
	// 典型场景  MetaMask 导出的 JSON、geth 的 keystore/ 目录、后端安全存热钱包
	// 创建密钥库
	// CreateKeystore(file)
	// GetKeystore()
}
