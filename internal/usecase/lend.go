package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/imanuelnickles/amartha-solution/internal/db"
	"github.com/imanuelnickles/amartha-solution/internal/entity"
	"github.com/imanuelnickles/amartha-solution/internal/repository"
)

const lendTransactionTimeout = 5 * time.Second

type lendUsecase struct {
	lendRepository        repository.LendRepository
	loanRepository        repository.LoanRepository
	outboxRepository      repository.OutboxRepository
	idempotencyRepository repository.IdempotencyRepository
	transactor            db.Transactor
}

type LendUsecase interface {
	SimulateLend(ctx context.Context, params SimulateLendRequest) (SimulateLendResult, error)
	Lend(ctx context.Context, params LendRequest) (*entity.Lend, error)
}

func NewLendUsecase(lendRepository repository.LendRepository, loanRepository repository.LoanRepository, outboxRepository repository.OutboxRepository, idempotencyRepository repository.IdempotencyRepository, transactor db.Transactor) LendUsecase {
	return &lendUsecase{
		lendRepository:        lendRepository,
		loanRepository:        loanRepository,
		outboxRepository:      outboxRepository,
		idempotencyRepository: idempotencyRepository,
		transactor:            transactor,
	}
}

type SimulateLendRequest struct {
	InvestorID uint64
	LoanID     uint64
	Amount     uint64
}

type SimulateLendResult struct {
	TotalProfit uint64
	TotalEquity uint64
	Duration    uint32
	ROI         uint32
}

type LendRequest struct {
	InvestorID     uint64
	LoanID         uint64
	Amount         uint64
	IdempotencyKey string
}

func (u *lendUsecase) SimulateLend(ctx context.Context, params SimulateLendRequest) (SimulateLendResult, error) {
	if params.Amount == 0 {
		return SimulateLendResult{}, errors.New("amount must be greater than zero")
	}

	loan, err := u.loanRepository.GetLoanByID(ctx, params.LoanID)
	if err != nil {
		return SimulateLendResult{}, err
	}

	if loan.Status != entity.StatusApproved {
		return SimulateLendResult{}, errors.New("loan is not approved")
	}

	if params.Amount > loan.Amount {
		return SimulateLendResult{}, errors.New("amount cannot exceed the loan's principal amount")
	}

	roi := loan.ROI
	duration := loan.Duration
	amount := params.Amount

	totalProfit := amount * uint64(roi) * uint64(duration) / 100 / 12
	totalEquity := amount + totalProfit

	return SimulateLendResult{
		TotalProfit: totalProfit,
		TotalEquity: totalEquity,
		Duration:    duration,
		ROI:         roi,
	}, nil
}

func (u *lendUsecase) Lend(ctx context.Context, params LendRequest) (*entity.Lend, error) {
	if params.Amount == 0 {
		return nil, errors.New("amount must be greater than zero")
	}
	if params.IdempotencyKey == "" {
		return nil, errors.New("idempotency key is required")
	}

	txCtx, cancel := context.WithTimeout(ctx, lendTransactionTimeout)
	defer cancel()

	tx, err := u.transactor.BeginTxx(txCtx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	loanRepo := u.loanRepository.WithTx(tx)
	lendRepo := u.lendRepository.WithTx(tx)
	idempotencyRepo := u.idempotencyRepository.WithTx(tx)

	reserved, err := idempotencyRepo.ReserveKey(txCtx, repository.IdempotencyScopeLend, params.IdempotencyKey)
	if err != nil {
		return nil, fmt.Errorf("failed to reserve idempotency key: %w", err)
	}

	if !reserved {
		response, err := idempotencyRepo.GetResponse(txCtx, repository.IdempotencyScopeLend, params.IdempotencyKey)
		if err != nil {
			return nil, fmt.Errorf("failed to get idempotent response: %w", err)
		}

		var lend entity.Lend
		if err := json.Unmarshal(response, &lend); err != nil {
			return nil, fmt.Errorf("failed to decode idempotent response: %w", err)
		}
		return &lend, nil
	}

	loan, err := loanRepo.GetLoanByIDForUpdate(txCtx, params.LoanID)
	if err != nil {
		return nil, fmt.Errorf("failed to get loan: %w", err)
	}

	if loan.Status != entity.StatusApproved {
		return nil, errors.New("loan is not approved")
	}

	invested, err := lendRepo.SumInvestedByLoanID(txCtx, params.LoanID)
	if err != nil {
		return nil, fmt.Errorf("failed to get total invested amount: %w", err)
	}

	totalInvested := invested + params.Amount
	if totalInvested > loan.Amount {
		return nil, errors.New("amount exceeds the loan's remaining investable amount")
	}

	totalProfit := params.Amount * uint64(loan.ROI) * uint64(loan.Duration) / 100 / 12
	totalEquity := params.Amount + totalProfit

	lend := &entity.Lend{
		InvestorID:  params.InvestorID,
		LoanID:      params.LoanID,
		Amount:      params.Amount,
		TotalProfit: totalProfit,
		TotalEquity: totalEquity,
	}

	if err := lendRepo.InsertInvest(txCtx, lend); err != nil {
		return nil, fmt.Errorf("failed to insert investment: %w", err)
	}

	if totalInvested == loan.Amount {
		if !loan.Status.CanTransitionTo(entity.StatusInvested) {
			return nil, errors.New("loan status cannot be transitioned to invested")
		}
		if err := loanRepo.UpdateLoanStatus(txCtx, params.LoanID, entity.StatusInvested); err != nil {
			return nil, fmt.Errorf("failed to update loan status: %w", err)
		}

		outboxRepo := u.outboxRepository.WithTx(tx)
		if err := u.enqueueAgreementEvents(txCtx, lendRepo, outboxRepo, loan); err != nil {
			return nil, err
		}
	}

	lend.Duration = loan.Duration
	lend.ROI = loan.ROI

	response, err := json.Marshal(lend)
	if err != nil {
		return nil, fmt.Errorf("failed to encode idempotent response: %w", err)
	}
	if err := idempotencyRepo.SaveResponse(txCtx, repository.IdempotencyScopeLend, params.IdempotencyKey, response); err != nil {
		return nil, fmt.Errorf("failed to save idempotent response: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return lend, nil
}

func (u *lendUsecase) enqueueAgreementEvents(ctx context.Context, lendRepo repository.LendRepository, outboxRepo repository.OutboxRepository, loan *entity.Loan) error {
	investors, err := lendRepo.GetInvestorsByLoanID(ctx, loan.ID)
	if err != nil {
		return fmt.Errorf("failed to get investors: %w", err)
	}

	events := make([]entity.OutboxEvent, 0, len(investors))
	for _, investor := range investors {
		events = append(events, entity.OutboxEvent{
			EventType:  entity.OutboxEventLoanInvestedAgreement,
			InvestorID: investor.InvestorID,
			LoanID:     loan.ID,
			Status:     entity.OutboxStatusPending,
		})
	}

	if err := outboxRepo.InsertOutboxEvents(ctx, events); err != nil {
		return fmt.Errorf("failed to enqueue agreement events: %w", err)
	}

	return nil
}
