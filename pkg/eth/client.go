package eth

import (
	"context"
	"crypto/ecdsa"
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/ethclient"
)

// Dial 按给定 URL 连接节点。
func Dial(url string) (*ethclient.Client, error) {
	client, err := ethclient.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("ethclient dial: %w", err)
	}
	return client, nil
}

// NewClient 使用 LoadConfig 里的 RPC_URL 连接节点。
func NewClient() (*ethclient.Client, error) {
	return Dial(LoadConfig().RPCURL)
}

// MustClient 同 NewClient，失败直接 panic（学习示例用）。
func MustClient() *ethclient.Client {
	client, err := NewClient()
	if err != nil {
		panic(err)
	}
	return client
}
func NewAuth(ctx context.Context, client *ethclient.Client, key *ecdsa.PrivateKey) (*bind.TransactOpts, error) {
	chainID, err := client.ChainID(ctx)
	if err != nil {
		return nil, err
	}
	return bind.NewKeyedTransactorWithChainID(key, chainID)
}

func NewWssClient() *ethclient.Client {
	client, err := Dial("wss://bsc-rpc.publicnode.com")
	if err != nil {
		panic(err)
	}
	return client
}
