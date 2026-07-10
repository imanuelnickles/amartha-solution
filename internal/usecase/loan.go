package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/imanuelnickles/amartha-solution/internal/db"
	"github.com/imanuelnickles/amartha-solution/internal/entity"
	"github.com/imanuelnickles/amartha-solution/internal/repository"
	"github.com/imanuelnickles/amartha-solution/internal/storage"
)

const platformMarginPercent uint32 = 2

const proposeLoanTransactionTimeout = 5 * time.Second

var allowedProofImageExtensions = map[string]string{
	"image/jpeg": "jpg",
	"image/png":  "png",
}

var allowedDisbursementDocExtensions = map[string]string{
	"image/jpeg":      "jpg",
	"image/png":       "png",
	"application/pdf": "pdf",
}

type loanUsecase struct {
	loanRepository        repository.LoanRepository
	idempotencyRepository repository.IdempotencyRepository
	storageService        storage.Storage
	transactor            db.Transactor
}

type LoanUsecase interface {
	SimulateLoan(ctx context.Context, params SimulateLoanRequest) (SimulateLoanResult, error)
	ProposeLoan(ctx context.Context, params ProposeLoanRequest) (*entity.Loan, error)
	LoanStatus(ctx context.Context, loanID uint64) (*entity.Loan, error)
	ApproveProposedLoan(ctx context.Context, params ApproveProposedLoanRequest) error
	DisburseInvestedLoan(ctx context.Context, params DisburseLoadRequest) error
}

func NewLoanUsecase(loanRepository repository.LoanRepository, idempotencyRepository repository.IdempotencyRepository, storageService storage.Storage, transactor db.Transactor) LoanUsecase {
	return &loanUsecase{
		loanRepository:        loanRepository,
		idempotencyRepository: idempotencyRepository,
		storageService:        storageService,
		transactor:            transactor,
	}
}

type SimulateLoanRequest struct {
	BorrowerID uint64
	Amount     uint64
	Rate       uint32
	Duration   uint32
}

type ProposeLoanRequest struct {
	BorrowerID     uint64
	Amount         uint64
	Rate           uint32
	Duration       uint32
	IdempotencyKey string
}

type ApproveProposedLoanRequest struct {
	Image   *multipart.FileHeader
	LoanID  uint64
	StaffID uint64
	Date    time.Time
}

type DisburseLoadRequest struct {
	Image            *multipart.FileHeader
	LoanID           uint64
	StaffID          uint64
	DisbursementDate time.Time
}

func (r DisburseLoadRequest) Validate() error {
	if r.LoanID == 0 {
		return errors.New("loan_id is required")
	}
	if r.StaffID == 0 {
		return errors.New("staff_id is required")
	}
	if r.Image == nil {
		return errors.New("image is required")
	}
	if r.DisbursementDate.IsZero() {
		return errors.New("disbursement_date is required")
	}
	return nil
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
	if r.Rate <= platformMarginPercent {
		return fmt.Errorf("rate must be greater than the platform margin of %d%%", platformMarginPercent)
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
	if r.Date.IsZero() {
		return errors.New("date is required")
	}
	return nil
}

func (r ProposeLoanRequest) Validate() error {
	if r.IdempotencyKey == "" {
		return errors.New("idempotency key is required")
	}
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
	if r.Rate <= platformMarginPercent {
		return fmt.Errorf("rate must be greater than the platform margin of %d%%", platformMarginPercent)
	}
	return nil
}

type SimulateLoanResult struct {
	MonthlyPayment  float64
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
		MonthlyPayment:  float64(totalPayment) / float64(params.Duration),
		TotalInterest:   totalInterest,
		PrincipalAmount: params.Amount,
		TotalPayment:    totalPayment,
	}, nil
}

func (u *loanUsecase) ProposeLoan(ctx context.Context, params ProposeLoanRequest) (*entity.Loan, error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}

	return u.proposeLoanIdempotent(ctx, params)
}

func (u *loanUsecase) proposeLoanIdempotent(ctx context.Context, params ProposeLoanRequest) (*entity.Loan, error) {
	txCtx, cancel := context.WithTimeout(ctx, proposeLoanTransactionTimeout)
	defer cancel()

	tx, err := u.transactor.BeginTxx(txCtx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	idempotencyRepo := u.idempotencyRepository.WithTx(tx)
	loanRepo := u.loanRepository.WithTx(tx)

	reserved, err := idempotencyRepo.ReserveKey(txCtx, repository.IdempotencyScopeProposeLoan, params.IdempotencyKey)
	if err != nil {
		return nil, fmt.Errorf("failed to reserve idempotency key: %w", err)
	}

	if !reserved {
		response, err := idempotencyRepo.GetResponse(txCtx, repository.IdempotencyScopeProposeLoan, params.IdempotencyKey)
		if err != nil {
			return nil, fmt.Errorf("failed to get idempotent response: %w", err)
		}

		var loan entity.Loan
		if err := json.Unmarshal(response, &loan); err != nil {
			return nil, fmt.Errorf("failed to decode idempotent response: %w", err)
		}
		return &loan, nil
	}

	loan := &entity.Loan{
		BorrowerID: params.BorrowerID,
		Amount:     params.Amount,
		Rate:       params.Rate,
		ROI:        params.Rate - platformMarginPercent,
		Duration:   params.Duration,
		Status:     entity.StatusProposed,
	}
	if err := loanRepo.InsertNewLoan(txCtx, loan); err != nil {
		return nil, err
	}

	response, err := json.Marshal(loan)
	if err != nil {
		return nil, fmt.Errorf("failed to encode idempotent response: %w", err)
	}
	if err := idempotencyRepo.SaveResponse(txCtx, repository.IdempotencyScopeProposeLoan, params.IdempotencyKey, response); err != nil {
		return nil, fmt.Errorf("failed to save idempotent response: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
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

	fileData, ext, err := readAndValidateFile(params.Image, allowedProofImageExtensions)
	if err != nil {
		return err
	}

	fileName := fmt.Sprintf("%d-%s.%s", params.LoanID, time.Now().Format("20060102"), ext)
	destinationPath := fmt.Sprintf("loans/%d/approval-proof", params.LoanID)

	if err := u.storageService.UploadImage(fileData, destinationPath, fileName); err != nil {
		return fmt.Errorf("failed to upload proof image: %w", err)
	}

	proofImagePath := fmt.Sprintf("%s/%s", destinationPath, fileName)

	loan.StaffID = params.StaffID
	loan.StaffProofImagePath = proofImagePath
	loan.ApprovalDate = params.Date

	return u.loanRepository.UpdateLoanApprovalProof(ctx, loan)
}

func (u *loanUsecase) DisburseInvestedLoan(ctx context.Context, params DisburseLoadRequest) error {
	if err := params.Validate(); err != nil {
		return err
	}

	loan, err := u.loanRepository.GetLoanByID(ctx, params.LoanID)
	if err != nil {
		return fmt.Errorf("failed to get loan: %w", err)
	}

	if loan.StaffID != params.StaffID {
		return fmt.Errorf("staff_id that disburse loan not same")
	}

	if !loan.Status.CanTransitionTo(entity.StatusDisbursed) {
		return fmt.Errorf("cannot disburse loan %d: status must be forward-only, current status is %q", params.LoanID, loan.Status)
	}

	fileData, ext, err := readAndValidateFile(params.Image, allowedDisbursementDocExtensions)
	if err != nil {
		return err
	}

	fileName := fmt.Sprintf("%d-%s.%s", params.LoanID, time.Now().Format("20060102"), ext)
	destinationPath := fmt.Sprintf("loans/%d/disbursement", params.LoanID)

	if err := u.storageService.UploadImage(fileData, destinationPath, fileName); err != nil {
		return fmt.Errorf("failed to upload disbursement document: %w", err)
	}

	signaturePath := fmt.Sprintf("%s/%s", destinationPath, fileName)

	loan.BorrowerSignatureImagePath = signaturePath
	loan.DisbursementDate = params.DisbursementDate

	return u.loanRepository.UpdateLoanDisbursement(ctx, loan)
}

func readAndValidateFile(fileHeader *multipart.FileHeader, allowed map[string]string) (data []byte, ext string, err error) {
	file, err := fileHeader.Open()
	if err != nil {
		return nil, "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	data, err = io.ReadAll(file)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read file: %w", err)
	}

	contentType := http.DetectContentType(data)
	ext, ok := allowed[contentType]
	if !ok {
		return nil, "", fmt.Errorf("unsupported file type %q", contentType)
	}

	return data, ext, nil
}
