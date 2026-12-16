// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package simple_erc20

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
	_ = time.Tick
	_ = context.Background
)

// SimpleERC20MetaData contains all meta data concerning the SimpleERC20 contract.
var SimpleERC20MetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"name_\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"symbol_\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"initialSupply\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"allowance\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"approve\",\"inputs\":[{\"name\":\"spender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"balanceOf\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"decimals\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"name\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"symbol\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalSupply\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transfer\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferFrom\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"Approval\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"spender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Transfer\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false}]",
	Bin: "0x608060405234801561000f575f80fd5b50604051620008f3380380620008f383398101604081905261003091610150565b5f61003b848261023b565b506001610048838261023b565b506002819055335f818152600360209081526040808320859055518481527fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef910160405180910390a35050506102fa565b634e487b7160e01b5f52604160045260245ffd5b5f82601f8301126100bc575f80fd5b81516001600160401b03808211156100d6576100d6610099565b604051601f8301601f19908116603f011681019082821181831017156100fe576100fe610099565b816040528381526020925086602085880101111561011a575f80fd5b5f91505b8382101561013b578582018301518183018401529082019061011e565b5f602085830101528094505050505092915050565b5f805f60608486031215610162575f80fd5b83516001600160401b0380821115610178575f80fd5b610184878388016100ad565b94506020860151915080821115610199575f80fd5b506101a6868287016100ad565b925050604084015190509250925092565b600181811c908216806101cb57607f821691505b6020821081036101e957634e487b7160e01b5f52602260045260245ffd5b50919050565b601f82111561023657805f5260205f20601f840160051c810160208510156102145750805b601f840160051c820191505b81811015610233575f8155600101610220565b50505b505050565b81516001600160401b0381111561025457610254610099565b6102688161026284546101b7565b846101ef565b602080601f83116001811461029b575f84156102845750858301515b5f19600386901b1c1916600185901b1785556102f2565b5f85815260208120601f198616915b828110156102c9578886015182559484019460019091019084016102aa565b50858210156102e657878501515f19600388901b60f8161c191681555b505060018460011b0185555b505050505050565b6105eb80620003085f395ff3fe608060405234801561000f575f80fd5b5060043610610090575f3560e01c8063313ce56711610063578063313ce567146100ff57806370a082311461011957806395d89b4114610138578063a9059cbb14610140578063dd62ed3e14610153575f80fd5b806306fdde0314610094578063095ea7b3146100b257806318160ddd146100d557806323b872dd146100ec575b5f80fd5b61009c61017d565b6040516100a99190610445565b60405180910390f35b6100c56100c03660046104ac565b610208565b60405190151581526020016100a9565b6100de60025481565b6040519081526020016100a9565b6100c56100fa3660046104d4565b610274565b610107601281565b60405160ff90911681526020016100a9565b6100de61012736600461050d565b60036020525f908152604090205481565b61009c610324565b6100c561014e3660046104ac565b610331565b6100de61016136600461052d565b600460209081525f928352604080842090915290825290205481565b5f80546101899061055e565b80601f01602080910402602001604051908101604052809291908181526020018280546101b59061055e565b80156102005780601f106101d757610100808354040283529160200191610200565b820191905f5260205f20905b8154815290600101906020018083116101e357829003601f168201915b505050505081565b335f8181526004602090815260408083206001600160a01b038716808552925280832085905551919290917f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925906102629086815260200190565b60405180910390a35060015b92915050565b6001600160a01b0383165f908152600460209081526040808320338452909152812054828110156102d85760405162461bcd60e51b8152602060048201526009602482015268616c6c6f77616e636560b81b60448201526064015b60405180910390fd5b5f19811461030e576102ea8382610596565b6001600160a01b0386165f9081526004602090815260408083203384529091529020555b610319858585610346565b506001949350505050565b600180546101899061055e565b5f61033d338484610346565b50600192915050565b6001600160a01b0382166103865760405162461bcd60e51b81526020600482015260076024820152667a65726f20746f60c81b60448201526064016102cf565b6001600160a01b0383165f908152600360205260409020548111156103d75760405162461bcd60e51b815260206004820152600760248201526662616c616e636560c81b60448201526064016102cf565b6001600160a01b038084165f81815260036020526040808220805486900390559285168082529083902080548501905591517fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef906104389085815260200190565b60405180910390a3505050565b5f602080835283518060208501525f5b8181101561047157858101830151858201604001528201610455565b505f604082860101526040601f19601f8301168501019250505092915050565b80356001600160a01b03811681146104a7575f80fd5b919050565b5f80604083850312156104bd575f80fd5b6104c683610491565b946020939093013593505050565b5f805f606084860312156104e6575f80fd5b6104ef84610491565b92506104fd60208501610491565b9150604084013590509250925092565b5f6020828403121561051d575f80fd5b61052682610491565b9392505050565b5f806040838503121561053e575f80fd5b61054783610491565b915061055560208401610491565b90509250929050565b600181811c9082168061057257607f821691505b60208210810361059057634e487b7160e01b5f52602260045260245ffd5b50919050565b8181038181111561026e57634e487b7160e01b5f52601160045260245ffdfea2646970667358221220b0b47a085a9ece0377d0ad61e6e5b6a3b938bc61a342093c414d5d9f098bc98d64736f6c63430008180033",
}

// SimpleERC20ABI is the input ABI used to generate the binding from.
// Deprecated: Use SimpleERC20MetaData.ABI instead.
var SimpleERC20ABI = SimpleERC20MetaData.ABI

// SimpleERC20Bin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use SimpleERC20MetaData.Bin instead.
var SimpleERC20Bin = SimpleERC20MetaData.Bin

// DeploySimpleERC20 deploys a new Ethereum contract, binding an instance of SimpleERC20 to it.
func DeploySimpleERC20(auth *bind.TransactOpts, backend bind.ContractBackend, name_ string, symbol_ string, initialSupply *big.Int) (common.Address, *types.Transaction, *SimpleERC20, error) {
	parsed, err := SimpleERC20MetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(SimpleERC20Bin), backend, name_, symbol_, initialSupply)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &SimpleERC20{SimpleERC20Caller: SimpleERC20Caller{contract: contract}, SimpleERC20Transactor: SimpleERC20Transactor{contract: contract}, SimpleERC20Filterer: SimpleERC20Filterer{contract: contract}}, nil
}

// SimpleERC20 is an auto generated Go binding around an Ethereum contract.
type SimpleERC20 struct {
	SimpleERC20Caller     // Read-only binding to the contract
	SimpleERC20Transactor // Write-only binding to the contract
	SimpleERC20Filterer   // Log filterer for contract events
}

// SimpleERC20Caller is an auto generated read-only Go binding around an Ethereum contract.
type SimpleERC20Caller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SimpleERC20Transactor is an auto generated write-only Go binding around an Ethereum contract.
type SimpleERC20Transactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SimpleERC20Filterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SimpleERC20Filterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SimpleERC20Session is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SimpleERC20Session struct {
	Contract     *SimpleERC20      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SimpleERC20CallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SimpleERC20CallerSession struct {
	Contract *SimpleERC20Caller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// SimpleERC20TransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SimpleERC20TransactorSession struct {
	Contract     *SimpleERC20Transactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// SimpleERC20Raw is an auto generated low-level Go binding around an Ethereum contract.
type SimpleERC20Raw struct {
	Contract *SimpleERC20 // Generic contract binding to access the raw methods on
}

// SimpleERC20CallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SimpleERC20CallerRaw struct {
	Contract *SimpleERC20Caller // Generic read-only contract binding to access the raw methods on
}

// SimpleERC20TransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SimpleERC20TransactorRaw struct {
	Contract *SimpleERC20Transactor // Generic write-only contract binding to access the raw methods on
}

// NewSimpleERC20 creates a new instance of SimpleERC20, bound to a specific deployed contract.
func NewSimpleERC20(address common.Address, backend bind.ContractBackend) (*SimpleERC20, error) {
	contract, err := bindSimpleERC20(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SimpleERC20{SimpleERC20Caller: SimpleERC20Caller{contract: contract}, SimpleERC20Transactor: SimpleERC20Transactor{contract: contract}, SimpleERC20Filterer: SimpleERC20Filterer{contract: contract}}, nil
}

// NewSimpleERC20Caller creates a new read-only instance of SimpleERC20, bound to a specific deployed contract.
func NewSimpleERC20Caller(address common.Address, caller bind.ContractCaller) (*SimpleERC20Caller, error) {
	contract, err := bindSimpleERC20(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SimpleERC20Caller{contract: contract}, nil
}

// NewSimpleERC20Transactor creates a new write-only instance of SimpleERC20, bound to a specific deployed contract.
func NewSimpleERC20Transactor(address common.Address, transactor bind.ContractTransactor) (*SimpleERC20Transactor, error) {
	contract, err := bindSimpleERC20(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SimpleERC20Transactor{contract: contract}, nil
}

// NewSimpleERC20Filterer creates a new log filterer instance of SimpleERC20, bound to a specific deployed contract.
func NewSimpleERC20Filterer(address common.Address, filterer bind.ContractFilterer) (*SimpleERC20Filterer, error) {
	contract, err := bindSimpleERC20(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SimpleERC20Filterer{contract: contract}, nil
}

// bindSimpleERC20 binds a generic wrapper to an already deployed contract.
func bindSimpleERC20(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SimpleERC20MetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SimpleERC20 *SimpleERC20Raw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SimpleERC20.Contract.SimpleERC20Caller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SimpleERC20 *SimpleERC20Raw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SimpleERC20.Contract.SimpleERC20Transactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SimpleERC20 *SimpleERC20Raw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SimpleERC20.Contract.SimpleERC20Transactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SimpleERC20 *SimpleERC20CallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SimpleERC20.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SimpleERC20 *SimpleERC20TransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SimpleERC20.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SimpleERC20 *SimpleERC20TransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SimpleERC20.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_SimpleERC20 *SimpleERC20Caller) Allowance(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SimpleERC20.contract.Call(opts, &out, "allowance", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_SimpleERC20 *SimpleERC20Session) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _SimpleERC20.Contract.Allowance(&_SimpleERC20.CallOpts, arg0, arg1)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_SimpleERC20 *SimpleERC20CallerSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _SimpleERC20.Contract.Allowance(&_SimpleERC20.CallOpts, arg0, arg1)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_SimpleERC20 *SimpleERC20Caller) BalanceOf(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SimpleERC20.contract.Call(opts, &out, "balanceOf", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_SimpleERC20 *SimpleERC20Session) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _SimpleERC20.Contract.BalanceOf(&_SimpleERC20.CallOpts, arg0)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_SimpleERC20 *SimpleERC20CallerSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _SimpleERC20.Contract.BalanceOf(&_SimpleERC20.CallOpts, arg0)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_SimpleERC20 *SimpleERC20Caller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _SimpleERC20.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_SimpleERC20 *SimpleERC20Session) Decimals() (uint8, error) {
	return _SimpleERC20.Contract.Decimals(&_SimpleERC20.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_SimpleERC20 *SimpleERC20CallerSession) Decimals() (uint8, error) {
	return _SimpleERC20.Contract.Decimals(&_SimpleERC20.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_SimpleERC20 *SimpleERC20Caller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _SimpleERC20.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_SimpleERC20 *SimpleERC20Session) Name() (string, error) {
	return _SimpleERC20.Contract.Name(&_SimpleERC20.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_SimpleERC20 *SimpleERC20CallerSession) Name() (string, error) {
	return _SimpleERC20.Contract.Name(&_SimpleERC20.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_SimpleERC20 *SimpleERC20Caller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _SimpleERC20.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_SimpleERC20 *SimpleERC20Session) Symbol() (string, error) {
	return _SimpleERC20.Contract.Symbol(&_SimpleERC20.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_SimpleERC20 *SimpleERC20CallerSession) Symbol() (string, error) {
	return _SimpleERC20.Contract.Symbol(&_SimpleERC20.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_SimpleERC20 *SimpleERC20Caller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SimpleERC20.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_SimpleERC20 *SimpleERC20Session) TotalSupply() (*big.Int, error) {
	return _SimpleERC20.Contract.TotalSupply(&_SimpleERC20.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_SimpleERC20 *SimpleERC20CallerSession) TotalSupply() (*big.Int, error) {
	return _SimpleERC20.Contract.TotalSupply(&_SimpleERC20.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_SimpleERC20 *SimpleERC20Transactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SimpleERC20.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_SimpleERC20 *SimpleERC20Session) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SimpleERC20.Contract.Approve(&_SimpleERC20.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_SimpleERC20 *SimpleERC20TransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SimpleERC20.Contract.Approve(&_SimpleERC20.TransactOpts, spender, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_SimpleERC20 *SimpleERC20Transactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SimpleERC20.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_SimpleERC20 *SimpleERC20Session) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SimpleERC20.Contract.Transfer(&_SimpleERC20.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_SimpleERC20 *SimpleERC20TransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SimpleERC20.Contract.Transfer(&_SimpleERC20.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_SimpleERC20 *SimpleERC20Transactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SimpleERC20.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_SimpleERC20 *SimpleERC20Session) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SimpleERC20.Contract.TransferFrom(&_SimpleERC20.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_SimpleERC20 *SimpleERC20TransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SimpleERC20.Contract.TransferFrom(&_SimpleERC20.TransactOpts, from, to, amount)
}

// SimpleERC20ApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the SimpleERC20 contract.
type SimpleERC20ApprovalIterator struct {
	Event *SimpleERC20Approval // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SimpleERC20ApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SimpleERC20Approval)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SimpleERC20Approval)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SimpleERC20ApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SimpleERC20ApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SimpleERC20Approval represents a Approval event raised by the SimpleERC20 contract.
type SimpleERC20Approval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_SimpleERC20 *SimpleERC20Filterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*SimpleERC20ApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _SimpleERC20.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &SimpleERC20ApprovalIterator{contract: _SimpleERC20.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_SimpleERC20 *SimpleERC20Filterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *SimpleERC20Approval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _SimpleERC20.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SimpleERC20Approval)
				if err := _SimpleERC20.contract.UnpackLog(event, "Approval", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_SimpleERC20 *SimpleERC20Filterer) ParseApproval(log types.Log) (*SimpleERC20Approval, error) {
	event := new(SimpleERC20Approval)
	if err := _SimpleERC20.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SimpleERC20TransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the SimpleERC20 contract.
type SimpleERC20TransferIterator struct {
	Event *SimpleERC20Transfer // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SimpleERC20TransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SimpleERC20Transfer)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SimpleERC20Transfer)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SimpleERC20TransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SimpleERC20TransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SimpleERC20Transfer represents a Transfer event raised by the SimpleERC20 contract.
type SimpleERC20Transfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_SimpleERC20 *SimpleERC20Filterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*SimpleERC20TransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SimpleERC20.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SimpleERC20TransferIterator{contract: _SimpleERC20.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_SimpleERC20 *SimpleERC20Filterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *SimpleERC20Transfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SimpleERC20.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SimpleERC20Transfer)
				if err := _SimpleERC20.contract.UnpackLog(event, "Transfer", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_SimpleERC20 *SimpleERC20Filterer) ParseTransfer(log types.Log) (*SimpleERC20Transfer, error) {
	event := new(SimpleERC20Transfer)
	if err := _SimpleERC20.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
