package flapcreated

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

// Portal Flap BSC bonding curve Portal
var Portal = common.HexToAddress("0xe2cE6ab80874Fa9Fa2aAE65D277Dd6B8e65C9De0")

// TokenCreatedTopic0 = keccak256("TokenCreated(uint256,address,uint256,address,string,string,string)")
var TokenCreatedTopic0 = common.HexToHash("0x504e7f360b2e5fe33cbaaae4c593bc55305328341bf79009e43e0e3b7f699603")

// ABI 最小事件 ABI（不必整份 Portal）。只要 TokenCreated 就能解码。
const ABI = `[{"type":"event","name":"TokenCreated","inputs":[
  {"name":"ts","type":"uint256","indexed":false},
  {"name":"creator","type":"address","indexed":false},
  {"name":"nonce","type":"uint256","indexed":false},
  {"name":"token","type":"address","indexed":false},
  {"name":"name","type":"string","indexed":false},
  {"name":"symbol","type":"string","indexed":false},
  {"name":"meta","type":"string","indexed":false}
]}]`

// EventName ABI 里的事件名
const EventName = "TokenCreated"

// Event 对应 ABI 事件字段。
// Unpack 要求：字段名与 ABI name 对应（首字母大写导出），类型匹配。
type Event struct {
	Ts      *big.Int
	Creator common.Address
	Nonce   *big.Int
	Token   common.Address
	Name    string
	Symbol  string
	Meta    string
}
