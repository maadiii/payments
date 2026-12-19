package wallet

import (
	"time"
)

// Account is the aggregate root of the wallet.
type Account struct {
	ID            string
	Owner         string
	Name          string
	Currency      Currency
	Kind          string
	NormalBalance string
	CreatedAt     time.Time
}

func (a Account) EnsureOwnedBy(actor string) error {
	if a.Kind != KindWallet {
		return ErrNotWallet
	}
	if a.Owner != actor {
		return ErrNotOwner
	}

	return nil
}

func (a Account) isSettlement() bool {
	return a.Kind == KindSystem && a.Name == SettlementAccountName
}

// Transaction is the aggregate root of the ledger. It is always balanced.
type Transaction struct {
	ID          string
	Description string
	CreatedAt   time.Time
	Entries     []Entry
}

var (
	ErrNotOwner  = newError(KindForbidden, "account belongs to another owner")
	ErrNotWallet = newError(KindRejected, "account is not a wallet")
)

const (
	KindWallet string = "wallet"
	KindSystem string = "system"

	Debit  string = "debit"
	Credit string = "credit"

	SettlementAccountName = "settlement"
)
