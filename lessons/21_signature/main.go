package main

import (
	"fmt"
	"log"

	"go-evm-101/pkg/eth"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

func main() {
	// 生成签名 + 验证签名（个人消息，不是交易）
	// 流程：消息 → hash → 私钥 Sign → 得到 sig → 用 hash+sig 恢复公钥/地址 → 对比

	account := eth.NewAccount(eth.LoadConfig().PrivateKey)
	msg := []byte("hello go-ethereum")

	// accounts.TextHash：以太坊个人签名前缀
	//   "\x19Ethereum Signed Message:\n" + len(msg) + msg 再 keccak256
	//   和 MetaMask personal_sign 同一套，避免把任意数据误当成交易签
	hash := accounts.TextHash(msg)
	fmt.Println("address:", account.Address.Hex())
	fmt.Println("hash:   ", hexutil.Encode(hash))

	// crypto.Sign(hash, privKey)
	//   参数：32 字节 hash、私钥
	//   返回：65 字节签名 R||S||V（V 为 0/1），error
	sig, err := crypto.Sign(hash, account.PrivateKey)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("sig:    ", hexutil.Encode(sig))

	// ---------- 验证方式 1：恢复地址（最常用）----------
	// crypto.SigToPub(hash, sig) → 公钥
	// 再 PubkeyToAddress，看是否等于声称的地址
	pub, err := crypto.SigToPub(hash, sig)
	if err != nil {
		log.Fatal(err)
	}
	recovered := crypto.PubkeyToAddress(*pub)
	fmt.Println("recover:", recovered.Hex())
	fmt.Println("match:  ", recovered == account.Address)

	// ---------- 验证方式 2：VerifySignature（不恢复地址）----------
	// 参数：未压缩公钥字节（去掉 04 前缀的 64 字节）、hash、签名的前 64 字节（不要 V）
	pubBytes := crypto.FromECDSAPub(pub)[1:]
	ok := crypto.VerifySignature(pubBytes, hash, sig[:64])
	fmt.Println("verify: ", ok)
}
