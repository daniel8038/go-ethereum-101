package eth

import "os"

// Config 存放节点与账户相关配置，统一从环境变量读取。
type Config struct {
	RPCURL     string
	PrivateKey string // 可选；发送交易等章节再用
}

// LoadConfig 读取环境变量。
//   RPC_URL      节点 RPC，未设置时用 BSC 测试网公开节点（仅学习用）
//   PRIVATE_KEY  私钥（勿提交到 git）
func LoadConfig() Config {
	rpc := os.Getenv("RPC_URL")
	if rpc == "" {
		rpc = "https://data-seed-prebsc-1-s1.binance.org:8545"
	}
	return Config{
		RPCURL:     rpc,
		PrivateKey: os.Getenv("PRIVATE_KEY"),
	}
}
