package eth

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

// TxMode 控制「模拟 / 广播」行为，由调用方显式选择。
type TxMode int

const (
	// TxModeSimulate：只 eth_call 预检，不上链。
	TxModeSimulate TxMode = iota
	// TxModeSimulateAndSend：先 eth_call，通过后再签名广播（推荐默认）。
	TxModeSimulateAndSend
	// TxModeSend：跳过预检，直接估 gas 并广播。
	TxModeSend
)

// TxOpts 组装 eth_call / 广播共用的参数。
// 空缺字段由链上 RPC 自动补齐（nonce / gas / chainID 等）。
type TxOpts struct {
	Client  *ethclient.Client // 必填
	Account *Account          // 广播必填；模拟时若 From 为空也要用它取地址
	Mode    TxMode            // 必选行为：只模拟 / 模拟+发 / 跳过预检直接发

	From  common.Address  // 可选；零值则用 Account.Address
	To    *common.Address // 合约调用填合约地址；纯转账填收款地址
	Data  []byte          // calldata；纯转账可为空
	Value *big.Int        // 可选；nil 当作 0

	GasLimit uint64   // 0 → EstimateGas
	GasPrice *big.Int // nil → SuggestGasPrice
	Nonce    *uint64  // nil → PendingNonceAt
	ChainID  *big.Int // nil → NetworkID

	// BlockNumber 仅 eth_call 用；nil = latest
	BlockNumber *big.Int
}

// TxResult 模拟 / 发送后的结果。
type TxResult struct {
	Mode     TxMode
	CallOut  []byte             // eth_call 返回值；TxModeSend 时为空
	GasLimit uint64             // 最终使用的 gasLimit
	GasPrice *big.Int           // 最终使用的 gasPrice
	Tx       *types.Transaction // 已签名交易；仅实际广播时有
}

// CallMsg 把 TxOpts 转成 ethereum.CallMsg（不访问 RPC）。
func CallMsg(opt TxOpts) (ethereum.CallMsg, error) {
	from, err := resolveFrom(opt)
	if err != nil {
		return ethereum.CallMsg{}, err
	}
	value := opt.Value
	if value == nil {
		value = big.NewInt(0)
	}
	return ethereum.CallMsg{
		From:     from,
		To:       opt.To,
		Value:    value,
		Data:     opt.Data,
		Gas:      opt.GasLimit,
		GasPrice: opt.GasPrice,
	}, nil
}

// Simulate 用 eth_call 假装执行，不上链。对应 viem simulateContract。
func Simulate(ctx context.Context, opt TxOpts) ([]byte, error) {
	if opt.Client == nil {
		return nil, fmt.Errorf("eth: TxOpts.Client is required")
	}
	msg, err := CallMsg(opt)
	if err != nil {
		return nil, err
	}
	out, err := opt.Client.CallContract(ctx, msg, opt.BlockNumber)
	if err != nil {
		return nil, fmt.Errorf("eth: simulate (eth_call) failed: %w", err)
	}
	return out, nil
}

// Estimate 估算 gasLimit / gasPrice；已有值则保留不覆盖。
func Estimate(ctx context.Context, opt TxOpts) (gasLimit uint64, gasPrice *big.Int, err error) {
	if opt.Client == nil {
		return 0, nil, fmt.Errorf("eth: TxOpts.Client is required")
	}
	msg, err := CallMsg(opt)
	if err != nil {
		return 0, nil, err
	}

	gasLimit = opt.GasLimit
	if gasLimit == 0 {
		gasLimit, err = opt.Client.EstimateGas(ctx, msg)
		if err != nil {
			return 0, nil, fmt.Errorf("eth: EstimateGas: %w", err)
		}
	}

	gasPrice = opt.GasPrice
	if gasPrice == nil {
		gasPrice, err = opt.Client.SuggestGasPrice(ctx)
		if err != nil {
			return 0, nil, fmt.Errorf("eth: SuggestGasPrice: %w", err)
		}
	}
	return gasLimit, gasPrice, nil
}

// Exec 按 Mode 执行：
//   - TxModeSimulate         → 只模拟
//   - TxModeSimulateAndSend  → 模拟通过后再发
//   - TxModeSend             → 跳过预检直接发
func Exec(ctx context.Context, opt TxOpts) (*TxResult, error) {
	if opt.Client == nil {
		return nil, fmt.Errorf("eth: TxOpts.Client is required")
	}

	result := &TxResult{Mode: opt.Mode}

	doSim := opt.Mode == TxModeSimulate || opt.Mode == TxModeSimulateAndSend
	doSend := opt.Mode == TxModeSimulateAndSend || opt.Mode == TxModeSend

	// 1) eth_call 预检
	if doSim {
		out, err := Simulate(ctx, opt)
		if err != nil {
			return nil, err
		}
		result.CallOut = out
	}

	// 2) 估 gas（只模拟也估，方便看费用；广播必须有）
	gasLimit, gasPrice, err := Estimate(ctx, opt)
	if err != nil {
		return nil, err
	}
	result.GasLimit = gasLimit
	result.GasPrice = gasPrice

	if !doSend {
		return result, nil
	}

	// 3) 签名并广播
	if opt.Account == nil || opt.Account.PrivateKey == nil {
		return nil, fmt.Errorf("eth: TxOpts.Account (with PrivateKey) is required to send")
	}
	if opt.To == nil {
		return nil, fmt.Errorf("eth: TxOpts.To is required to send (contract creation not supported here)")
	}

	from, err := resolveFrom(opt)
	if err != nil {
		return nil, err
	}
	nonce, err := resolveNonce(ctx, opt, from)
	if err != nil {
		return nil, err
	}
	chainID, err := resolveChainID(ctx, opt)
	if err != nil {
		return nil, err
	}

	value := opt.Value
	if value == nil {
		value = big.NewInt(0)
	}

	tx := types.NewTransaction(nonce, *opt.To, value, gasLimit, gasPrice, opt.Data)
	signed, err := types.SignTx(tx, types.NewEIP155Signer(chainID), opt.Account.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("eth: SignTx: %w", err)
	}
	if err := opt.Client.SendTransaction(ctx, signed); err != nil {
		return nil, fmt.Errorf("eth: SendTransaction: %w", err)
	}
	result.Tx = signed
	return result, nil
}

func resolveFrom(opt TxOpts) (common.Address, error) {
	if opt.From != (common.Address{}) {
		return opt.From, nil
	}
	if opt.Account != nil {
		return opt.Account.Address, nil
	}
	return common.Address{}, fmt.Errorf("eth: From or Account is required")
}

func resolveNonce(ctx context.Context, opt TxOpts, from common.Address) (uint64, error) {
	if opt.Nonce != nil {
		return *opt.Nonce, nil
	}
	nonce, err := opt.Client.PendingNonceAt(ctx, from)
	if err != nil {
		return 0, fmt.Errorf("eth: PendingNonceAt: %w", err)
	}
	return nonce, nil
}

func resolveChainID(ctx context.Context, opt TxOpts) (*big.Int, error) {
	if opt.ChainID != nil {
		return opt.ChainID, nil
	}
	chainID, err := opt.Client.NetworkID(ctx)
	if err != nil {
		return nil, fmt.Errorf("eth: NetworkID: %w", err)
	}
	return chainID, nil
}
