package port

import (
	"context"
	"time"

	"github.com/maadiii/payments/internal/domains/wallet"
)

type WalletCommand interface {
	OpenWallet(ctx context.Context, cmd OpenWallet) (wallet.Account, error)
	Deposit(ctx context.Context, cmd Deposit) (DepositRs, error)
	Transfer(ctx context.Context, cmd Transfer) (TransferRs, error)
}

type WalletQuery interface {
	Get(ctx context.Context, qry GetWallet) (wallet.Account, error)
	Balance(ctx context.Context, qry Balance) (wallet.Balance, error)
	Entries(ctx context.Context, qry Entries) (EntryPage, error)
}

type WalletRepo interface {
	Create(ctx context.Context, account wallet.Account) error
	Get(ctx context.Context, id string) (wallet.Account, error)
	Balance(ctx context.Context, id string) (wallet.Balance, error)
	Entries(ctx context.Context, accountId, before string, size int) (EntryPage, error)
	SystemAccount(ctx context.Context, currency string) (wallet.Account, error)
	SaveTransaction(ctx context.Context, t wallet.Transaction) error

	// ApplyTransfer passes current state to decide and saves its result as one
	// atomic step: the source balance cannot change in between.
	// decide must have no side effects, because it may run more than once.
	ApplyTransfer(
		ctx context.Context,
		sourceAccountID, destinationAccountID string,
		decideFn TransferDecisionFn,
	) (wallet.Transaction, error)
}

type WalletService interface {
	WalletCommand
	WalletQuery
}

// TransferDecisionFn holds the business rules applied to a consistent state.
type TransferDecisionFn func(
	sourceAccount, destinationAccount wallet.Account,
	balance wallet.Balance,
) (wallet.Transaction, error)

type (
	IDGeneratorFn func() string
	ClockFn       func() time.Time
)

type OpenWallet struct {
	ActorID  string
	Name     string
	Currency string
}

type Deposit struct {
	ActorID   string
	AccountID string
	Amount    int64
	Currency  string
}

type DepositRs struct {
	TransactionID string
	CreatedAt     time.Time
}

type Transfer struct {
	ActorID  string
	FromID   string
	ToID     string
	Amount   int64
	Currency string
}

type TransferRs struct {
	TransactionID string
	CreatedAt     time.Time
}

type GetWallet struct {
	ActorID   string
	AccountID string
}

type Balance struct {
	AccountID string
	ActorID   string
}

type Entries struct {
	AccountID string
	ActorID   string
	Before    string
	Size      int
}

type WalletEntry struct {
	ID            string
	TransactionID string
	Direction     string
	Amount        int64
	Currency      string
	CreatedAt     time.Time
}

type EntryPage struct {
	Items []WalletEntry
	Next  string
}
