package repo

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/maadiii/hexa"
	"github.com/maadiii/hexa/errors"
	"github.com/maadiii/payments/internal/applications/port"
	"github.com/maadiii/payments/internal/domains/wallet"
	"github.com/maadiii/payments/internal/infrastructures/persistency/db"
	"github.com/maadiii/payments/internal/infrastructures/util"
)

var _ port.WalletRepo = (*walletRepo)(nil)

type walletRepo struct {
	q db.Querier
}

func NewWalletRepo(dbtx hexa.DBTX) *walletRepo {
	return &walletRepo{db.New(dbtx)}
}

// Balance implements [port.AuthRepo].
func (w *walletRepo) Balance(ctx context.Context, id string) (wallet.Balance, error) {
	b, err := w.q.GetAccountBalance(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return wallet.Balance{}, errors.NotFound("account balance")
	}
	if err != nil {
		return wallet.Balance{}, errors.Wrap(err)
	}

	money, _ := wallet.NewMoney(b.Balance, wallet.Currency(b.Currency))

	return wallet.Balance{
		AccountID: b.AccountID,
		Money:     money,
	}, nil
}

// Create implements [port.AuthRepo].
func (w *walletRepo) Create(ctx context.Context, acc wallet.Account) error {
	err := w.q.CreateAccount(ctx, db.CreateAccountParams{
		ID:            acc.ID,
		Kind:          acc.Kind,
		OwnerID:       util.PtrOfValue(acc.Owner),
		Name:          acc.Name,
		Currency:      acc.Currency.String(),
		NormalBalance: acc.NormalBalance,
		CreatedAt:     acc.CreatedAt,
	})
	if nil == err {
		return nil
	}

	if isUniqueViolation(err) {
		return errors.WrapCK(err, errors.CodeAlreadyExists, "wallet already exists")
	}

	return errors.Wrap(err)
}

// SaveTransaction implements [port.AuthRepo].
func (w *walletRepo) SaveTransaction(ctx context.Context, t wallet.Transaction) error {
	err := w.q.CreateTransaction(ctx, db.CreateTransactionParams{
		ID:          t.ID,
		Description: t.Description,
		CreatedAt:   t.CreatedAt,
	})
	if nil == err {
		return nil
	}

	return errors.Wrap(err)
}

// ApplyTransfer implements [port.AuthRepo].
func (w *walletRepo) ApplyTransfer(
	ctx context.Context,
	sourceAccountID, destinationAccountID string,
	decideFn port.TransferDecisionFn,
) (wallet.Transaction, error) {
	_, err := w.q.LockAccounts(
		ctx, db.LockAccountsParams{
			Srcid: sourceAccountID,
			Dstid: destinationAccountID,
		})
	if err != nil {
		return wallet.Transaction{}, errors.Wrap(err)
	}

	fromAcc, err := w.Get(ctx, sourceAccountID)
	if err != nil {
		if errors.HasCode(err, errors.CodeNotFound) {
			return wallet.Transaction{}, errors.NotFound("source account")
		}

		return wallet.Transaction{}, err
	}

	toAcc, err := w.Get(ctx, destinationAccountID)
	if err != nil {
		if errors.HasCode(err, errors.CodeNotFound) {
			return wallet.Transaction{}, errors.NotFound("destination account")
		}

		return wallet.Transaction{}, err
	}

	balance, err := w.Balance(ctx, sourceAccountID)
	if err != nil {
		return wallet.Transaction{}, err
	}

	tx, err := decideFn(fromAcc, toAcc, balance)
	if err != nil {
		return wallet.Transaction{}, err
	}

	err = w.SaveTransaction(ctx, tx)

	return tx, err
}

// ApplyTransfer implements [port.AuthRepo].
func (w *walletRepo) Get(ctx context.Context, id string) (wallet.Account, error) {
	acc, err := w.q.GetAccount(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return wallet.Account{}, errors.NotFound("account")
	}
	if err != nil {
		return wallet.Account{}, errors.Wrap(err)
	}

	owner := util.ValueOfPtr(acc.OwnerID)

	return wallet.Account{
		ID:            acc.ID,
		Kind:          acc.Kind,
		Owner:         owner,
		Name:          acc.Name,
		Currency:      wallet.Currency(acc.Currency),
		NormalBalance: acc.NormalBalance,
		CreatedAt:     acc.CreatedAt,
	}, nil
}

// Entries implements [port.AuthRepo].
func (w *walletRepo) Entries(
	ctx context.Context,
	accountId, before string,
	size int,
) (port.EntryPage, error) {
	if size <= 0 {
		size = defaultPageSize
	}
	size = min(size, maxPageSize)

	cursor, err := decodeCursor(string(before))
	if err != nil {
		return port.EntryPage{}, errors.Wrap(err)
	}
	if len(cursor) == 0 {
		cursor = maxUUIDv7()
	}

	list, err := w.q.ListEntriesByAccount(ctx, db.ListEntriesByAccountParams{
		AccountID: accountId,
		LastID:    cursor,
		PageSize:  int32(size),
	})
	if err != nil {
		return port.EntryPage{}, errors.Wrap(err)
	}

	page := port.EntryPage{
		Items: make([]port.WalletEntry, len(list)),
		Next:  encodeCursor(list[size-1].ID),
	}
	for i, item := range list {
		page.Items[i].ID = item.ID
		page.Items[i].TransactionID = item.TransactionID
		page.Items[i].Direction = item.Direction
		page.Items[i].Amount = item.Amount
		page.Items[i].Currency = item.Currency
		page.Items[i].CreatedAt = item.CreatedAt
	}

	if len(list) > size {
		page.Items = page.Items[:size]
		page.Next = encodeCursor(page.Items[size-1].ID)
	}

	return page, nil
}

// SystemAccount implements [port.AuthRepo].
func (w *walletRepo) SystemAccount(ctx context.Context, currency string) (wallet.Account, error) {
	acc, err := w.q.GetSystemAccount(ctx, db.GetSystemAccountParams{
		Name:     wallet.SettlementAccountName,
		Currency: currency,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return wallet.Account{}, wallet.ErrAccountNotFound
	}
	if err != nil {
		return wallet.Account{}, errors.Wrap(err)
	}

	owner := util.ValueOfPtr(acc.OwnerID)

	return wallet.Account{
		ID:            acc.ID,
		Kind:          acc.Kind,
		Name:          acc.Name,
		Currency:      wallet.Currency(acc.Currency),
		NormalBalance: acc.NormalBalance,
		CreatedAt:     acc.CreatedAt,
		Owner:         owner,
	}, nil
}
