package service

import (
	"context"
	"time"

	"github.com/maadiii/hexa"
	"github.com/maadiii/payments/internal/applications/port"
	"github.com/maadiii/payments/internal/domains/wallet"
	"github.com/maadiii/payments/internal/infrastructures/util"
)

var _ port.WalletService = (*walletService)(nil)

type walletService struct {
	repo  port.WalletRepo
	newID IDGeneratorFn
	now   ClockFn

	// @Transactional
	// @Idempotent
	deposit func(context.Context, port.Deposit) (port.DepositRs, error)

	// @Transactional
	// @Idempotent
	transfer func(context.Context, port.Transfer) (port.TransferRs, error)
}

func NewWalletService(
	repo port.WalletRepo,
	idGenerator IDGeneratorFn,
	clock ClockFn,
	transactor hexa.Transactor,
	idemStore hexa.IdempotencyStore,
) *walletService {
	s := &walletService{repo: repo, newID: idGenerator, now: clock}

	s.deposit = hexa.Idempotent(s.doDeposit)(idemStore, idempotentCallerFn, "wallet.deposit")
	s.deposit = hexa.Transactional(s.deposit)(transactor)

	s.transfer = hexa.Idempotent(s.doTransfer)(idemStore, idempotentCallerFn, "wallet.transfer")
	s.transfer = hexa.Transactional(s.transfer)(transactor, hexa.Serializable())

	return s
}

// Get implements [port.WalletService].
func (s *walletService) Get(ctx context.Context, qry port.GetWallet) (wallet.Account, error) {
	return s.get(ctx, qry.AccountID, qry.ActorID)
}

// Balance implements [port.WalletService].
func (s *walletService) Balance(ctx context.Context, qry port.Balance) (wallet.Balance, error) {
	_, err := s.get(ctx, qry.AccountID, qry.ActorID)
	if err != nil {
		return wallet.Balance{}, err
	}

	return s.repo.Balance(ctx, qry.AccountID)
}

// Entries implements [port.WalletService].
func (s *walletService) Entries(ctx context.Context, qry port.Entries) (port.EntryPage, error) {
	if _, err := s.get(ctx, qry.AccountID, qry.ActorID); err != nil {
		return port.EntryPage{}, err
	}

	page, err := s.repo.Entries(ctx, qry.AccountID, qry.Before, qry.Size+1)
	if err != nil {
		return port.EntryPage{}, err
	}

	return page, nil
}

// OpenWallet implements [port.WalletService].
func (s *walletService) OpenWallet(ctx context.Context, cmd port.OpenWallet) (wallet.Account, error) {
	account, err := wallet.Open(s.newID(), cmd.ActorID, cmd.Name, cmd.Currency, s.now())
	if err != nil {
		return wallet.Account{}, err
	}

	err = s.repo.Create(ctx, account)

	return account, err
}

// Deposit implements [port.WalletService].
func (s *walletService) Deposit(ctx context.Context, cmd port.Deposit) (port.DepositRs, error) {
	return s.deposit(ctx, cmd)
}

// Transfer implements [port.WalletService].
func (s *walletService) Transfer(ctx context.Context, cmd port.Transfer) (port.TransferRs, error) {
	return s.transfer(ctx, cmd)
}

func (s *walletService) get(ctx context.Context, accountId string, actorId string) (wallet.Account, error) {
	account, err := s.repo.Get(ctx, accountId)
	if err != nil {
		return wallet.Account{}, err
	}

	if err := account.EnsureOwnedBy(actorId); err != nil {
		return wallet.Account{}, err
	}

	return account, nil
}

func (s *walletService) doDeposit(ctx context.Context, cmd port.Deposit) (port.DepositRs, error) {
	amount, err := wallet.NewMoney(cmd.Amount, wallet.Currency(cmd.Currency))
	if err != nil {
		return port.DepositRs{}, err
	}

	acc, err := s.get(ctx, cmd.AccountID, cmd.ActorID)
	if err != nil {
		return port.DepositRs{}, err
	}

	sysAcc, err := s.repo.SystemAccount(ctx, cmd.Currency)
	if err != nil {
		return port.DepositRs{}, err
	}

	t, err := wallet.NewDeposit(
		s.transactionIDs(), cmd.ActorID, sysAcc, acc, amount, s.now(),
	)
	if err != nil {
		return port.DepositRs{}, err
	}

	if err := s.repo.SaveTransaction(ctx, t); err != nil {
		return port.DepositRs{}, err
	}

	return port.DepositRs{
		TransactionID: t.ID,
		CreatedAt:     t.CreatedAt,
	}, nil
}

func (s *walletService) doTransfer(ctx context.Context, cmd port.Transfer) (port.TransferRs, error) {
	amount, err := wallet.NewMoney(cmd.Amount, wallet.Currency(cmd.Currency))
	if err != nil {
		return port.TransferRs{}, err
	}

	transferDomain := func(
		sourceAccount, destinationAccount wallet.Account,
		balance wallet.Balance,
	) (wallet.Transaction, error) {
		return wallet.NewTransfer(
			s.transactionIDs(), cmd.ActorID,
			sourceAccount, destinationAccount,
			balance, amount, s.now(),
		)
	}

	tx, err := s.repo.ApplyTransfer(ctx, cmd.FromID, cmd.ToID, transferDomain)
	if err != nil {
		return port.TransferRs{}, err
	}

	return port.TransferRs{
		TransactionID: tx.ID,
		CreatedAt:     tx.CreatedAt,
	}, nil
}

func idempotentCallerFn(ctx context.Context) (string, bool) {
	v := ctx.Value(util.UserIDCtxKey{})
	userID, ok := v.(string)

	return userID, ok
}

func (s *walletService) transactionIDs() wallet.TransactionIDs {
	return wallet.TransactionIDs{
		Transaction: s.newID(),
		Debit:       s.newID(),
		Credit:      s.newID(),
	}
}

type (
	IDGeneratorFn func() string
	ClockFn       func() time.Time
)
