package dto

import (
	"time"

	"github.com/maadiii/payments/internal/applications/port"
	"github.com/maadiii/payments/internal/domains/wallet"
)

type WalletMapper struct {
	Open     MapperOpen
	Deposit  MapperDeposit
	Transfer MapperTransfer
	Get      MapperGet
	Balance  MapperBalance
	Entries  MapperEntries
}

func NewWalletMapper(
	open MapperOpen,
	deposit MapperDeposit,
	transfer MapperTransfer,
	get MapperGet,
	balance MapperBalance,
	entries MapperEntries,
) *WalletMapper {
	return &WalletMapper{open, deposit, transfer, get, balance, entries}
}

type Account struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Currency      string    `json:"currency"`
	Kind          string    `json:"kind"`
	NormalBalance string    `json:"normalBalance"`
	CreatedAt     time.Time `json:"createdAt"`
}

type OpenWallet struct {
	ActorID  string `header:"X-User-Id"`
	Name     string `json:"name"`
	Currency string `json:"currency"`
}

type Deposit struct {
	ActorID   string `header:"X-User-Id"`
	AccountID string `path:"id"`
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
}

type DepositRs struct {
	TransactionID string    `json:"transactionId"`
	CreatedAt     time.Time `json:"createdAt"`
}

type Transfer struct {
	ActorID  string `header:"X-User-Id"`
	FromID   string `json:"fromId"`
	ToID     string `json:"toId"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type TransferRs struct {
	TransactionID string    `json:"transactionId"`
	CreatedAt     time.Time `json:"createdAt"`
}

type GetWallet struct {
	ActorID   string `header:"X-User-Id"`
	AccountID string `path:"id"`
}

type Balance struct {
	ActorID   string `header:"X-User-Id"`
	AccountID string `path:"id"`
}

type BalanceRs struct {
	AccountID string
	Amount    int64
	Currency  string
}

type Entries struct {
	ActorID   string `header:"X-User-Id"`
	AccountID string `path:"id"`
	Before    string `query:"before"`
	Size      int    `query:"size"`
}

type Entry struct {
	ID            string    `json:"id"`
	TransactionID string    `json:"transactionId"`
	Direction     string    `json:"direction"`
	Amount        int64     `json:"amount"`
	Currency      string    `json:"currency"`
	CreatedAt     time.Time `json:"createdAt"`
}

type EntryPage struct {
	Items []Entry `josn:"items"`
	Next  string  `josn:"next"`
}

// goverter:converter
// goverter:name OpenWallet
type MapperOpen interface {
	ToDomain(OpenWallet) port.OpenWallet
	FromDomain(wallet.Account) Account
}

// goverter:converter
// goverter:name Deposit
type MapperDeposit interface {
	ToDomain(Deposit) port.Deposit
	FromDomain(port.DepositRs) DepositRs
}

// goverter:converter
// goverter:name Transfer
type MapperTransfer interface {
	ToDomain(Transfer) port.Transfer
	FromDomain(port.TransferRs) TransferRs
}

// goverter:converter
// goverter:name GetWallet
type MapperGet interface {
	ToDomain(GetWallet) port.GetWallet
	FromDomain(wallet.Account) Account
}

// goverter:converter
// goverter:name Balance
type MapperBalance interface {
	ToDomain(Balance) port.Balance
	FromDomain(wallet.Balance) BalanceRs
}

// goverter:converter
// goverter:name Entries
type MapperEntries interface {
	ToDomain(Entries) port.Entries
	FromDomain(port.EntryPage) EntryPage
}

func ToBalanceRs(t wallet.Balance) BalanceRs {
	return BalanceRs{
		AccountID: t.AccountID,
		Amount:    t.Money.Amount(),
		Currency:  t.Money.Currency().String(),
	}
}
