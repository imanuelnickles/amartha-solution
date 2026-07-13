package usecase

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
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

func (r SimulateLendRequest) validate() error {
	if r.InvestorID == 0 {
		return entity.ErrorInvestorIDRequired
	}
	if r.LoanID == 0 {
		return entity.ErrorLoanIDRequired
	}
	if r.Amount == 0 {
		return entity.ErrorAmountGreaterThanZero
	}
	return nil
}

type LendRequest struct {
	InvestorID     uint64
	LoanID         uint64
	Amount         uint64
	IdempotencyKey string
}

func (r LendRequest) validate() error {
	if r.IdempotencyKey == "" {
		return entity.ErrorIdempotencyKeyRequired
	}
	if r.InvestorID == 0 {
		return entity.ErrorInvestorIDRequired
	}
	if r.LoanID == 0 {
		return entity.ErrorLoanIDRequired
	}
	if r.Amount == 0 {
		return entity.ErrorAmountGreaterThanZero
	}
	return nil
}

func (u *lendUsecase) SimulateLend(ctx context.Context, params SimulateLendRequest) (SimulateLendResult, error) {
	if err := params.validate(); err != nil {
		return SimulateLendResult{}, err
	}

	loan, err := u.loanRepository.GetLoanByID(ctx, params.LoanID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SimulateLendResult{}, entity.ErrorLoanNotFound
		}
		slog.Error("failed to get loan", "error", err.Error())
		return SimulateLendResult{}, entity.ErrorFailedSimulateLendProcess
	}

	if loan.Status != entity.StatusApproved {
		return SimulateLendResult{}, entity.ErrorLoanNotApproved
	}

	if params.Amount > loan.Amount {
		return SimulateLendResult{}, entity.ErrorAmountExceedPrincipal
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
	if err := params.validate(); err != nil {
		return nil, err
	}

	txCtx, cancel := context.WithTimeout(ctx, lendTransactionTimeout)
	defer cancel()

	tx, err := u.transactor.BeginTxx(txCtx, nil)
	if err != nil {
		slog.Error("failed to begin transaction", "error", err.Error())
		return nil, entity.ErrorFailedLendProcess
	}
	defer tx.Rollback()

	loanRepo := u.loanRepository.WithTx(tx)
	lendRepo := u.lendRepository.WithTx(tx)
	idempotencyRepo := u.idempotencyRepository.WithTx(tx)

	reserved, err := idempotencyRepo.ReserveKey(txCtx, repository.IdempotencyScopeLend, params.IdempotencyKey)
	if err != nil {
		slog.Error("failed to reserve idempotency key", "error", err.Error())
		return nil, entity.ErrorFailedLendProcess
	}

	if !reserved {
		response, err := idempotencyRepo.GetResponse(txCtx, repository.IdempotencyScopeLend, params.IdempotencyKey)
		if err != nil {
			slog.Error("failed to get idempotency response", "error", err.Error())
			return nil, entity.ErrorFailedLendProcess
		}

		var lend entity.Lend
		if err := json.Unmarshal(response, &lend); err != nil {
			slog.Error("failed to unmarshal", "error", err.Error())
			return nil, entity.ErrorFailedLendProcess
		}
		return &lend, nil
	}

	loan, err := loanRepo.GetLoanByIDForUpdate(txCtx, params.LoanID)
	if err != nil {
		slog.Error("failed get loan by id", "error", err.Error())
		return nil, entity.ErrorFailedLendProcess
	}

	if loan.Status != entity.StatusApproved {
		return nil, entity.ErrorLoanStatusIsNotApproved
	}

	invested, err := lendRepo.SumInvestedByLoanID(txCtx, params.LoanID)
	if err != nil {
		slog.Error("failed sum invested by loan id", "error", err.Error())
		return nil, entity.ErrorFailedLendProcess
	}

	totalInvested := invested + params.Amount
	if totalInvested > loan.Amount {
		return nil, entity.ErrorAmountExceedInvestableAmount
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
		slog.Error("failed insert invest", "error", err.Error())
		return nil, entity.ErrorFailedLendProcess
	}

	if totalInvested == loan.Amount {
		if !loan.Status.CanTransitionTo(entity.StatusInvested) {
			return nil, entity.ErrorInvalidLoanState
		}
		agreementLetterLink := fmt.Sprintf("/v1/agreements/loans/%d", params.LoanID)
		if err := loanRepo.UpdateLoanInvested(txCtx, params.LoanID, agreementLetterLink); err != nil {
			slog.Error("failed update loan invested", "error", err.Error())
			return nil, entity.ErrorFailedLendProcess
		}

		outboxRepo := u.outboxRepository.WithTx(tx)
		if err := u.enqueueAgreementEvents(txCtx, lendRepo, outboxRepo, loan); err != nil {
			slog.Error("failed enqueue agreement events", "error", err.Error())
			return nil, entity.ErrorFailedLendProcess
		}
	}

	lend.Duration = loan.Duration
	lend.ROI = loan.ROI

	response, err := json.Marshal(lend)
	if err != nil {
		slog.Error("failed to unmarshal", "error", err.Error())
		return nil, entity.ErrorFailedLendProcess
	}
	if err := idempotencyRepo.SaveResponse(txCtx, repository.IdempotencyScopeLend, params.IdempotencyKey, response); err != nil {
		slog.Error("failed save response", "error", err.Error())
		return nil, entity.ErrorFailedLendProcess
	}

	if err := tx.Commit(); err != nil {
		slog.Error("ailed to commit transaction", "error", err.Error())
		return nil, entity.ErrorFailedLendProcess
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
