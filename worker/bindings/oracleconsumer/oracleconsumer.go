// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package oracleconsumer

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

// OracleconsumerMetaData contains all meta data concerning the Oracleconsumer contract.
var OracleconsumerMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"addSubmitter\",\"inputs\":[{\"name\":\"submitter\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getHistoryLength\",\"inputs\":[{\"name\":\"pair\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getLatestPrice\",\"inputs\":[{\"name\":\"pair\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"int256\",\"internalType\":\"int256\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"latestPrices\",\"inputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"price\",\"type\":\"int256\",\"internalType\":\"int256\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"submitter\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"priceHistory\",\"inputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"price\",\"type\":\"int256\",\"internalType\":\"int256\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"submitter\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"removeSubmitter\",\"inputs\":[{\"name\":\"submitter\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"submitPrice\",\"inputs\":[{\"name\":\"pair\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"price\",\"type\":\"int256\",\"internalType\":\"int256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"submitters\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"PriceSubmitted\",\"inputs\":[{\"name\":\"pair\",\"type\":\"string\",\"indexed\":true,\"internalType\":\"string\"},{\"name\":\"price\",\"type\":\"int256\",\"indexed\":false,\"internalType\":\"int256\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"submitter\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SubmitterAdded\",\"inputs\":[{\"name\":\"submitter\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SubmitterRemoved\",\"inputs\":[{\"name\":\"submitter\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"EmptyPair\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidPrice\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotAuthorisedSubmitter\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotOwner\",\"inputs\":[]}]",
}

// OracleconsumerABI is the input ABI used to generate the binding from.
// Deprecated: Use OracleconsumerMetaData.ABI instead.
var OracleconsumerABI = OracleconsumerMetaData.ABI

// Oracleconsumer is an auto generated Go binding around an Ethereum contract.
type Oracleconsumer struct {
	OracleconsumerCaller     // Read-only binding to the contract
	OracleconsumerTransactor // Write-only binding to the contract
	OracleconsumerFilterer   // Log filterer for contract events
}

// OracleconsumerCaller is an auto generated read-only Go binding around an Ethereum contract.
type OracleconsumerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OracleconsumerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type OracleconsumerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OracleconsumerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type OracleconsumerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OracleconsumerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type OracleconsumerSession struct {
	Contract     *Oracleconsumer   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// OracleconsumerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type OracleconsumerCallerSession struct {
	Contract *OracleconsumerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// OracleconsumerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type OracleconsumerTransactorSession struct {
	Contract     *OracleconsumerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// OracleconsumerRaw is an auto generated low-level Go binding around an Ethereum contract.
type OracleconsumerRaw struct {
	Contract *Oracleconsumer // Generic contract binding to access the raw methods on
}

// OracleconsumerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type OracleconsumerCallerRaw struct {
	Contract *OracleconsumerCaller // Generic read-only contract binding to access the raw methods on
}

// OracleconsumerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type OracleconsumerTransactorRaw struct {
	Contract *OracleconsumerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewOracleconsumer creates a new instance of Oracleconsumer, bound to a specific deployed contract.
func NewOracleconsumer(address common.Address, backend bind.ContractBackend) (*Oracleconsumer, error) {
	contract, err := bindOracleconsumer(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Oracleconsumer{OracleconsumerCaller: OracleconsumerCaller{contract: contract}, OracleconsumerTransactor: OracleconsumerTransactor{contract: contract}, OracleconsumerFilterer: OracleconsumerFilterer{contract: contract}}, nil
}

// NewOracleconsumerCaller creates a new read-only instance of Oracleconsumer, bound to a specific deployed contract.
func NewOracleconsumerCaller(address common.Address, caller bind.ContractCaller) (*OracleconsumerCaller, error) {
	contract, err := bindOracleconsumer(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &OracleconsumerCaller{contract: contract}, nil
}

// NewOracleconsumerTransactor creates a new write-only instance of Oracleconsumer, bound to a specific deployed contract.
func NewOracleconsumerTransactor(address common.Address, transactor bind.ContractTransactor) (*OracleconsumerTransactor, error) {
	contract, err := bindOracleconsumer(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &OracleconsumerTransactor{contract: contract}, nil
}

// NewOracleconsumerFilterer creates a new log filterer instance of Oracleconsumer, bound to a specific deployed contract.
func NewOracleconsumerFilterer(address common.Address, filterer bind.ContractFilterer) (*OracleconsumerFilterer, error) {
	contract, err := bindOracleconsumer(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &OracleconsumerFilterer{contract: contract}, nil
}

// bindOracleconsumer binds a generic wrapper to an already deployed contract.
func bindOracleconsumer(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := OracleconsumerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Oracleconsumer *OracleconsumerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Oracleconsumer.Contract.OracleconsumerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Oracleconsumer *OracleconsumerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Oracleconsumer.Contract.OracleconsumerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Oracleconsumer *OracleconsumerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Oracleconsumer.Contract.OracleconsumerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Oracleconsumer *OracleconsumerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Oracleconsumer.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Oracleconsumer *OracleconsumerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Oracleconsumer.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Oracleconsumer *OracleconsumerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Oracleconsumer.Contract.contract.Transact(opts, method, params...)
}

// GetHistoryLength is a free data retrieval call binding the contract method 0xe662efeb.
//
// Solidity: function getHistoryLength(string pair) view returns(uint256)
func (_Oracleconsumer *OracleconsumerCaller) GetHistoryLength(opts *bind.CallOpts, pair string) (*big.Int, error) {
	var out []interface{}
	err := _Oracleconsumer.contract.Call(opts, &out, "getHistoryLength", pair)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetHistoryLength is a free data retrieval call binding the contract method 0xe662efeb.
//
// Solidity: function getHistoryLength(string pair) view returns(uint256)
func (_Oracleconsumer *OracleconsumerSession) GetHistoryLength(pair string) (*big.Int, error) {
	return _Oracleconsumer.Contract.GetHistoryLength(&_Oracleconsumer.CallOpts, pair)
}

// GetHistoryLength is a free data retrieval call binding the contract method 0xe662efeb.
//
// Solidity: function getHistoryLength(string pair) view returns(uint256)
func (_Oracleconsumer *OracleconsumerCallerSession) GetHistoryLength(pair string) (*big.Int, error) {
	return _Oracleconsumer.Contract.GetHistoryLength(&_Oracleconsumer.CallOpts, pair)
}

// GetLatestPrice is a free data retrieval call binding the contract method 0xf66a1b71.
//
// Solidity: function getLatestPrice(string pair) view returns(int256, uint256)
func (_Oracleconsumer *OracleconsumerCaller) GetLatestPrice(opts *bind.CallOpts, pair string) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _Oracleconsumer.contract.Call(opts, &out, "getLatestPrice", pair)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// GetLatestPrice is a free data retrieval call binding the contract method 0xf66a1b71.
//
// Solidity: function getLatestPrice(string pair) view returns(int256, uint256)
func (_Oracleconsumer *OracleconsumerSession) GetLatestPrice(pair string) (*big.Int, *big.Int, error) {
	return _Oracleconsumer.Contract.GetLatestPrice(&_Oracleconsumer.CallOpts, pair)
}

// GetLatestPrice is a free data retrieval call binding the contract method 0xf66a1b71.
//
// Solidity: function getLatestPrice(string pair) view returns(int256, uint256)
func (_Oracleconsumer *OracleconsumerCallerSession) GetLatestPrice(pair string) (*big.Int, *big.Int, error) {
	return _Oracleconsumer.Contract.GetLatestPrice(&_Oracleconsumer.CallOpts, pair)
}

// LatestPrices is a free data retrieval call binding the contract method 0x7043c70e.
//
// Solidity: function latestPrices(string ) view returns(int256 price, uint256 timestamp, address submitter)
func (_Oracleconsumer *OracleconsumerCaller) LatestPrices(opts *bind.CallOpts, arg0 string) (struct {
	Price     *big.Int
	Timestamp *big.Int
	Submitter common.Address
}, error) {
	var out []interface{}
	err := _Oracleconsumer.contract.Call(opts, &out, "latestPrices", arg0)

	outstruct := new(struct {
		Price     *big.Int
		Timestamp *big.Int
		Submitter common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Price = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Timestamp = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Submitter = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// LatestPrices is a free data retrieval call binding the contract method 0x7043c70e.
//
// Solidity: function latestPrices(string ) view returns(int256 price, uint256 timestamp, address submitter)
func (_Oracleconsumer *OracleconsumerSession) LatestPrices(arg0 string) (struct {
	Price     *big.Int
	Timestamp *big.Int
	Submitter common.Address
}, error) {
	return _Oracleconsumer.Contract.LatestPrices(&_Oracleconsumer.CallOpts, arg0)
}

// LatestPrices is a free data retrieval call binding the contract method 0x7043c70e.
//
// Solidity: function latestPrices(string ) view returns(int256 price, uint256 timestamp, address submitter)
func (_Oracleconsumer *OracleconsumerCallerSession) LatestPrices(arg0 string) (struct {
	Price     *big.Int
	Timestamp *big.Int
	Submitter common.Address
}, error) {
	return _Oracleconsumer.Contract.LatestPrices(&_Oracleconsumer.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Oracleconsumer *OracleconsumerCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Oracleconsumer.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Oracleconsumer *OracleconsumerSession) Owner() (common.Address, error) {
	return _Oracleconsumer.Contract.Owner(&_Oracleconsumer.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Oracleconsumer *OracleconsumerCallerSession) Owner() (common.Address, error) {
	return _Oracleconsumer.Contract.Owner(&_Oracleconsumer.CallOpts)
}

// PriceHistory is a free data retrieval call binding the contract method 0xa8c608c8.
//
// Solidity: function priceHistory(string , uint256 ) view returns(int256 price, uint256 timestamp, address submitter)
func (_Oracleconsumer *OracleconsumerCaller) PriceHistory(opts *bind.CallOpts, arg0 string, arg1 *big.Int) (struct {
	Price     *big.Int
	Timestamp *big.Int
	Submitter common.Address
}, error) {
	var out []interface{}
	err := _Oracleconsumer.contract.Call(opts, &out, "priceHistory", arg0, arg1)

	outstruct := new(struct {
		Price     *big.Int
		Timestamp *big.Int
		Submitter common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Price = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Timestamp = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Submitter = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// PriceHistory is a free data retrieval call binding the contract method 0xa8c608c8.
//
// Solidity: function priceHistory(string , uint256 ) view returns(int256 price, uint256 timestamp, address submitter)
func (_Oracleconsumer *OracleconsumerSession) PriceHistory(arg0 string, arg1 *big.Int) (struct {
	Price     *big.Int
	Timestamp *big.Int
	Submitter common.Address
}, error) {
	return _Oracleconsumer.Contract.PriceHistory(&_Oracleconsumer.CallOpts, arg0, arg1)
}

// PriceHistory is a free data retrieval call binding the contract method 0xa8c608c8.
//
// Solidity: function priceHistory(string , uint256 ) view returns(int256 price, uint256 timestamp, address submitter)
func (_Oracleconsumer *OracleconsumerCallerSession) PriceHistory(arg0 string, arg1 *big.Int) (struct {
	Price     *big.Int
	Timestamp *big.Int
	Submitter common.Address
}, error) {
	return _Oracleconsumer.Contract.PriceHistory(&_Oracleconsumer.CallOpts, arg0, arg1)
}

// Submitters is a free data retrieval call binding the contract method 0x06560435.
//
// Solidity: function submitters(address ) view returns(bool)
func (_Oracleconsumer *OracleconsumerCaller) Submitters(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _Oracleconsumer.contract.Call(opts, &out, "submitters", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Submitters is a free data retrieval call binding the contract method 0x06560435.
//
// Solidity: function submitters(address ) view returns(bool)
func (_Oracleconsumer *OracleconsumerSession) Submitters(arg0 common.Address) (bool, error) {
	return _Oracleconsumer.Contract.Submitters(&_Oracleconsumer.CallOpts, arg0)
}

// Submitters is a free data retrieval call binding the contract method 0x06560435.
//
// Solidity: function submitters(address ) view returns(bool)
func (_Oracleconsumer *OracleconsumerCallerSession) Submitters(arg0 common.Address) (bool, error) {
	return _Oracleconsumer.Contract.Submitters(&_Oracleconsumer.CallOpts, arg0)
}

// AddSubmitter is a paid mutator transaction binding the contract method 0x072900f9.
//
// Solidity: function addSubmitter(address submitter) returns()
func (_Oracleconsumer *OracleconsumerTransactor) AddSubmitter(opts *bind.TransactOpts, submitter common.Address) (*types.Transaction, error) {
	return _Oracleconsumer.contract.Transact(opts, "addSubmitter", submitter)
}

// AddSubmitter is a paid mutator transaction binding the contract method 0x072900f9.
//
// Solidity: function addSubmitter(address submitter) returns()
func (_Oracleconsumer *OracleconsumerSession) AddSubmitter(submitter common.Address) (*types.Transaction, error) {
	return _Oracleconsumer.Contract.AddSubmitter(&_Oracleconsumer.TransactOpts, submitter)
}

// AddSubmitter is a paid mutator transaction binding the contract method 0x072900f9.
//
// Solidity: function addSubmitter(address submitter) returns()
func (_Oracleconsumer *OracleconsumerTransactorSession) AddSubmitter(submitter common.Address) (*types.Transaction, error) {
	return _Oracleconsumer.Contract.AddSubmitter(&_Oracleconsumer.TransactOpts, submitter)
}

// RemoveSubmitter is a paid mutator transaction binding the contract method 0xc36f41e2.
//
// Solidity: function removeSubmitter(address submitter) returns()
func (_Oracleconsumer *OracleconsumerTransactor) RemoveSubmitter(opts *bind.TransactOpts, submitter common.Address) (*types.Transaction, error) {
	return _Oracleconsumer.contract.Transact(opts, "removeSubmitter", submitter)
}

// RemoveSubmitter is a paid mutator transaction binding the contract method 0xc36f41e2.
//
// Solidity: function removeSubmitter(address submitter) returns()
func (_Oracleconsumer *OracleconsumerSession) RemoveSubmitter(submitter common.Address) (*types.Transaction, error) {
	return _Oracleconsumer.Contract.RemoveSubmitter(&_Oracleconsumer.TransactOpts, submitter)
}

// RemoveSubmitter is a paid mutator transaction binding the contract method 0xc36f41e2.
//
// Solidity: function removeSubmitter(address submitter) returns()
func (_Oracleconsumer *OracleconsumerTransactorSession) RemoveSubmitter(submitter common.Address) (*types.Transaction, error) {
	return _Oracleconsumer.Contract.RemoveSubmitter(&_Oracleconsumer.TransactOpts, submitter)
}

// SubmitPrice is a paid mutator transaction binding the contract method 0x95316ed6.
//
// Solidity: function submitPrice(string pair, int256 price) returns()
func (_Oracleconsumer *OracleconsumerTransactor) SubmitPrice(opts *bind.TransactOpts, pair string, price *big.Int) (*types.Transaction, error) {
	return _Oracleconsumer.contract.Transact(opts, "submitPrice", pair, price)
}

// SubmitPrice is a paid mutator transaction binding the contract method 0x95316ed6.
//
// Solidity: function submitPrice(string pair, int256 price) returns()
func (_Oracleconsumer *OracleconsumerSession) SubmitPrice(pair string, price *big.Int) (*types.Transaction, error) {
	return _Oracleconsumer.Contract.SubmitPrice(&_Oracleconsumer.TransactOpts, pair, price)
}

// SubmitPrice is a paid mutator transaction binding the contract method 0x95316ed6.
//
// Solidity: function submitPrice(string pair, int256 price) returns()
func (_Oracleconsumer *OracleconsumerTransactorSession) SubmitPrice(pair string, price *big.Int) (*types.Transaction, error) {
	return _Oracleconsumer.Contract.SubmitPrice(&_Oracleconsumer.TransactOpts, pair, price)
}

// OracleconsumerPriceSubmittedIterator is returned from FilterPriceSubmitted and is used to iterate over the raw logs and unpacked data for PriceSubmitted events raised by the Oracleconsumer contract.
type OracleconsumerPriceSubmittedIterator struct {
	Event *OracleconsumerPriceSubmitted // Event containing the contract specifics and raw log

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
func (it *OracleconsumerPriceSubmittedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OracleconsumerPriceSubmitted)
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
		it.Event = new(OracleconsumerPriceSubmitted)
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
func (it *OracleconsumerPriceSubmittedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OracleconsumerPriceSubmittedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OracleconsumerPriceSubmitted represents a PriceSubmitted event raised by the Oracleconsumer contract.
type OracleconsumerPriceSubmitted struct {
	Pair      common.Hash
	Price     *big.Int
	Timestamp *big.Int
	Submitter common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterPriceSubmitted is a free log retrieval operation binding the contract event 0xf7c154a9aaa42edfde55542ee1732563a130bad00c142426902340112fb139ef.
//
// Solidity: event PriceSubmitted(string indexed pair, int256 price, uint256 timestamp, address indexed submitter)
func (_Oracleconsumer *OracleconsumerFilterer) FilterPriceSubmitted(opts *bind.FilterOpts, pair []string, submitter []common.Address) (*OracleconsumerPriceSubmittedIterator, error) {

	var pairRule []interface{}
	for _, pairItem := range pair {
		pairRule = append(pairRule, pairItem)
	}

	var submitterRule []interface{}
	for _, submitterItem := range submitter {
		submitterRule = append(submitterRule, submitterItem)
	}

	logs, sub, err := _Oracleconsumer.contract.FilterLogs(opts, "PriceSubmitted", pairRule, submitterRule)
	if err != nil {
		return nil, err
	}
	return &OracleconsumerPriceSubmittedIterator{contract: _Oracleconsumer.contract, event: "PriceSubmitted", logs: logs, sub: sub}, nil
}

// WatchPriceSubmitted is a free log subscription operation binding the contract event 0xf7c154a9aaa42edfde55542ee1732563a130bad00c142426902340112fb139ef.
//
// Solidity: event PriceSubmitted(string indexed pair, int256 price, uint256 timestamp, address indexed submitter)
func (_Oracleconsumer *OracleconsumerFilterer) WatchPriceSubmitted(opts *bind.WatchOpts, sink chan<- *OracleconsumerPriceSubmitted, pair []string, submitter []common.Address) (event.Subscription, error) {

	var pairRule []interface{}
	for _, pairItem := range pair {
		pairRule = append(pairRule, pairItem)
	}

	var submitterRule []interface{}
	for _, submitterItem := range submitter {
		submitterRule = append(submitterRule, submitterItem)
	}

	logs, sub, err := _Oracleconsumer.contract.WatchLogs(opts, "PriceSubmitted", pairRule, submitterRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OracleconsumerPriceSubmitted)
				if err := _Oracleconsumer.contract.UnpackLog(event, "PriceSubmitted", log); err != nil {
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

// ParsePriceSubmitted is a log parse operation binding the contract event 0xf7c154a9aaa42edfde55542ee1732563a130bad00c142426902340112fb139ef.
//
// Solidity: event PriceSubmitted(string indexed pair, int256 price, uint256 timestamp, address indexed submitter)
func (_Oracleconsumer *OracleconsumerFilterer) ParsePriceSubmitted(log types.Log) (*OracleconsumerPriceSubmitted, error) {
	event := new(OracleconsumerPriceSubmitted)
	if err := _Oracleconsumer.contract.UnpackLog(event, "PriceSubmitted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OracleconsumerSubmitterAddedIterator is returned from FilterSubmitterAdded and is used to iterate over the raw logs and unpacked data for SubmitterAdded events raised by the Oracleconsumer contract.
type OracleconsumerSubmitterAddedIterator struct {
	Event *OracleconsumerSubmitterAdded // Event containing the contract specifics and raw log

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
func (it *OracleconsumerSubmitterAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OracleconsumerSubmitterAdded)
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
		it.Event = new(OracleconsumerSubmitterAdded)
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
func (it *OracleconsumerSubmitterAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OracleconsumerSubmitterAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OracleconsumerSubmitterAdded represents a SubmitterAdded event raised by the Oracleconsumer contract.
type OracleconsumerSubmitterAdded struct {
	Submitter common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSubmitterAdded is a free log retrieval operation binding the contract event 0xb079bc2cbde1f186e0b351d4a87c4597e3ed098f571548617449e73506428d8b.
//
// Solidity: event SubmitterAdded(address indexed submitter)
func (_Oracleconsumer *OracleconsumerFilterer) FilterSubmitterAdded(opts *bind.FilterOpts, submitter []common.Address) (*OracleconsumerSubmitterAddedIterator, error) {

	var submitterRule []interface{}
	for _, submitterItem := range submitter {
		submitterRule = append(submitterRule, submitterItem)
	}

	logs, sub, err := _Oracleconsumer.contract.FilterLogs(opts, "SubmitterAdded", submitterRule)
	if err != nil {
		return nil, err
	}
	return &OracleconsumerSubmitterAddedIterator{contract: _Oracleconsumer.contract, event: "SubmitterAdded", logs: logs, sub: sub}, nil
}

// WatchSubmitterAdded is a free log subscription operation binding the contract event 0xb079bc2cbde1f186e0b351d4a87c4597e3ed098f571548617449e73506428d8b.
//
// Solidity: event SubmitterAdded(address indexed submitter)
func (_Oracleconsumer *OracleconsumerFilterer) WatchSubmitterAdded(opts *bind.WatchOpts, sink chan<- *OracleconsumerSubmitterAdded, submitter []common.Address) (event.Subscription, error) {

	var submitterRule []interface{}
	for _, submitterItem := range submitter {
		submitterRule = append(submitterRule, submitterItem)
	}

	logs, sub, err := _Oracleconsumer.contract.WatchLogs(opts, "SubmitterAdded", submitterRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OracleconsumerSubmitterAdded)
				if err := _Oracleconsumer.contract.UnpackLog(event, "SubmitterAdded", log); err != nil {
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

// ParseSubmitterAdded is a log parse operation binding the contract event 0xb079bc2cbde1f186e0b351d4a87c4597e3ed098f571548617449e73506428d8b.
//
// Solidity: event SubmitterAdded(address indexed submitter)
func (_Oracleconsumer *OracleconsumerFilterer) ParseSubmitterAdded(log types.Log) (*OracleconsumerSubmitterAdded, error) {
	event := new(OracleconsumerSubmitterAdded)
	if err := _Oracleconsumer.contract.UnpackLog(event, "SubmitterAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OracleconsumerSubmitterRemovedIterator is returned from FilterSubmitterRemoved and is used to iterate over the raw logs and unpacked data for SubmitterRemoved events raised by the Oracleconsumer contract.
type OracleconsumerSubmitterRemovedIterator struct {
	Event *OracleconsumerSubmitterRemoved // Event containing the contract specifics and raw log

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
func (it *OracleconsumerSubmitterRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OracleconsumerSubmitterRemoved)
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
		it.Event = new(OracleconsumerSubmitterRemoved)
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
func (it *OracleconsumerSubmitterRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OracleconsumerSubmitterRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OracleconsumerSubmitterRemoved represents a SubmitterRemoved event raised by the Oracleconsumer contract.
type OracleconsumerSubmitterRemoved struct {
	Submitter common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSubmitterRemoved is a free log retrieval operation binding the contract event 0xf84a004e1673d2f349a7c93c72b3794b8eba6d2f9338044d8c8cd260e51a57a1.
//
// Solidity: event SubmitterRemoved(address indexed submitter)
func (_Oracleconsumer *OracleconsumerFilterer) FilterSubmitterRemoved(opts *bind.FilterOpts, submitter []common.Address) (*OracleconsumerSubmitterRemovedIterator, error) {

	var submitterRule []interface{}
	for _, submitterItem := range submitter {
		submitterRule = append(submitterRule, submitterItem)
	}

	logs, sub, err := _Oracleconsumer.contract.FilterLogs(opts, "SubmitterRemoved", submitterRule)
	if err != nil {
		return nil, err
	}
	return &OracleconsumerSubmitterRemovedIterator{contract: _Oracleconsumer.contract, event: "SubmitterRemoved", logs: logs, sub: sub}, nil
}

// WatchSubmitterRemoved is a free log subscription operation binding the contract event 0xf84a004e1673d2f349a7c93c72b3794b8eba6d2f9338044d8c8cd260e51a57a1.
//
// Solidity: event SubmitterRemoved(address indexed submitter)
func (_Oracleconsumer *OracleconsumerFilterer) WatchSubmitterRemoved(opts *bind.WatchOpts, sink chan<- *OracleconsumerSubmitterRemoved, submitter []common.Address) (event.Subscription, error) {

	var submitterRule []interface{}
	for _, submitterItem := range submitter {
		submitterRule = append(submitterRule, submitterItem)
	}

	logs, sub, err := _Oracleconsumer.contract.WatchLogs(opts, "SubmitterRemoved", submitterRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OracleconsumerSubmitterRemoved)
				if err := _Oracleconsumer.contract.UnpackLog(event, "SubmitterRemoved", log); err != nil {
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

// ParseSubmitterRemoved is a log parse operation binding the contract event 0xf84a004e1673d2f349a7c93c72b3794b8eba6d2f9338044d8c8cd260e51a57a1.
//
// Solidity: event SubmitterRemoved(address indexed submitter)
func (_Oracleconsumer *OracleconsumerFilterer) ParseSubmitterRemoved(log types.Log) (*OracleconsumerSubmitterRemoved, error) {
	event := new(OracleconsumerSubmitterRemoved)
	if err := _Oracleconsumer.contract.UnpackLog(event, "SubmitterRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
