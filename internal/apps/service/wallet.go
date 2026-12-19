package service

import (
	"context"
	"time"

	"github.com/maadiii/hexa"
	"github.com/maadiii/payments/internal/apps/port"
	"github.com/maadiii/payments/internal/domains/wallet"
	"github.com/maadiii/payments/internal/infrastructures/util"
)

var _ port.WalletService = (*walletService)(nil)

type walletService struct {
	repo      port.WalletRepo
	tx        hexa.Transactor
	idemStore hexa.IdempotencyStore
	newID     IDGeneratorFn
	now       ClockFn
}

func NewWalletService(
	repo port.WalletRepo, tx hexa.Transactor, idemStore hexa.IdempotencyStore,
	idGenerator IDGeneratorFn, clock ClockFn,
) *walletService {
	return &walletService{repo, tx, idemStore, idGenerator, clock}
}

// Get implements [port.WalletService].
func (s *walletService) Get(ctx context.Context, qry port.GetWallet) (wallet.Account, error) {
	return s.getAccount(ctx, qry.AccountID, qry.ActorID)
}

// Balance implements [port.WalletService].
func (s *walletService) Balance(ctx context.Context, qry port.Balance) (wallet.Balance, error) {
	_, err := s.getAccount(ctx, qry.AccountID, qry.ActorID)
	if err != nil {
		return wallet.Balance{}, err
	}

	return s.repo.Balance(ctx, qry.AccountID)
}

// Entries implements [port.WalletService].
func (s *walletService) Entries(ctx context.Context, qry port.Entries) (port.EntryPage, error) {
	if _, err := s.getAccount(ctx, qry.AccountID, qry.ActorID); err != nil {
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
	deposit := hexa.Idempotent(s.deposit)(s.idemStore, idempotentCallerFn, "wallet.deposit")
	deposit = hexa.Transactional(deposit)(s.tx)

	return deposit(ctx, cmd)
}

// Transfer implements [port.WalletService].
func (s *walletService) Transfer(ctx context.Context, cmd port.Transfer) (port.TransferRs, error) {
	transfer := hexa.Idempotent(s.transfer)(s.idemStore, idempotentCallerFn, "wallet.transfer")
	transfer = hexa.Transactional(transfer)(s.tx)

	return transfer(ctx, cmd)
}

func (s *walletService) getAccount(ctx context.Context, accountId string, actorId string) (wallet.Account, error) {
	account, err := s.repo.Get(ctx, accountId)
	if err != nil {
		return wallet.Account{}, err
	}

	if err := account.EnsureOwnedBy(actorId); err != nil {
		return wallet.Account{}, err
	}

	return account, nil
}

func (s *walletService) deposit(ctx context.Context, cmd port.Deposit) (port.DepositRs, error) {
	amount, err := wallet.NewMoney(cmd.Amount, wallet.Currency(cmd.Currency))
	if err != nil {
		return port.DepositRs{}, err
	}

	acc, err := s.getAccount(ctx, cmd.AccountID, cmd.ActorID)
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

func (s *walletService) transfer(ctx context.Context, cmd port.Transfer) (port.TransferRs, error) {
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
