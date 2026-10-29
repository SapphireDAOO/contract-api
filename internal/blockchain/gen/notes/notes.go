// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package notes

import (
	"bytes"
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = bytes.Equal
	_ = errors.New
	_ = big.NewInt
	_ = common.Big1
	_ = types.BloomLookup
	_ = abi.ConvertType
)

// INotesPublicKey is an auto generated low-level Go binding around an user-defined struct.
type INotesPublicKey struct {
	Key     []byte
	Version uint8
}

// NotesMetaData contains all meta data concerning the Notes contract.
var NotesMetaData = bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"_paymentProcessorStorageAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"ALLOWED\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"CURRENT_VERSION\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"NOT_ALLOWED\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"PP_STORAGE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIPaymentProcessorStorage\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"createNote\",\"inputs\":[{\"name\":\"_invoiceId\",\"type\":\"uint216\",\"internalType\":\"uint216\"},{\"name\":\"_author\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_encryptedContent\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"_share\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[{\"name\":\"noteId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getNote\",\"inputs\":[{\"name\":\"_invoiceId\",\"type\":\"uint216\",\"internalType\":\"uint216\"},{\"name\":\"_noteId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"author\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"share\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"content\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"openedStatus\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"version\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getNoteCount\",\"inputs\":[{\"name\":\"_invoiceId\",\"type\":\"uint216\",\"internalType\":\"uint216\"}],\"outputs\":[{\"name\":\"totalNotes\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getPublicKey\",\"inputs\":[{\"name\":\"_account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"publicKey\",\"type\":\"tuple\",\"internalType\":\"structINotes.PublicKey\",\"components\":[{\"name\":\"key\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"version\",\"type\":\"uint8\",\"internalType\":\"uint8\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isOpened\",\"inputs\":[{\"name\":\"_invoiceId\",\"type\":\"uint216\",\"internalType\":\"uint216\"},{\"name\":\"_noteId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_user\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"isOpen\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"setOpened\",\"inputs\":[{\"name\":\"_invoiceId\",\"type\":\"uint216\",\"internalType\":\"uint216\"},{\"name\":\"_account\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_noteId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setPublicKey\",\"inputs\":[{\"name\":\"_publicKey\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"NoteCreated\",\"inputs\":[{\"name\":\"invoiceId\",\"type\":\"uint216\",\"indexed\":true,\"internalType\":\"uint216\"},{\"name\":\"noteId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"author\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"share\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"},{\"name\":\"encryptedContent\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"NoteStateChanged\",\"inputs\":[{\"name\":\"invoiceId\",\"type\":\"uint216\",\"indexed\":true,\"internalType\":\"uint216\"},{\"name\":\"noteId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"opened\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PublicKeySet\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"publicKey\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"version\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"EmptyContent\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidPublicKey\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NoteNotFound\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"PublicKeyAlreadySet\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"Unauthorized\",\"inputs\":[]}]",
	ID:  "Notes",
}

// Notes is an auto generated Go binding around an Ethereum contract.
type Notes struct {
	abi abi.ABI
}

// NewNotes creates a new instance of Notes.
func NewNotes() *Notes {
	parsed, err := NotesMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &Notes{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *Notes) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _paymentProcessorStorageAddress) returns()
func (notes *Notes) PackConstructor(_paymentProcessorStorageAddress common.Address) []byte {
	enc, err := notes.abi.Pack("", _paymentProcessorStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackALLOWED is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd5f768bf.
//
// Solidity: function ALLOWED() view returns(uint256)
func (notes *Notes) PackALLOWED() []byte {
	enc, err := notes.abi.Pack("ALLOWED")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackALLOWED is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd5f768bf.
//
// Solidity: function ALLOWED() view returns(uint256)
func (notes *Notes) UnpackALLOWED(data []byte) (*big.Int, error) {
	out, err := notes.abi.Unpack("ALLOWED", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, err
}

// PackCURRENTVERSION is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xba412189.
//
// Solidity: function CURRENT_VERSION() view returns(uint8)
func (notes *Notes) PackCURRENTVERSION() []byte {
	enc, err := notes.abi.Pack("CURRENT_VERSION")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackCURRENTVERSION is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xba412189.
//
// Solidity: function CURRENT_VERSION() view returns(uint8)
func (notes *Notes) UnpackCURRENTVERSION(data []byte) (uint8, error) {
	out, err := notes.abi.Unpack("CURRENT_VERSION", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, err
}

// PackNOTALLOWED is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x95c31a56.
//
// Solidity: function NOT_ALLOWED() view returns(uint256)
func (notes *Notes) PackNOTALLOWED() []byte {
	enc, err := notes.abi.Pack("NOT_ALLOWED")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackNOTALLOWED is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x95c31a56.
//
// Solidity: function NOT_ALLOWED() view returns(uint256)
func (notes *Notes) UnpackNOTALLOWED(data []byte) (*big.Int, error) {
	out, err := notes.abi.Unpack("NOT_ALLOWED", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, err
}

// PackPPSTORAGE is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x44e3c935.
//
// Solidity: function PP_STORAGE() view returns(address)
func (notes *Notes) PackPPSTORAGE() []byte {
	enc, err := notes.abi.Pack("PP_STORAGE")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackPPSTORAGE is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x44e3c935.
//
// Solidity: function PP_STORAGE() view returns(address)
func (notes *Notes) UnpackPPSTORAGE(data []byte) (common.Address, error) {
	out, err := notes.abi.Unpack("PP_STORAGE", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, err
}

// PackCreateNote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdee3cb23.
//
// Solidity: function createNote(uint216 _invoiceId, address _author, bytes _encryptedContent, bool _share) returns(uint256 noteId)
func (notes *Notes) PackCreateNote(invoiceId *big.Int, author common.Address, encryptedContent []byte, share bool) []byte {
	enc, err := notes.abi.Pack("createNote", invoiceId, author, encryptedContent, share)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackCreateNote is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdee3cb23.
//
// Solidity: function createNote(uint216 _invoiceId, address _author, bytes _encryptedContent, bool _share) returns(uint256 noteId)
func (notes *Notes) UnpackCreateNote(data []byte) (*big.Int, error) {
	out, err := notes.abi.Unpack("createNote", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, err
}

// PackGetNote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe735995.
//
// Solidity: function getNote(uint216 _invoiceId, uint256 _noteId) view returns(address author, bool share, bytes content, bool openedStatus, uint8 version)
func (notes *Notes) PackGetNote(invoiceId *big.Int, noteId *big.Int) []byte {
	enc, err := notes.abi.Pack("getNote", invoiceId, noteId)
	if err != nil {
		panic(err)
	}
	return enc
}

// GetNoteOutput serves as a container for the return parameters of contract
// method GetNote.
type GetNoteOutput struct {
	Author       common.Address
	Share        bool
	Content      []byte
	OpenedStatus bool
	Version      uint8
}

// UnpackGetNote is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xfe735995.
//
// Solidity: function getNote(uint216 _invoiceId, uint256 _noteId) view returns(address author, bool share, bytes content, bool openedStatus, uint8 version)
func (notes *Notes) UnpackGetNote(data []byte) (GetNoteOutput, error) {
	out, err := notes.abi.Unpack("getNote", data)
	outstruct := new(GetNoteOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Author = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Share = *abi.ConvertType(out[1], new(bool)).(*bool)
	outstruct.Content = *abi.ConvertType(out[2], new([]byte)).(*[]byte)
	outstruct.OpenedStatus = *abi.ConvertType(out[3], new(bool)).(*bool)
	outstruct.Version = *abi.ConvertType(out[4], new(uint8)).(*uint8)
	return *outstruct, err

}

// PackGetNoteCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1b0c22b1.
//
// Solidity: function getNoteCount(uint216 _invoiceId) view returns(uint256 totalNotes)
func (notes *Notes) PackGetNoteCount(invoiceId *big.Int) []byte {
	enc, err := notes.abi.Pack("getNoteCount", invoiceId)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackGetNoteCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1b0c22b1.
//
// Solidity: function getNoteCount(uint216 _invoiceId) view returns(uint256 totalNotes)
func (notes *Notes) UnpackGetNoteCount(data []byte) (*big.Int, error) {
	out, err := notes.abi.Unpack("getNoteCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, err
}

// PackGetPublicKey is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x857cdbb8.
//
// Solidity: function getPublicKey(address _account) view returns((bytes,uint8) publicKey)
func (notes *Notes) PackGetPublicKey(account common.Address) []byte {
	enc, err := notes.abi.Pack("getPublicKey", account)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackGetPublicKey is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x857cdbb8.
//
// Solidity: function getPublicKey(address _account) view returns((bytes,uint8) publicKey)
func (notes *Notes) UnpackGetPublicKey(data []byte) (INotesPublicKey, error) {
	out, err := notes.abi.Unpack("getPublicKey", data)
	if err != nil {
		return *new(INotesPublicKey), err
	}
	out0 := *abi.ConvertType(out[0], new(INotesPublicKey)).(*INotesPublicKey)
	return out0, err
}

// PackIsOpened is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3ec0a68d.
//
// Solidity: function isOpened(uint216 _invoiceId, uint256 _noteId, address _user) view returns(bool isOpen)
func (notes *Notes) PackIsOpened(invoiceId *big.Int, noteId *big.Int, user common.Address) []byte {
	enc, err := notes.abi.Pack("isOpened", invoiceId, noteId, user)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackIsOpened is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3ec0a68d.
//
// Solidity: function isOpened(uint216 _invoiceId, uint256 _noteId, address _user) view returns(bool isOpen)
func (notes *Notes) UnpackIsOpened(data []byte) (bool, error) {
	out, err := notes.abi.Unpack("isOpened", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, err
}

// PackSetOpened is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfcc99d73.
//
// Solidity: function setOpened(uint216 _invoiceId, address _account, uint256 _noteId) returns()
func (notes *Notes) PackSetOpened(invoiceId *big.Int, account common.Address, noteId *big.Int) []byte {
	enc, err := notes.abi.Pack("setOpened", invoiceId, account, noteId)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackSetPublicKey is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa91d58b4.
//
// Solidity: function setPublicKey(bytes _publicKey) returns()
func (notes *Notes) PackSetPublicKey(publicKey []byte) []byte {
	enc, err := notes.abi.Pack("setPublicKey", publicKey)
	if err != nil {
		panic(err)
	}
	return enc
}

// NotesNoteCreated represents a NoteCreated event raised by the Notes contract.
type NotesNoteCreated struct {
	InvoiceId        *big.Int
	NoteId           *big.Int
	Author           common.Address
	Share            bool
	EncryptedContent []byte
	Raw              *types.Log // Blockchain specific contextual infos
}

const NotesNoteCreatedEventName = "NoteCreated"

// ContractEventName returns the user-defined event name.
func (NotesNoteCreated) ContractEventName() string {
	return NotesNoteCreatedEventName
}

// UnpackNoteCreatedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event NoteCreated(uint216 indexed invoiceId, uint256 indexed noteId, address indexed author, bool share, bytes encryptedContent)
func (notes *Notes) UnpackNoteCreatedEvent(log *types.Log) (*NotesNoteCreated, error) {
	event := "NoteCreated"
	if log.Topics[0] != notes.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(NotesNoteCreated)
	if len(log.Data) > 0 {
		if err := notes.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range notes.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// NotesNoteStateChanged represents a NoteStateChanged event raised by the Notes contract.
type NotesNoteStateChanged struct {
	InvoiceId *big.Int
	NoteId    *big.Int
	User      common.Address
	Opened    bool
	Raw       *types.Log // Blockchain specific contextual infos
}

const NotesNoteStateChangedEventName = "NoteStateChanged"

// ContractEventName returns the user-defined event name.
func (NotesNoteStateChanged) ContractEventName() string {
	return NotesNoteStateChangedEventName
}

// UnpackNoteStateChangedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event NoteStateChanged(uint216 indexed invoiceId, uint256 indexed noteId, address indexed user, bool opened)
func (notes *Notes) UnpackNoteStateChangedEvent(log *types.Log) (*NotesNoteStateChanged, error) {
	event := "NoteStateChanged"
	if log.Topics[0] != notes.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(NotesNoteStateChanged)
	if len(log.Data) > 0 {
		if err := notes.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range notes.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// NotesPublicKeySet represents a PublicKeySet event raised by the Notes contract.
type NotesPublicKeySet struct {
	Account   common.Address
	PublicKey []byte
	Version   uint8
	Raw       *types.Log // Blockchain specific contextual infos
}

const NotesPublicKeySetEventName = "PublicKeySet"

// ContractEventName returns the user-defined event name.
func (NotesPublicKeySet) ContractEventName() string {
	return NotesPublicKeySetEventName
}

// UnpackPublicKeySetEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event PublicKeySet(address indexed account, bytes publicKey, uint8 version)
func (notes *Notes) UnpackPublicKeySetEvent(log *types.Log) (*NotesPublicKeySet, error) {
	event := "PublicKeySet"
	if log.Topics[0] != notes.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(NotesPublicKeySet)
	if len(log.Data) > 0 {
		if err := notes.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range notes.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (notes *Notes) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], notes.abi.Errors["EmptyContent"].ID.Bytes()[:4]) {
		return notes.UnpackEmptyContentError(raw[4:])
	}
	if bytes.Equal(raw[:4], notes.abi.Errors["InvalidPublicKey"].ID.Bytes()[:4]) {
		return notes.UnpackInvalidPublicKeyError(raw[4:])
	}
	if bytes.Equal(raw[:4], notes.abi.Errors["NoteNotFound"].ID.Bytes()[:4]) {
		return notes.UnpackNoteNotFoundError(raw[4:])
	}
	if bytes.Equal(raw[:4], notes.abi.Errors["PublicKeyAlreadySet"].ID.Bytes()[:4]) {
		return notes.UnpackPublicKeyAlreadySetError(raw[4:])
	}
	if bytes.Equal(raw[:4], notes.abi.Errors["Unauthorized"].ID.Bytes()[:4]) {
		return notes.UnpackUnauthorizedError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// NotesEmptyContent represents a EmptyContent error raised by the Notes contract.
type NotesEmptyContent struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error EmptyContent()
func NotesEmptyContentErrorID() common.Hash {
	return common.HexToHash("0x68b3703615f3995ce649856cbb6890fc4faae4c4115369e35365f18349b3af6a")
}

// UnpackEmptyContentError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error EmptyContent()
func (notes *Notes) UnpackEmptyContentError(raw []byte) (*NotesEmptyContent, error) {
	out := new(NotesEmptyContent)
	if err := notes.abi.UnpackIntoInterface(out, "EmptyContent", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// NotesInvalidPublicKey represents a InvalidPublicKey error raised by the Notes contract.
type NotesInvalidPublicKey struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error InvalidPublicKey()
func NotesInvalidPublicKeyErrorID() common.Hash {
	return common.HexToHash("0xa2d0fee854985cb3d3a394146b5df1c41d5b4d6fcede7fc57a3c05a49b2f3e73")
}

// UnpackInvalidPublicKeyError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error InvalidPublicKey()
func (notes *Notes) UnpackInvalidPublicKeyError(raw []byte) (*NotesInvalidPublicKey, error) {
	out := new(NotesInvalidPublicKey)
	if err := notes.abi.UnpackIntoInterface(out, "InvalidPublicKey", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// NotesNoteNotFound represents a NoteNotFound error raised by the Notes contract.
type NotesNoteNotFound struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error NoteNotFound()
func NotesNoteNotFoundErrorID() common.Hash {
	return common.HexToHash("0xdc0b7363ceb6a2b5ab15883bc0fc655de5fbef5fe415d47d09c615e438a8fab5")
}

// UnpackNoteNotFoundError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error NoteNotFound()
func (notes *Notes) UnpackNoteNotFoundError(raw []byte) (*NotesNoteNotFound, error) {
	out := new(NotesNoteNotFound)
	if err := notes.abi.UnpackIntoInterface(out, "NoteNotFound", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// NotesPublicKeyAlreadySet represents a PublicKeyAlreadySet error raised by the Notes contract.
type NotesPublicKeyAlreadySet struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error PublicKeyAlreadySet()
func NotesPublicKeyAlreadySetErrorID() common.Hash {
	return common.HexToHash("0x3b3cf970cf3c28aba3f320169ec4d4530d24f0893657041f2f8b1f59a9dee974")
}

// UnpackPublicKeyAlreadySetError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error PublicKeyAlreadySet()
func (notes *Notes) UnpackPublicKeyAlreadySetError(raw []byte) (*NotesPublicKeyAlreadySet, error) {
	out := new(NotesPublicKeyAlreadySet)
	if err := notes.abi.UnpackIntoInterface(out, "PublicKeyAlreadySet", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// NotesUnauthorized represents a Unauthorized error raised by the Notes contract.
type NotesUnauthorized struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error Unauthorized()
func NotesUnauthorizedErrorID() common.Hash {
	return common.HexToHash("0x82b4290015f7ec7256ca2a6247d3c2a89c4865c0e791456df195f40ad0a81367")
}

// UnpackUnauthorizedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error Unauthorized()
func (notes *Notes) UnpackUnauthorizedError(raw []byte) (*NotesUnauthorized, error) {
	out := new(NotesUnauthorized)
	if err := notes.abi.UnpackIntoInterface(out, "Unauthorized", raw); err != nil {
		return nil, err
	}
	return out, nil
}
