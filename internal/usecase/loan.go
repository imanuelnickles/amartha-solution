package usecase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/imanuelnickles/amartha-solution/internal/entity"
	"github.com/imanuelnickles/amartha-solution/internal/repository"
	"github.com/imanuelnickles/amartha-solution/internal/storage"
)

var allowedProofImageExtensions = map[string]string{
	"image/jpeg": "jpg",
	"image/png":  "png",
}

type loanUsecase struct {
	loanRepository repository.LoanRepository
	storageService storage.Storage
}

type LoanUsecase interface {
	SimulateLoan(ctx context.Context, params SimulateLoanRequest) (SimulateLoanResult, error)
	ProposeLoan(ctx context.Context, params ProposeLoanRequest) (*entity.Loan, error)
	LoanStatus(ctx context.Context, loanID uint64) (*entity.Loan, error)
	ApproveProposedLoan(ctx context.Context, params ApproveProposedLoanRequest) error
}

func NewLoanUsecase(loanRepository repository.LoanRepository, storageService storage.Storage) LoanUsecase {
	return &loanUsecase{
		loanRepository: loanRepository,
		storageService: storageService,
	}
}

type SimulateLoanRequest struct {
	BorrowerID uint64
	Amount     uint64
	Rate       uint32
	Duration   uint32
}

type ProposeLoanRequest struct {
	BorrowerID  uint64
	Amount      uint64
	Rate        uint32
	Duration    uint32
	ProposeDate time.Time
}

type ApproveProposedLoanRequest struct {
	Image   *multipart.FileHeader
	LoanID  uint64
	StaffID uint64
	Date    string
}

func (r SimulateLoanRequest) Validate() error {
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

func (r ApproveProposedLoanRequest) Validate() error {
	if r.LoanID == 0 {
		return errors.New("loan_id is required")
	}
	if r.StaffID == 0 {
		return errors.New("staff_id is required")
	}
	if r.Image == nil {
		return errors.New("image is required")
	}
	if r.Date == "" {
		return errors.New("date is required")
	}
	return nil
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
	if r.ProposeDate.IsZero() {
		return errors.New("propose_date is required")
	}
	return nil
}

type SimulateLoanResult struct {
	MonthlyPayment  uint64
	TotalInterest   uint64
	PrincipalAmount uint64
	TotalPayment    uint64
}

func (u *loanUsecase) SimulateLoan(ctx context.Context, params SimulateLoanRequest) (SimulateLoanResult, error) {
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
		BorrowerID:  params.BorrowerID,
		Amount:      params.Amount,
		Rate:        params.Rate,
		Duration:    params.Duration,
		ProposeDate: params.ProposeDate,
		Status:      entity.StatusProposed,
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

func (u *loanUsecase) ApproveProposedLoan(ctx context.Context, params ApproveProposedLoanRequest) error {
	if err := params.Validate(); err != nil {
		return err
	}

	loan, err := u.loanRepository.GetLoanByID(ctx, params.LoanID)
	if err != nil {
		return fmt.Errorf("failed to get loan: %w", err)
	}

	if !loan.Status.CanTransitionTo(entity.StatusApproved) {
		return fmt.Errorf("cannot approve loan %d: status must be forward-only, current status is %q", params.LoanID, loan.Status)
	}

	file, err := params.Image.Open()
	if err != nil {
		return fmt.Errorf("failed to open proof image: %w", err)
	}
	defer file.Close()

	fileData, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("failed to read proof image: %w", err)
	}

	contentType := http.DetectContentType(fileData)
	ext, ok := allowedProofImageExtensions[contentType]
	if !ok {
		return fmt.Errorf("unsupported image type %q: only jpg, jpeg, and png are allowed", contentType)
	}

	fileName := fmt.Sprintf("%d-%s.%s", params.LoanID, time.Now().Format("20060102"), ext)
	destinationPath := fmt.Sprintf("loans/%d/approval-proof", params.LoanID)

	if err := u.storageService.UploadImage(fileData, destinationPath, fileName); err != nil {
		return fmt.Errorf("failed to upload proof image: %w", err)
	}

	proofImagePath := fmt.Sprintf("%s/%s", destinationPath, fileName)

	return u.loanRepository.UpdateLoanApprovalProof(ctx, params.StaffID, params.LoanID, proofImagePath)
}
