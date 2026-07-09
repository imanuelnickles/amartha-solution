package usecase

import (
	"context"
	"errors"

	"github.com/imanuelnickles/amartha-solution/internal/entity"
	"github.com/imanuelnickles/amartha-solution/internal/repository"
)

type loanUsecase struct {
	loanRepository repository.LoanRepository
}

type LoanUsecase interface {
	SimulateLoan(ctx context.Context, params ProposeLoanRequest) (SimulateLoanResult, error)
	ProposeLoan(ctx context.Context, params ProposeLoanRequest) (*entity.Loan, error)
	LoanStatus(ctx context.Context, loanID uint64) (*entity.Loan, error)
}

func NewLoanUsecase(loanRepository repository.LoanRepository) LoanUsecase {
	return &loanUsecase{
		loanRepository: loanRepository,
	}
}

type ProposeLoanRequest struct {
	BorrowerID uint64
	Amount     uint64
	Rate       uint32
	Duration   uint32
}

func (r ProposeLoanRequest) Validate() error {
	if r.BorrowerID == 0 {
		return errors.New("borrower_id is required")
	}
	if r.Amount == 0 {
		return errors.New("amount must be greater than zero")
	}
	if r.Duration == 0 {
		return errors.New("duration must be greater than zero")
	}
	if r.Rate > 100 {
		return errors.New("rate must be between 0 and 100")
	}
	return nil
}

type SimulateLoanResult struct {
	MonthlyPayment  uint64
	TotalInterest   uint64
	PrincipalAmount uint64
	TotalPayment    uint64
}

func (u *loanUsecase) SimulateLoan(ctx context.Context, params ProposeLoanRequest) (SimulateLoanResult, error) {
	if err := params.Validate(); err != nil {
		return SimulateLoanResult{}, err
	}

	totalInterest := params.Amount * uint64(params.Rate) * uint64(params.Duration) / 100 / 12
	totalPayment := params.Amount + totalInterest

	return SimulateLoanResult{
		MonthlyPayment:  totalPayment / uint64(params.Duration),
		TotalInterest:   totalInterest,
		PrincipalAmount: params.Amount,
		TotalPayment:    totalPayment,
	}, nil
}

func (u *loanUsecase) ProposeLoan(ctx context.Context, params ProposeLoanRequest) (*entity.Loan, error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}

	loan := &entity.Loan{
		BorrowerID: params.BorrowerID,
		Amount:     params.Amount,
		Rate:       params.Rate,
		Duration:   params.Duration,
		Status:     entity.StatusProposed,
	}
	if err := u.loanRepository.InsertNewLoan(ctx, loan); err != nil {
		return nil, err
	}
	return loan, nil
}

func (u *loanUsecase) LoanStatus(ctx context.Context, loanID uint64) (*entity.Loan, error) {
	if loanID == 0 {
		return nil, errors.New("loan_id is required")
	}

	loan, err := u.loanRepository.GetLoanByID(ctx, loanID)
	if err != nil {
		return nil, err
	}

	return loan, nil
}
