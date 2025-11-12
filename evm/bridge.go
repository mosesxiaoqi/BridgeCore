// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package evm

import (
	"errors"
	"math/big"
	"strings"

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
)

// EvmMetaData contains all meta data concerning the Evm contract.
var EvmMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"initialOwner\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"allowedSigners\",\"type\":\"address[]\"},{\"internalType\":\"address\",\"name\":\"usdt\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"aggregationRouterV5\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"feeAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"ECDSAInvalidSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"length\",\"type\":\"uint256\"}],\"name\":\"ECDSAInvalidSignatureLength\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"ECDSAInvalidSignatureS\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"length\",\"type\":\"uint256\"}],\"name\":\"StringsInsufficientHexLength\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"orderId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"toAddress\",\"type\":\"string\"}],\"name\":\"Deposit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"spentAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"swapReturnAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"orderId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"toAddress\",\"type\":\"string\"}],\"name\":\"DepositErc20\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"baseAmt\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"ratio\",\"type\":\"uint256\"}],\"name\":\"Fee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"FeeReceiver\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"orderId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"status\",\"type\":\"uint8\"}],\"name\":\"OrderStatus\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"orderId\",\"type\":\"uint256\"}],\"name\":\"Refund\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"result\",\"type\":\"bool\"}],\"name\":\"TokenList\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"orderId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"realAmount\",\"type\":\"uint256\"}],\"name\":\"Withdraw\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"orderId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"realAmount\",\"type\":\"uint256\"}],\"name\":\"WithdrawERC20\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"AGGREGATION_ROUTER_V5_ADDRESS\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"USDT_ADDRESS\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orderId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"toChainId\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"toAddress\",\"type\":\"string\"}],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"orderId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"toChainId\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"toAddress\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"exchangeData\",\"type\":\"bytes\"}],\"name\":\"depositErc20\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeReceiver\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"feeWhitelist\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"fees\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"baseAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"ratio\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"}],\"name\":\"isAllowedSigner\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orderId\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"address[]\",\"name\":\"allSigners\",\"type\":\"address[]\"},{\"internalType\":\"bytes[]\",\"name\":\"signatures\",\"type\":\"bytes[]\"}],\"name\":\"orderStatus\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"orders\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"side\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"to\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"status\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orderId\",\"type\":\"uint256\"},{\"internalType\":\"address[]\",\"name\":\"allSigners\",\"type\":\"address[]\"},{\"internalType\":\"bytes[]\",\"name\":\"signatures\",\"type\":\"bytes[]\"}],\"name\":\"refund\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"baseAmt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"ratio\",\"type\":\"uint256\"}],\"name\":\"setFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"setFeeReceiver\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"result\",\"type\":\"bool\"}],\"name\":\"setTokenList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"signers\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"tokenList\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"addresspayable\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"orderId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fromChainId\",\"type\":\"uint256\"},{\"internalType\":\"address[]\",\"name\":\"allSigners\",\"type\":\"address[]\"},{\"internalType\":\"bytes[]\",\"name\":\"signatures\",\"type\":\"bytes[]\"}],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"orderId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fromChainId\",\"type\":\"uint256\"},{\"internalType\":\"address[]\",\"name\":\"allSigners\",\"type\":\"address[]\"},{\"internalType\":\"bytes[]\",\"name\":\"signatures\",\"type\":\"bytes[]\"}],\"name\":\"withdrawErc20\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// EvmABI is the input ABI used to generate the binding from.
// Deprecated: Use EvmMetaData.ABI instead.
var EvmABI = EvmMetaData.ABI

// Evm is an auto generated Go binding around an Ethereum contract.
type Evm struct {
	EvmCaller     // Read-only binding to the contract
	EvmTransactor // Write-only binding to the contract
	EvmFilterer   // Log filterer for contract events
}

// EvmCaller is an auto generated read-only Go binding around an Ethereum contract.
type EvmCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EvmTransactor is an auto generated write-only Go binding around an Ethereum contract.
type EvmTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EvmFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type EvmFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EvmSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type EvmSession struct {
	Contract     *Evm              // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// EvmCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type EvmCallerSession struct {
	Contract *EvmCaller    // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// EvmTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type EvmTransactorSession struct {
	Contract     *EvmTransactor    // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// EvmRaw is an auto generated low-level Go binding around an Ethereum contract.
type EvmRaw struct {
	Contract *Evm // Generic contract binding to access the raw methods on
}

// EvmCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type EvmCallerRaw struct {
	Contract *EvmCaller // Generic read-only contract binding to access the raw methods on
}

// EvmTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type EvmTransactorRaw struct {
	Contract *EvmTransactor // Generic write-only contract binding to access the raw methods on
}

// NewEvm creates a new instance of Evm, bound to a specific deployed contract.
func NewEvm(address common.Address, backend bind.ContractBackend) (*Evm, error) {
	contract, err := bindEvm(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Evm{EvmCaller: EvmCaller{contract: contract}, EvmTransactor: EvmTransactor{contract: contract}, EvmFilterer: EvmFilterer{contract: contract}}, nil
}

// NewEvmCaller creates a new read-only instance of Evm, bound to a specific deployed contract.
func NewEvmCaller(address common.Address, caller bind.ContractCaller) (*EvmCaller, error) {
	contract, err := bindEvm(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &EvmCaller{contract: contract}, nil
}

// NewEvmTransactor creates a new write-only instance of Evm, bound to a specific deployed contract.
func NewEvmTransactor(address common.Address, transactor bind.ContractTransactor) (*EvmTransactor, error) {
	contract, err := bindEvm(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &EvmTransactor{contract: contract}, nil
}

// NewEvmFilterer creates a new log filterer instance of Evm, bound to a specific deployed contract.
func NewEvmFilterer(address common.Address, filterer bind.ContractFilterer) (*EvmFilterer, error) {
	contract, err := bindEvm(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &EvmFilterer{contract: contract}, nil
}

// bindEvm binds a generic wrapper to an already deployed contract.
func bindEvm(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := EvmMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Evm *EvmRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Evm.Contract.EvmCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Evm *EvmRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Evm.Contract.EvmTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Evm *EvmRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Evm.Contract.EvmTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Evm *EvmCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Evm.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Evm *EvmTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Evm.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Evm *EvmTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Evm.Contract.contract.Transact(opts, method, params...)
}

// AGGREGATIONROUTERV5ADDRESS is a free data retrieval call binding the contract method 0x9fdd761d.
//
// Solidity: function AGGREGATION_ROUTER_V5_ADDRESS() view returns(address)
func (_Evm *EvmCaller) AGGREGATIONROUTERV5ADDRESS(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Evm.contract.Call(opts, &out, "AGGREGATION_ROUTER_V5_ADDRESS")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AGGREGATIONROUTERV5ADDRESS is a free data retrieval call binding the contract method 0x9fdd761d.
//
// Solidity: function AGGREGATION_ROUTER_V5_ADDRESS() view returns(address)
func (_Evm *EvmSession) AGGREGATIONROUTERV5ADDRESS() (common.Address, error) {
	return _Evm.Contract.AGGREGATIONROUTERV5ADDRESS(&_Evm.CallOpts)
}

// AGGREGATIONROUTERV5ADDRESS is a free data retrieval call binding the contract method 0x9fdd761d.
//
// Solidity: function AGGREGATION_ROUTER_V5_ADDRESS() view returns(address)
func (_Evm *EvmCallerSession) AGGREGATIONROUTERV5ADDRESS() (common.Address, error) {
	return _Evm.Contract.AGGREGATIONROUTERV5ADDRESS(&_Evm.CallOpts)
}

// USDTADDRESS is a free data retrieval call binding the contract method 0xc1892058.
//
// Solidity: function USDT_ADDRESS() view returns(address)
func (_Evm *EvmCaller) USDTADDRESS(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Evm.contract.Call(opts, &out, "USDT_ADDRESS")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// USDTADDRESS is a free data retrieval call binding the contract method 0xc1892058.
//
// Solidity: function USDT_ADDRESS() view returns(address)
func (_Evm *EvmSession) USDTADDRESS() (common.Address, error) {
	return _Evm.Contract.USDTADDRESS(&_Evm.CallOpts)
}

// USDTADDRESS is a free data retrieval call binding the contract method 0xc1892058.
//
// Solidity: function USDT_ADDRESS() view returns(address)
func (_Evm *EvmCallerSession) USDTADDRESS() (common.Address, error) {
	return _Evm.Contract.USDTADDRESS(&_Evm.CallOpts)
}

// FeeReceiver is a free data retrieval call binding the contract method 0xb3f00674.
//
// Solidity: function feeReceiver() view returns(address)
func (_Evm *EvmCaller) FeeReceiver(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Evm.contract.Call(opts, &out, "feeReceiver")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeReceiver is a free data retrieval call binding the contract method 0xb3f00674.
//
// Solidity: function feeReceiver() view returns(address)
func (_Evm *EvmSession) FeeReceiver() (common.Address, error) {
	return _Evm.Contract.FeeReceiver(&_Evm.CallOpts)
}

// FeeReceiver is a free data retrieval call binding the contract method 0xb3f00674.
//
// Solidity: function feeReceiver() view returns(address)
func (_Evm *EvmCallerSession) FeeReceiver() (common.Address, error) {
	return _Evm.Contract.FeeReceiver(&_Evm.CallOpts)
}

// FeeWhitelist is a free data retrieval call binding the contract method 0xd408f657.
//
// Solidity: function feeWhitelist(address ) view returns(bool)
func (_Evm *EvmCaller) FeeWhitelist(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _Evm.contract.Call(opts, &out, "feeWhitelist", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// FeeWhitelist is a free data retrieval call binding the contract method 0xd408f657.
//
// Solidity: function feeWhitelist(address ) view returns(bool)
func (_Evm *EvmSession) FeeWhitelist(arg0 common.Address) (bool, error) {
	return _Evm.Contract.FeeWhitelist(&_Evm.CallOpts, arg0)
}

// FeeWhitelist is a free data retrieval call binding the contract method 0xd408f657.
//
// Solidity: function feeWhitelist(address ) view returns(bool)
func (_Evm *EvmCallerSession) FeeWhitelist(arg0 common.Address) (bool, error) {
	return _Evm.Contract.FeeWhitelist(&_Evm.CallOpts, arg0)
}

// Fees is a free data retrieval call binding the contract method 0xfaaebd21.
//
// Solidity: function fees(address ) view returns(uint256 baseAmount, uint256 ratio)
func (_Evm *EvmCaller) Fees(opts *bind.CallOpts, arg0 common.Address) (struct {
	BaseAmount *big.Int
	Ratio      *big.Int
}, error) {
	var out []interface{}
	err := _Evm.contract.Call(opts, &out, "fees", arg0)

	outstruct := new(struct {
		BaseAmount *big.Int
		Ratio      *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.BaseAmount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Ratio = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Fees is a free data retrieval call binding the contract method 0xfaaebd21.
//
// Solidity: function fees(address ) view returns(uint256 baseAmount, uint256 ratio)
func (_Evm *EvmSession) Fees(arg0 common.Address) (struct {
	BaseAmount *big.Int
	Ratio      *big.Int
}, error) {
	return _Evm.Contract.Fees(&_Evm.CallOpts, arg0)
}

// Fees is a free data retrieval call binding the contract method 0xfaaebd21.
//
// Solidity: function fees(address ) view returns(uint256 baseAmount, uint256 ratio)
func (_Evm *EvmCallerSession) Fees(arg0 common.Address) (struct {
	BaseAmount *big.Int
	Ratio      *big.Int
}, error) {
	return _Evm.Contract.Fees(&_Evm.CallOpts, arg0)
}

// IsAllowedSigner is a free data retrieval call binding the contract method 0xcabb9e7a.
//
// Solidity: function isAllowedSigner(address signer) view returns(bool)
func (_Evm *EvmCaller) IsAllowedSigner(opts *bind.CallOpts, signer common.Address) (bool, error) {
	var out []interface{}
	err := _Evm.contract.Call(opts, &out, "isAllowedSigner", signer)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAllowedSigner is a free data retrieval call binding the contract method 0xcabb9e7a.
//
// Solidity: function isAllowedSigner(address signer) view returns(bool)
func (_Evm *EvmSession) IsAllowedSigner(signer common.Address) (bool, error) {
	return _Evm.Contract.IsAllowedSigner(&_Evm.CallOpts, signer)
}

// IsAllowedSigner is a free data retrieval call binding the contract method 0xcabb9e7a.
//
// Solidity: function isAllowedSigner(address signer) view returns(bool)
func (_Evm *EvmCallerSession) IsAllowedSigner(signer common.Address) (bool, error) {
	return _Evm.Contract.IsAllowedSigner(&_Evm.CallOpts, signer)
}

// Orders is a free data retrieval call binding the contract method 0xa85c38ef.
//
// Solidity: function orders(uint256 ) view returns(uint256 chainId, string side, address from, string to, uint256 amount, address token, uint8 status)
func (_Evm *EvmCaller) Orders(opts *bind.CallOpts, arg0 *big.Int) (struct {
	ChainId *big.Int
	Side    string
	From    common.Address
	To      string
	Amount  *big.Int
	Token   common.Address
	Status  uint8
}, error) {
	var out []interface{}
	err := _Evm.contract.Call(opts, &out, "orders", arg0)

	outstruct := new(struct {
		ChainId *big.Int
		Side    string
		From    common.Address
		To      string
		Amount  *big.Int
		Token   common.Address
		Status  uint8
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ChainId = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Side = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.From = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)
	outstruct.To = *abi.ConvertType(out[3], new(string)).(*string)
	outstruct.Amount = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.Token = *abi.ConvertType(out[5], new(common.Address)).(*common.Address)
	outstruct.Status = *abi.ConvertType(out[6], new(uint8)).(*uint8)

	return *outstruct, err

}

// Orders is a free data retrieval call binding the contract method 0xa85c38ef.
//
// Solidity: function orders(uint256 ) view returns(uint256 chainId, string side, address from, string to, uint256 amount, address token, uint8 status)
func (_Evm *EvmSession) Orders(arg0 *big.Int) (struct {
	ChainId *big.Int
	Side    string
	From    common.Address
	To      string
	Amount  *big.Int
	Token   common.Address
	Status  uint8
}, error) {
	return _Evm.Contract.Orders(&_Evm.CallOpts, arg0)
}

// Orders is a free data retrieval call binding the contract method 0xa85c38ef.
//
// Solidity: function orders(uint256 ) view returns(uint256 chainId, string side, address from, string to, uint256 amount, address token, uint8 status)
func (_Evm *EvmCallerSession) Orders(arg0 *big.Int) (struct {
	ChainId *big.Int
	Side    string
	From    common.Address
	To      string
	Amount  *big.Int
	Token   common.Address
	Status  uint8
}, error) {
	return _Evm.Contract.Orders(&_Evm.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Evm *EvmCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Evm.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Evm *EvmSession) Owner() (common.Address, error) {
	return _Evm.Contract.Owner(&_Evm.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Evm *EvmCallerSession) Owner() (common.Address, error) {
	return _Evm.Contract.Owner(&_Evm.CallOpts)
}

// Signers is a free data retrieval call binding the contract method 0x2079fb9a.
//
// Solidity: function signers(uint256 ) view returns(address)
func (_Evm *EvmCaller) Signers(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _Evm.contract.Call(opts, &out, "signers", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Signers is a free data retrieval call binding the contract method 0x2079fb9a.
//
// Solidity: function signers(uint256 ) view returns(address)
func (_Evm *EvmSession) Signers(arg0 *big.Int) (common.Address, error) {
	return _Evm.Contract.Signers(&_Evm.CallOpts, arg0)
}

// Signers is a free data retrieval call binding the contract method 0x2079fb9a.
//
// Solidity: function signers(uint256 ) view returns(address)
func (_Evm *EvmCallerSession) Signers(arg0 *big.Int) (common.Address, error) {
	return _Evm.Contract.Signers(&_Evm.CallOpts, arg0)
}

// TokenList is a free data retrieval call binding the contract method 0x64e9f35f.
//
// Solidity: function tokenList(address ) view returns(bool)
func (_Evm *EvmCaller) TokenList(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _Evm.contract.Call(opts, &out, "tokenList", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// TokenList is a free data retrieval call binding the contract method 0x64e9f35f.
//
// Solidity: function tokenList(address ) view returns(bool)
func (_Evm *EvmSession) TokenList(arg0 common.Address) (bool, error) {
	return _Evm.Contract.TokenList(&_Evm.CallOpts, arg0)
}

// TokenList is a free data retrieval call binding the contract method 0x64e9f35f.
//
// Solidity: function tokenList(address ) view returns(bool)
func (_Evm *EvmCallerSession) TokenList(arg0 common.Address) (bool, error) {
	return _Evm.Contract.TokenList(&_Evm.CallOpts, arg0)
}

// Deposit is a paid mutator transaction binding the contract method 0xfca32ac3.
//
// Solidity: function deposit(uint256 orderId, uint256 toChainId, string toAddress) payable returns()
func (_Evm *EvmTransactor) Deposit(opts *bind.TransactOpts, orderId *big.Int, toChainId *big.Int, toAddress string) (*types.Transaction, error) {
	return _Evm.contract.Transact(opts, "deposit", orderId, toChainId, toAddress)
}

// Deposit is a paid mutator transaction binding the contract method 0xfca32ac3.
//
// Solidity: function deposit(uint256 orderId, uint256 toChainId, string toAddress) payable returns()
func (_Evm *EvmSession) Deposit(orderId *big.Int, toChainId *big.Int, toAddress string) (*types.Transaction, error) {
	return _Evm.Contract.Deposit(&_Evm.TransactOpts, orderId, toChainId, toAddress)
}

// Deposit is a paid mutator transaction binding the contract method 0xfca32ac3.
//
// Solidity: function deposit(uint256 orderId, uint256 toChainId, string toAddress) payable returns()
func (_Evm *EvmTransactorSession) Deposit(orderId *big.Int, toChainId *big.Int, toAddress string) (*types.Transaction, error) {
	return _Evm.Contract.Deposit(&_Evm.TransactOpts, orderId, toChainId, toAddress)
}

// DepositErc20 is a paid mutator transaction binding the contract method 0x6fcea72f.
//
// Solidity: function depositErc20(address token, uint256 amount, uint256 orderId, uint256 toChainId, string toAddress, bytes exchangeData) payable returns()
func (_Evm *EvmTransactor) DepositErc20(opts *bind.TransactOpts, token common.Address, amount *big.Int, orderId *big.Int, toChainId *big.Int, toAddress string, exchangeData []byte) (*types.Transaction, error) {
	return _Evm.contract.Transact(opts, "depositErc20", token, amount, orderId, toChainId, toAddress, exchangeData)
}

// DepositErc20 is a paid mutator transaction binding the contract method 0x6fcea72f.
//
// Solidity: function depositErc20(address token, uint256 amount, uint256 orderId, uint256 toChainId, string toAddress, bytes exchangeData) payable returns()
func (_Evm *EvmSession) DepositErc20(token common.Address, amount *big.Int, orderId *big.Int, toChainId *big.Int, toAddress string, exchangeData []byte) (*types.Transaction, error) {
	return _Evm.Contract.DepositErc20(&_Evm.TransactOpts, token, amount, orderId, toChainId, toAddress, exchangeData)
}

// DepositErc20 is a paid mutator transaction binding the contract method 0x6fcea72f.
//
// Solidity: function depositErc20(address token, uint256 amount, uint256 orderId, uint256 toChainId, string toAddress, bytes exchangeData) payable returns()
func (_Evm *EvmTransactorSession) DepositErc20(token common.Address, amount *big.Int, orderId *big.Int, toChainId *big.Int, toAddress string, exchangeData []byte) (*types.Transaction, error) {
	return _Evm.Contract.DepositErc20(&_Evm.TransactOpts, token, amount, orderId, toChainId, toAddress, exchangeData)
}

// OrderStatus is a paid mutator transaction binding the contract method 0x3afe9920.
//
// Solidity: function orderStatus(uint256 orderId, uint8 status, address[] allSigners, bytes[] signatures) returns()
func (_Evm *EvmTransactor) OrderStatus(opts *bind.TransactOpts, orderId *big.Int, status uint8, allSigners []common.Address, signatures [][]byte) (*types.Transaction, error) {
	return _Evm.contract.Transact(opts, "orderStatus", orderId, status, allSigners, signatures)
}

// OrderStatus is a paid mutator transaction binding the contract method 0x3afe9920.
//
// Solidity: function orderStatus(uint256 orderId, uint8 status, address[] allSigners, bytes[] signatures) returns()
func (_Evm *EvmSession) OrderStatus(orderId *big.Int, status uint8, allSigners []common.Address, signatures [][]byte) (*types.Transaction, error) {
	return _Evm.Contract.OrderStatus(&_Evm.TransactOpts, orderId, status, allSigners, signatures)
}

// OrderStatus is a paid mutator transaction binding the contract method 0x3afe9920.
//
// Solidity: function orderStatus(uint256 orderId, uint8 status, address[] allSigners, bytes[] signatures) returns()
func (_Evm *EvmTransactorSession) OrderStatus(orderId *big.Int, status uint8, allSigners []common.Address, signatures [][]byte) (*types.Transaction, error) {
	return _Evm.Contract.OrderStatus(&_Evm.TransactOpts, orderId, status, allSigners, signatures)
}

// Refund is a paid mutator transaction binding the contract method 0xff403a73.
//
// Solidity: function refund(uint256 orderId, address[] allSigners, bytes[] signatures) returns()
func (_Evm *EvmTransactor) Refund(opts *bind.TransactOpts, orderId *big.Int, allSigners []common.Address, signatures [][]byte) (*types.Transaction, error) {
	return _Evm.contract.Transact(opts, "refund", orderId, allSigners, signatures)
}

// Refund is a paid mutator transaction binding the contract method 0xff403a73.
//
// Solidity: function refund(uint256 orderId, address[] allSigners, bytes[] signatures) returns()
func (_Evm *EvmSession) Refund(orderId *big.Int, allSigners []common.Address, signatures [][]byte) (*types.Transaction, error) {
	return _Evm.Contract.Refund(&_Evm.TransactOpts, orderId, allSigners, signatures)
}

// Refund is a paid mutator transaction binding the contract method 0xff403a73.
//
// Solidity: function refund(uint256 orderId, address[] allSigners, bytes[] signatures) returns()
func (_Evm *EvmTransactorSession) Refund(orderId *big.Int, allSigners []common.Address, signatures [][]byte) (*types.Transaction, error) {
	return _Evm.Contract.Refund(&_Evm.TransactOpts, orderId, allSigners, signatures)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Evm *EvmTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Evm.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Evm *EvmSession) RenounceOwnership() (*types.Transaction, error) {
	return _Evm.Contract.RenounceOwnership(&_Evm.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Evm *EvmTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _Evm.Contract.RenounceOwnership(&_Evm.TransactOpts)
}

// SetFee is a paid mutator transaction binding the contract method 0xc1b1660e.
//
// Solidity: function setFee(address token, uint256 baseAmt, uint256 ratio) returns()
func (_Evm *EvmTransactor) SetFee(opts *bind.TransactOpts, token common.Address, baseAmt *big.Int, ratio *big.Int) (*types.Transaction, error) {
	return _Evm.contract.Transact(opts, "setFee", token, baseAmt, ratio)
}

// SetFee is a paid mutator transaction binding the contract method 0xc1b1660e.
//
// Solidity: function setFee(address token, uint256 baseAmt, uint256 ratio) returns()
func (_Evm *EvmSession) SetFee(token common.Address, baseAmt *big.Int, ratio *big.Int) (*types.Transaction, error) {
	return _Evm.Contract.SetFee(&_Evm.TransactOpts, token, baseAmt, ratio)
}

// SetFee is a paid mutator transaction binding the contract method 0xc1b1660e.
//
// Solidity: function setFee(address token, uint256 baseAmt, uint256 ratio) returns()
func (_Evm *EvmTransactorSession) SetFee(token common.Address, baseAmt *big.Int, ratio *big.Int) (*types.Transaction, error) {
	return _Evm.Contract.SetFee(&_Evm.TransactOpts, token, baseAmt, ratio)
}

// SetFeeReceiver is a paid mutator transaction binding the contract method 0xefdcd974.
//
// Solidity: function setFeeReceiver(address receiver) returns()
func (_Evm *EvmTransactor) SetFeeReceiver(opts *bind.TransactOpts, receiver common.Address) (*types.Transaction, error) {
	return _Evm.contract.Transact(opts, "setFeeReceiver", receiver)
}

// SetFeeReceiver is a paid mutator transaction binding the contract method 0xefdcd974.
//
// Solidity: function setFeeReceiver(address receiver) returns()
func (_Evm *EvmSession) SetFeeReceiver(receiver common.Address) (*types.Transaction, error) {
	return _Evm.Contract.SetFeeReceiver(&_Evm.TransactOpts, receiver)
}

// SetFeeReceiver is a paid mutator transaction binding the contract method 0xefdcd974.
//
// Solidity: function setFeeReceiver(address receiver) returns()
func (_Evm *EvmTransactorSession) SetFeeReceiver(receiver common.Address) (*types.Transaction, error) {
	return _Evm.Contract.SetFeeReceiver(&_Evm.TransactOpts, receiver)
}

// SetTokenList is a paid mutator transaction binding the contract method 0xcb03ffaa.
//
// Solidity: function setTokenList(address token, bool result) returns()
func (_Evm *EvmTransactor) SetTokenList(opts *bind.TransactOpts, token common.Address, result bool) (*types.Transaction, error) {
	return _Evm.contract.Transact(opts, "setTokenList", token, result)
}

// SetTokenList is a paid mutator transaction binding the contract method 0xcb03ffaa.
//
// Solidity: function setTokenList(address token, bool result) returns()
func (_Evm *EvmSession) SetTokenList(token common.Address, result bool) (*types.Transaction, error) {
	return _Evm.Contract.SetTokenList(&_Evm.TransactOpts, token, result)
}

// SetTokenList is a paid mutator transaction binding the contract method 0xcb03ffaa.
//
// Solidity: function setTokenList(address token, bool result) returns()
func (_Evm *EvmTransactorSession) SetTokenList(token common.Address, result bool) (*types.Transaction, error) {
	return _Evm.Contract.SetTokenList(&_Evm.TransactOpts, token, result)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Evm *EvmTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _Evm.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Evm *EvmSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _Evm.Contract.TransferOwnership(&_Evm.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Evm *EvmTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _Evm.Contract.TransferOwnership(&_Evm.TransactOpts, newOwner)
}

// Withdraw is a paid mutator transaction binding the contract method 0x0d98b57e.
//
// Solidity: function withdraw(address to, uint256 amount, uint256 orderId, uint256 fromChainId, address[] allSigners, bytes[] signatures) returns()
func (_Evm *EvmTransactor) Withdraw(opts *bind.TransactOpts, to common.Address, amount *big.Int, orderId *big.Int, fromChainId *big.Int, allSigners []common.Address, signatures [][]byte) (*types.Transaction, error) {
	return _Evm.contract.Transact(opts, "withdraw", to, amount, orderId, fromChainId, allSigners, signatures)
}

// Withdraw is a paid mutator transaction binding the contract method 0x0d98b57e.
//
// Solidity: function withdraw(address to, uint256 amount, uint256 orderId, uint256 fromChainId, address[] allSigners, bytes[] signatures) returns()
func (_Evm *EvmSession) Withdraw(to common.Address, amount *big.Int, orderId *big.Int, fromChainId *big.Int, allSigners []common.Address, signatures [][]byte) (*types.Transaction, error) {
	return _Evm.Contract.Withdraw(&_Evm.TransactOpts, to, amount, orderId, fromChainId, allSigners, signatures)
}

// Withdraw is a paid mutator transaction binding the contract method 0x0d98b57e.
//
// Solidity: function withdraw(address to, uint256 amount, uint256 orderId, uint256 fromChainId, address[] allSigners, bytes[] signatures) returns()
func (_Evm *EvmTransactorSession) Withdraw(to common.Address, amount *big.Int, orderId *big.Int, fromChainId *big.Int, allSigners []common.Address, signatures [][]byte) (*types.Transaction, error) {
	return _Evm.Contract.Withdraw(&_Evm.TransactOpts, to, amount, orderId, fromChainId, allSigners, signatures)
}

// WithdrawErc20 is a paid mutator transaction binding the contract method 0x1025e095.
//
// Solidity: function withdrawErc20(address to, uint256 amount, address token, uint256 orderId, uint256 fromChainId, address[] allSigners, bytes[] signatures) returns()
func (_Evm *EvmTransactor) WithdrawErc20(opts *bind.TransactOpts, to common.Address, amount *big.Int, token common.Address, orderId *big.Int, fromChainId *big.Int, allSigners []common.Address, signatures [][]byte) (*types.Transaction, error) {
	return _Evm.contract.Transact(opts, "withdrawErc20", to, amount, token, orderId, fromChainId, allSigners, signatures)
}

// WithdrawErc20 is a paid mutator transaction binding the contract method 0x1025e095.
//
// Solidity: function withdrawErc20(address to, uint256 amount, address token, uint256 orderId, uint256 fromChainId, address[] allSigners, bytes[] signatures) returns()
func (_Evm *EvmSession) WithdrawErc20(to common.Address, amount *big.Int, token common.Address, orderId *big.Int, fromChainId *big.Int, allSigners []common.Address, signatures [][]byte) (*types.Transaction, error) {
	return _Evm.Contract.WithdrawErc20(&_Evm.TransactOpts, to, amount, token, orderId, fromChainId, allSigners, signatures)
}

// WithdrawErc20 is a paid mutator transaction binding the contract method 0x1025e095.
//
// Solidity: function withdrawErc20(address to, uint256 amount, address token, uint256 orderId, uint256 fromChainId, address[] allSigners, bytes[] signatures) returns()
func (_Evm *EvmTransactorSession) WithdrawErc20(to common.Address, amount *big.Int, token common.Address, orderId *big.Int, fromChainId *big.Int, allSigners []common.Address, signatures [][]byte) (*types.Transaction, error) {
	return _Evm.Contract.WithdrawErc20(&_Evm.TransactOpts, to, amount, token, orderId, fromChainId, allSigners, signatures)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_Evm *EvmTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Evm.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_Evm *EvmSession) Receive() (*types.Transaction, error) {
	return _Evm.Contract.Receive(&_Evm.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_Evm *EvmTransactorSession) Receive() (*types.Transaction, error) {
	return _Evm.Contract.Receive(&_Evm.TransactOpts)
}

// EvmDepositIterator is returned from FilterDeposit and is used to iterate over the raw logs and unpacked data for Deposit events raised by the Evm contract.
type EvmDepositIterator struct {
	Event *EvmDeposit // Event containing the contract specifics and raw log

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
func (it *EvmDepositIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EvmDeposit)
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
		it.Event = new(EvmDeposit)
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
func (it *EvmDepositIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EvmDepositIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EvmDeposit represents a Deposit event raised by the Evm contract.
type EvmDeposit struct {
	From      common.Address
	Amount    *big.Int
	OrderId   *big.Int
	ChainId   *big.Int
	ToAddress string
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterDeposit is a free log retrieval operation binding the contract event 0x7e93f8be26fa1ac0d2690bbb8b57b3f13e751c3bdf3e76110413b95db2ca058c.
//
// Solidity: event Deposit(address from, uint256 amount, uint256 orderId, uint256 chainId, string toAddress)
func (_Evm *EvmFilterer) FilterDeposit(opts *bind.FilterOpts) (*EvmDepositIterator, error) {

	logs, sub, err := _Evm.contract.FilterLogs(opts, "Deposit")
	if err != nil {
		return nil, err
	}
	return &EvmDepositIterator{contract: _Evm.contract, event: "Deposit", logs: logs, sub: sub}, nil
}

// WatchDeposit is a free log subscription operation binding the contract event 0x7e93f8be26fa1ac0d2690bbb8b57b3f13e751c3bdf3e76110413b95db2ca058c.
//
// Solidity: event Deposit(address from, uint256 amount, uint256 orderId, uint256 chainId, string toAddress)
func (_Evm *EvmFilterer) WatchDeposit(opts *bind.WatchOpts, sink chan<- *EvmDeposit) (event.Subscription, error) {

	logs, sub, err := _Evm.contract.WatchLogs(opts, "Deposit")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EvmDeposit)
				if err := _Evm.contract.UnpackLog(event, "Deposit", log); err != nil {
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

// ParseDeposit is a log parse operation binding the contract event 0x7e93f8be26fa1ac0d2690bbb8b57b3f13e751c3bdf3e76110413b95db2ca058c.
//
// Solidity: event Deposit(address from, uint256 amount, uint256 orderId, uint256 chainId, string toAddress)
func (_Evm *EvmFilterer) ParseDeposit(log types.Log) (*EvmDeposit, error) {
	event := new(EvmDeposit)
	if err := _Evm.contract.UnpackLog(event, "Deposit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EvmDepositErc20Iterator is returned from FilterDepositErc20 and is used to iterate over the raw logs and unpacked data for DepositErc20 events raised by the Evm contract.
type EvmDepositErc20Iterator struct {
	Event *EvmDepositErc20 // Event containing the contract specifics and raw log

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
func (it *EvmDepositErc20Iterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EvmDepositErc20)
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
		it.Event = new(EvmDepositErc20)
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
func (it *EvmDepositErc20Iterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EvmDepositErc20Iterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EvmDepositErc20 represents a DepositErc20 event raised by the Evm contract.
type EvmDepositErc20 struct {
	From             common.Address
	Token            common.Address
	SpentAmount      *big.Int
	SwapReturnAmount *big.Int
	OrderId          *big.Int
	ChainId          *big.Int
	ToAddress        string
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterDepositErc20 is a free log retrieval operation binding the contract event 0x3c01cc6b274049845069d5eada50e21b52612108f8d56b7fcb5dd2b4c94a4840.
//
// Solidity: event DepositErc20(address from, address token, uint256 spentAmount, uint256 swapReturnAmount, uint256 orderId, uint256 chainId, string toAddress)
func (_Evm *EvmFilterer) FilterDepositErc20(opts *bind.FilterOpts) (*EvmDepositErc20Iterator, error) {

	logs, sub, err := _Evm.contract.FilterLogs(opts, "DepositErc20")
	if err != nil {
		return nil, err
	}
	return &EvmDepositErc20Iterator{contract: _Evm.contract, event: "DepositErc20", logs: logs, sub: sub}, nil
}

// WatchDepositErc20 is a free log subscription operation binding the contract event 0x3c01cc6b274049845069d5eada50e21b52612108f8d56b7fcb5dd2b4c94a4840.
//
// Solidity: event DepositErc20(address from, address token, uint256 spentAmount, uint256 swapReturnAmount, uint256 orderId, uint256 chainId, string toAddress)
func (_Evm *EvmFilterer) WatchDepositErc20(opts *bind.WatchOpts, sink chan<- *EvmDepositErc20) (event.Subscription, error) {

	logs, sub, err := _Evm.contract.WatchLogs(opts, "DepositErc20")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EvmDepositErc20)
				if err := _Evm.contract.UnpackLog(event, "DepositErc20", log); err != nil {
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

// ParseDepositErc20 is a log parse operation binding the contract event 0x3c01cc6b274049845069d5eada50e21b52612108f8d56b7fcb5dd2b4c94a4840.
//
// Solidity: event DepositErc20(address from, address token, uint256 spentAmount, uint256 swapReturnAmount, uint256 orderId, uint256 chainId, string toAddress)
func (_Evm *EvmFilterer) ParseDepositErc20(log types.Log) (*EvmDepositErc20, error) {
	event := new(EvmDepositErc20)
	if err := _Evm.contract.UnpackLog(event, "DepositErc20", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EvmFeeIterator is returned from FilterFee and is used to iterate over the raw logs and unpacked data for Fee events raised by the Evm contract.
type EvmFeeIterator struct {
	Event *EvmFee // Event containing the contract specifics and raw log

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
func (it *EvmFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EvmFee)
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
		it.Event = new(EvmFee)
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
func (it *EvmFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EvmFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EvmFee represents a Fee event raised by the Evm contract.
type EvmFee struct {
	Token   common.Address
	BaseAmt *big.Int
	Ratio   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterFee is a free log retrieval operation binding the contract event 0xc1e1261fb62788fd4036ae7b01d7139f3523dac26e0c98f808154bfa20289fb1.
//
// Solidity: event Fee(address token, uint256 baseAmt, uint256 ratio)
func (_Evm *EvmFilterer) FilterFee(opts *bind.FilterOpts) (*EvmFeeIterator, error) {

	logs, sub, err := _Evm.contract.FilterLogs(opts, "Fee")
	if err != nil {
		return nil, err
	}
	return &EvmFeeIterator{contract: _Evm.contract, event: "Fee", logs: logs, sub: sub}, nil
}

// WatchFee is a free log subscription operation binding the contract event 0xc1e1261fb62788fd4036ae7b01d7139f3523dac26e0c98f808154bfa20289fb1.
//
// Solidity: event Fee(address token, uint256 baseAmt, uint256 ratio)
func (_Evm *EvmFilterer) WatchFee(opts *bind.WatchOpts, sink chan<- *EvmFee) (event.Subscription, error) {

	logs, sub, err := _Evm.contract.WatchLogs(opts, "Fee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EvmFee)
				if err := _Evm.contract.UnpackLog(event, "Fee", log); err != nil {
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

// ParseFee is a log parse operation binding the contract event 0xc1e1261fb62788fd4036ae7b01d7139f3523dac26e0c98f808154bfa20289fb1.
//
// Solidity: event Fee(address token, uint256 baseAmt, uint256 ratio)
func (_Evm *EvmFilterer) ParseFee(log types.Log) (*EvmFee, error) {
	event := new(EvmFee)
	if err := _Evm.contract.UnpackLog(event, "Fee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EvmFeeReceiverIterator is returned from FilterFeeReceiver and is used to iterate over the raw logs and unpacked data for FeeReceiver events raised by the Evm contract.
type EvmFeeReceiverIterator struct {
	Event *EvmFeeReceiver // Event containing the contract specifics and raw log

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
func (it *EvmFeeReceiverIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EvmFeeReceiver)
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
		it.Event = new(EvmFeeReceiver)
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
func (it *EvmFeeReceiverIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EvmFeeReceiverIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EvmFeeReceiver represents a FeeReceiver event raised by the Evm contract.
type EvmFeeReceiver struct {
	Receiver common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterFeeReceiver is a free log retrieval operation binding the contract event 0xa1055bd7040d738abde0748bfce22e4027fc722e535b3f9b70fcd40e76a211ae.
//
// Solidity: event FeeReceiver(address receiver)
func (_Evm *EvmFilterer) FilterFeeReceiver(opts *bind.FilterOpts) (*EvmFeeReceiverIterator, error) {

	logs, sub, err := _Evm.contract.FilterLogs(opts, "FeeReceiver")
	if err != nil {
		return nil, err
	}
	return &EvmFeeReceiverIterator{contract: _Evm.contract, event: "FeeReceiver", logs: logs, sub: sub}, nil
}

// WatchFeeReceiver is a free log subscription operation binding the contract event 0xa1055bd7040d738abde0748bfce22e4027fc722e535b3f9b70fcd40e76a211ae.
//
// Solidity: event FeeReceiver(address receiver)
func (_Evm *EvmFilterer) WatchFeeReceiver(opts *bind.WatchOpts, sink chan<- *EvmFeeReceiver) (event.Subscription, error) {

	logs, sub, err := _Evm.contract.WatchLogs(opts, "FeeReceiver")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EvmFeeReceiver)
				if err := _Evm.contract.UnpackLog(event, "FeeReceiver", log); err != nil {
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

// ParseFeeReceiver is a log parse operation binding the contract event 0xa1055bd7040d738abde0748bfce22e4027fc722e535b3f9b70fcd40e76a211ae.
//
// Solidity: event FeeReceiver(address receiver)
func (_Evm *EvmFilterer) ParseFeeReceiver(log types.Log) (*EvmFeeReceiver, error) {
	event := new(EvmFeeReceiver)
	if err := _Evm.contract.UnpackLog(event, "FeeReceiver", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EvmOrderStatusIterator is returned from FilterOrderStatus and is used to iterate over the raw logs and unpacked data for OrderStatus events raised by the Evm contract.
type EvmOrderStatusIterator struct {
	Event *EvmOrderStatus // Event containing the contract specifics and raw log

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
func (it *EvmOrderStatusIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EvmOrderStatus)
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
		it.Event = new(EvmOrderStatus)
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
func (it *EvmOrderStatusIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EvmOrderStatusIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EvmOrderStatus represents a OrderStatus event raised by the Evm contract.
type EvmOrderStatus struct {
	OrderId *big.Int
	Status  uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterOrderStatus is a free log retrieval operation binding the contract event 0xfae63a3763801e93d00852497ed1aae7d517e2823f60c050ac625933e24acb2f.
//
// Solidity: event OrderStatus(uint256 orderId, uint8 status)
func (_Evm *EvmFilterer) FilterOrderStatus(opts *bind.FilterOpts) (*EvmOrderStatusIterator, error) {

	logs, sub, err := _Evm.contract.FilterLogs(opts, "OrderStatus")
	if err != nil {
		return nil, err
	}
	return &EvmOrderStatusIterator{contract: _Evm.contract, event: "OrderStatus", logs: logs, sub: sub}, nil
}

// WatchOrderStatus is a free log subscription operation binding the contract event 0xfae63a3763801e93d00852497ed1aae7d517e2823f60c050ac625933e24acb2f.
//
// Solidity: event OrderStatus(uint256 orderId, uint8 status)
func (_Evm *EvmFilterer) WatchOrderStatus(opts *bind.WatchOpts, sink chan<- *EvmOrderStatus) (event.Subscription, error) {

	logs, sub, err := _Evm.contract.WatchLogs(opts, "OrderStatus")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EvmOrderStatus)
				if err := _Evm.contract.UnpackLog(event, "OrderStatus", log); err != nil {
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

// ParseOrderStatus is a log parse operation binding the contract event 0xfae63a3763801e93d00852497ed1aae7d517e2823f60c050ac625933e24acb2f.
//
// Solidity: event OrderStatus(uint256 orderId, uint8 status)
func (_Evm *EvmFilterer) ParseOrderStatus(log types.Log) (*EvmOrderStatus, error) {
	event := new(EvmOrderStatus)
	if err := _Evm.contract.UnpackLog(event, "OrderStatus", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EvmOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the Evm contract.
type EvmOwnershipTransferredIterator struct {
	Event *EvmOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *EvmOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EvmOwnershipTransferred)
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
		it.Event = new(EvmOwnershipTransferred)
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
func (it *EvmOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EvmOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EvmOwnershipTransferred represents a OwnershipTransferred event raised by the Evm contract.
type EvmOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Evm *EvmFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*EvmOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Evm.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &EvmOwnershipTransferredIterator{contract: _Evm.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Evm *EvmFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *EvmOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Evm.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EvmOwnershipTransferred)
				if err := _Evm.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Evm *EvmFilterer) ParseOwnershipTransferred(log types.Log) (*EvmOwnershipTransferred, error) {
	event := new(EvmOwnershipTransferred)
	if err := _Evm.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EvmRefundIterator is returned from FilterRefund and is used to iterate over the raw logs and unpacked data for Refund events raised by the Evm contract.
type EvmRefundIterator struct {
	Event *EvmRefund // Event containing the contract specifics and raw log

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
func (it *EvmRefundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EvmRefund)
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
		it.Event = new(EvmRefund)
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
func (it *EvmRefundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EvmRefundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EvmRefund represents a Refund event raised by the Evm contract.
type EvmRefund struct {
	OrderId *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRefund is a free log retrieval operation binding the contract event 0x2e1897b0591d764356194f7a795238a87c1987c7a877568e50d829d547c92b97.
//
// Solidity: event Refund(uint256 orderId)
func (_Evm *EvmFilterer) FilterRefund(opts *bind.FilterOpts) (*EvmRefundIterator, error) {

	logs, sub, err := _Evm.contract.FilterLogs(opts, "Refund")
	if err != nil {
		return nil, err
	}
	return &EvmRefundIterator{contract: _Evm.contract, event: "Refund", logs: logs, sub: sub}, nil
}

// WatchRefund is a free log subscription operation binding the contract event 0x2e1897b0591d764356194f7a795238a87c1987c7a877568e50d829d547c92b97.
//
// Solidity: event Refund(uint256 orderId)
func (_Evm *EvmFilterer) WatchRefund(opts *bind.WatchOpts, sink chan<- *EvmRefund) (event.Subscription, error) {

	logs, sub, err := _Evm.contract.WatchLogs(opts, "Refund")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EvmRefund)
				if err := _Evm.contract.UnpackLog(event, "Refund", log); err != nil {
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

// ParseRefund is a log parse operation binding the contract event 0x2e1897b0591d764356194f7a795238a87c1987c7a877568e50d829d547c92b97.
//
// Solidity: event Refund(uint256 orderId)
func (_Evm *EvmFilterer) ParseRefund(log types.Log) (*EvmRefund, error) {
	event := new(EvmRefund)
	if err := _Evm.contract.UnpackLog(event, "Refund", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EvmTokenListIterator is returned from FilterTokenList and is used to iterate over the raw logs and unpacked data for TokenList events raised by the Evm contract.
type EvmTokenListIterator struct {
	Event *EvmTokenList // Event containing the contract specifics and raw log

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
func (it *EvmTokenListIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EvmTokenList)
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
		it.Event = new(EvmTokenList)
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
func (it *EvmTokenListIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EvmTokenListIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EvmTokenList represents a TokenList event raised by the Evm contract.
type EvmTokenList struct {
	Token  common.Address
	Result bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTokenList is a free log retrieval operation binding the contract event 0x1df4a341c7deea56b4a1dfbfae1b548ede1f944337e1a024cff8fbc529b48b63.
//
// Solidity: event TokenList(address token, bool result)
func (_Evm *EvmFilterer) FilterTokenList(opts *bind.FilterOpts) (*EvmTokenListIterator, error) {

	logs, sub, err := _Evm.contract.FilterLogs(opts, "TokenList")
	if err != nil {
		return nil, err
	}
	return &EvmTokenListIterator{contract: _Evm.contract, event: "TokenList", logs: logs, sub: sub}, nil
}

// WatchTokenList is a free log subscription operation binding the contract event 0x1df4a341c7deea56b4a1dfbfae1b548ede1f944337e1a024cff8fbc529b48b63.
//
// Solidity: event TokenList(address token, bool result)
func (_Evm *EvmFilterer) WatchTokenList(opts *bind.WatchOpts, sink chan<- *EvmTokenList) (event.Subscription, error) {

	logs, sub, err := _Evm.contract.WatchLogs(opts, "TokenList")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EvmTokenList)
				if err := _Evm.contract.UnpackLog(event, "TokenList", log); err != nil {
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

// ParseTokenList is a log parse operation binding the contract event 0x1df4a341c7deea56b4a1dfbfae1b548ede1f944337e1a024cff8fbc529b48b63.
//
// Solidity: event TokenList(address token, bool result)
func (_Evm *EvmFilterer) ParseTokenList(log types.Log) (*EvmTokenList, error) {
	event := new(EvmTokenList)
	if err := _Evm.contract.UnpackLog(event, "TokenList", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EvmWithdrawIterator is returned from FilterWithdraw and is used to iterate over the raw logs and unpacked data for Withdraw events raised by the Evm contract.
type EvmWithdrawIterator struct {
	Event *EvmWithdraw // Event containing the contract specifics and raw log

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
func (it *EvmWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EvmWithdraw)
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
		it.Event = new(EvmWithdraw)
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
func (it *EvmWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EvmWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EvmWithdraw represents a Withdraw event raised by the Evm contract.
type EvmWithdraw struct {
	OrderId    *big.Int
	To         common.Address
	Amount     *big.Int
	RealAmount *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterWithdraw is a free log retrieval operation binding the contract event 0xb0ecf14e184effded5473bba77dcfab32b094b77ac1fbb36beec2aef55587970.
//
// Solidity: event Withdraw(uint256 orderId, address to, uint256 amount, uint256 realAmount)
func (_Evm *EvmFilterer) FilterWithdraw(opts *bind.FilterOpts) (*EvmWithdrawIterator, error) {

	logs, sub, err := _Evm.contract.FilterLogs(opts, "Withdraw")
	if err != nil {
		return nil, err
	}
	return &EvmWithdrawIterator{contract: _Evm.contract, event: "Withdraw", logs: logs, sub: sub}, nil
}

// WatchWithdraw is a free log subscription operation binding the contract event 0xb0ecf14e184effded5473bba77dcfab32b094b77ac1fbb36beec2aef55587970.
//
// Solidity: event Withdraw(uint256 orderId, address to, uint256 amount, uint256 realAmount)
func (_Evm *EvmFilterer) WatchWithdraw(opts *bind.WatchOpts, sink chan<- *EvmWithdraw) (event.Subscription, error) {

	logs, sub, err := _Evm.contract.WatchLogs(opts, "Withdraw")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EvmWithdraw)
				if err := _Evm.contract.UnpackLog(event, "Withdraw", log); err != nil {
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

// ParseWithdraw is a log parse operation binding the contract event 0xb0ecf14e184effded5473bba77dcfab32b094b77ac1fbb36beec2aef55587970.
//
// Solidity: event Withdraw(uint256 orderId, address to, uint256 amount, uint256 realAmount)
func (_Evm *EvmFilterer) ParseWithdraw(log types.Log) (*EvmWithdraw, error) {
	event := new(EvmWithdraw)
	if err := _Evm.contract.UnpackLog(event, "Withdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EvmWithdrawERC20Iterator is returned from FilterWithdrawERC20 and is used to iterate over the raw logs and unpacked data for WithdrawERC20 events raised by the Evm contract.
type EvmWithdrawERC20Iterator struct {
	Event *EvmWithdrawERC20 // Event containing the contract specifics and raw log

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
func (it *EvmWithdrawERC20Iterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EvmWithdrawERC20)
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
		it.Event = new(EvmWithdrawERC20)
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
func (it *EvmWithdrawERC20Iterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EvmWithdrawERC20Iterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EvmWithdrawERC20 represents a WithdrawERC20 event raised by the Evm contract.
type EvmWithdrawERC20 struct {
	OrderId    *big.Int
	Token      common.Address
	To         common.Address
	Amount     *big.Int
	RealAmount *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterWithdrawERC20 is a free log retrieval operation binding the contract event 0x5bdb58b9b26de90ff3e261c8c5e71fe6b8e8f6e76bbb765f81975ee069bef628.
//
// Solidity: event WithdrawERC20(uint256 orderId, address token, address to, uint256 amount, uint256 realAmount)
func (_Evm *EvmFilterer) FilterWithdrawERC20(opts *bind.FilterOpts) (*EvmWithdrawERC20Iterator, error) {

	logs, sub, err := _Evm.contract.FilterLogs(opts, "WithdrawERC20")
	if err != nil {
		return nil, err
	}
	return &EvmWithdrawERC20Iterator{contract: _Evm.contract, event: "WithdrawERC20", logs: logs, sub: sub}, nil
}

// WatchWithdrawERC20 is a free log subscription operation binding the contract event 0x5bdb58b9b26de90ff3e261c8c5e71fe6b8e8f6e76bbb765f81975ee069bef628.
//
// Solidity: event WithdrawERC20(uint256 orderId, address token, address to, uint256 amount, uint256 realAmount)
func (_Evm *EvmFilterer) WatchWithdrawERC20(opts *bind.WatchOpts, sink chan<- *EvmWithdrawERC20) (event.Subscription, error) {

	logs, sub, err := _Evm.contract.WatchLogs(opts, "WithdrawERC20")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EvmWithdrawERC20)
				if err := _Evm.contract.UnpackLog(event, "WithdrawERC20", log); err != nil {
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

// ParseWithdrawERC20 is a log parse operation binding the contract event 0x5bdb58b9b26de90ff3e261c8c5e71fe6b8e8f6e76bbb765f81975ee069bef628.
//
// Solidity: event WithdrawERC20(uint256 orderId, address token, address to, uint256 amount, uint256 realAmount)
func (_Evm *EvmFilterer) ParseWithdrawERC20(log types.Log) (*EvmWithdrawERC20, error) {
	event := new(EvmWithdrawERC20)
	if err := _Evm.contract.UnpackLog(event, "WithdrawERC20", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
