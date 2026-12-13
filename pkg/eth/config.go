package eth

import (
	"os"

	"github.com/joho/godotenv"
)

const (
	MockUSDTAddress = "0xaE49bFCe31392A55eF3332B9a07d0534122327CA"
)

// Config 存放节点与账户相关配置，统一从环境变量读取。
type Config struct {
	RPCURL     string
	PrivateKey string // 可选；发送交易等章节再用
}

// 这里是被引入就会执行的
func init() {
	// 等同于 JS 的 dotenv：从项目根目录 .env 加载到进程环境变量。
	// 文件不存在时忽略；已 export 的环境变量不会被覆盖。
	_ = godotenv.Load()
}

// LoadConfig 读取环境变量。
//
//	RPC_URL      节点 RPC，未设置时用 BSC 测试网公开节点（仅学习用）
//	PRIVATE_KEY  私钥（勿提交到 git）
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
