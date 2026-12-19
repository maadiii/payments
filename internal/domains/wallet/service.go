package wallet

import (
	"strings"
	"time"
	"unicode/utf8"
)

// Open creates a new user wallet; system accounts come from migrations.
func Open(id string, owner string, name string, currency string, at time.Time) (Account, error) {
	if owner == "" {
		return Account{}, ErrMissingOwner
	}
	c, err := parseCurrency(currency)
	if err != nil {
		return Account{}, err
	}

	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n < minNameLen || n > maxNameLen {
		return Account{}, ErrInvalidAccountName
	}

	return Account{id, owner, name, c, KindWallet, Credit, at}, nil
}

func NewDeposit(
	ids TransactionIDs,
	actor string,
	settlement, wallet Account,
	amount Money,
	at time.Time,
) (Transaction, error) {
	if !settlement.isSettlement() {
		return Transaction{}, ErrNotSettlement
	}

	if err := wallet.EnsureOwnedBy(actor); err != nil {
		return Transaction{}, err
	}

	return post(ids, "deposit", settlement, wallet, amount, at)
}

// NewTransfer needs the source balance to be read under a lock; guaranteeing
// that is the job of the application layer.
func NewTransfer(
	ids TransactionIDs, actor string,
	from, to Account, balance Balance,
	amount Money, at time.Time,
) (Transaction, error) {
	if err := from.EnsureOwnedBy(actor); err != nil {
		return Transaction{}, err
	}

	if to.Kind != KindWallet {
		return Transaction{}, ErrNotWallet
	}

	if from.ID == to.ID {
		return Transaction{}, ErrSameAccount
	}

	if balance.AccountID != from.ID {
		return Transaction{}, ErrBalanceMismatch
	}

	if _, err := balance.Money.Sub(amount); err != nil {
		return Transaction{}, err
	}

	return post(ids, "transfer", from, to, amount, at)
}

func post(
	ids TransactionIDs,
	desc string,
	debit, credit Account,
	amount Money,
	at time.Time,
) (Transaction, error) {
	if amount.IsZero() {
		return Transaction{}, ErrZeroAmount
	}

	if amount.amount > maxTransactionAmount {
		return Transaction{}, ErrAmountLimit
	}

	if debit.Currency != amount.currency || credit.Currency != amount.currency {
		return Transaction{}, ErrCurrencyMismatch
	}

	return Transaction{
		ID:          ids.Transaction,
		Description: desc,
		CreatedAt:   at,
		Entries: []Entry{
			{ids.Debit, debit.ID, Debit, amount},
			{ids.Credit, credit.ID, Credit, amount},
		},
	}, nil
}

const (
	maxTransactionAmount = 100_000_000
	minNameLen           = 3
	maxNameLen           = 32
)

// ErrorKind classifies an error without knowing about HTTP or gRPC.
// Adapters translate it to their own status codes.
type ErrorKind int

const (
	KindInvalid ErrorKind = iota + 1
	KindRejected
	KindForbidden
)

type Error struct {
	Kind ErrorKind
	msg  string
}

func (e *Error) Error() string { return e.msg }

func newError(k ErrorKind, msg string) error { return &Error{Kind: k, msg: msg} }

var (
	ErrUnsupportedCurrency = newError(KindInvalid, "unsupported currency")
	ErrNegativeAmount      = newError(KindInvalid, "amount is negative")
	ErrZeroAmount          = newError(KindInvalid, "amount must be positive")
	ErrAmountOverflow      = newError(KindInvalid, "amount overflow")
	ErrInvalidAccountName  = newError(KindInvalid, "invalid account name")
	ErrMissingOwner        = newError(KindInvalid, "wallet needs an owner")

	ErrAmountLimit       = newError(KindRejected, "amount exceeds transaction limit")
	ErrCurrencyMismatch  = newError(KindRejected, "currencies do not match")
	ErrInsufficientFunds = newError(KindRejected, "insufficient funds")
	ErrSameAccount       = newError(KindRejected, "source and destination are the same")
	ErrNotSettlement     = newError(KindRejected, "account is not a settlement account")
	ErrBalanceMismatch   = newError(KindRejected, "balance belongs to another account")

	ErrAccountAlreadyExists = newError(KindInvalid, "account already exists")
	ErrAccountNotFound      = newError(KindInvalid, "account not found")
)
