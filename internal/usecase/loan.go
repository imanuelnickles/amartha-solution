package usecase

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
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

func (r DisburseLoadRequest) validate() error {
	if r.LoanID == 0 {
		return entity.ErrorLoanIDRequired
	}
	if r.StaffID == 0 {
		return entity.ErrorStaffIDRequired
	}
	if r.Image == nil {
		return entity.ErrorImageRequired
	}
	if r.DisbursementDate.IsZero() {
		return entity.ErrorDisbursementDateRequired
	}
	return nil
}

func (r SimulateLoanRequest) validate() error {
	if r.BorrowerID == 0 {
		return entity.ErrorBorrowerIDRequired
	}
	if r.Amount == 0 {
		return entity.ErrorAmountGreaterThanZero
	}
	if r.Duration == 0 {
		return entity.ErrorDurationGreaterThanZero
	}
	if r.Rate > 100 {
		return entity.ErrorRateOutOfRange
	}
	if r.Rate <= platformMarginPercent {
		return entity.ErrorRateBelowPlatformMargin
	}
	return nil
}

func (r ApproveProposedLoanRequest) validate() error {
	if r.LoanID == 0 {
		return entity.ErrorLoanIDRequired
	}
	if r.StaffID == 0 {
		return entity.ErrorStaffIDRequired
	}
	if r.Image == nil {
		return entity.ErrorImageRequired
	}
	if r.Date.IsZero() {
		return entity.ErrorDateRequired
	}
	return nil
}

func (r ProposeLoanRequest) validate() error {
	if r.IdempotencyKey == "" {
		return entity.ErrorIdempotencyKeyRequired
	}
	if r.BorrowerID == 0 {
		return entity.ErrorBorrowerIDRequired
	}
	if r.Amount == 0 {
		return entity.ErrorAmountGreaterThanZero
	}
	if r.Duration == 0 {
		return entity.ErrorDurationGreaterThanZero
	}
	if r.Rate > 100 {
		return entity.ErrorRateOutOfRange
	}
	if r.Rate <= platformMarginPercent {
		return entity.ErrorRateBelowPlatformMargin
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
	if err := params.validate(); err != nil {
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
	if err := params.validate(); err != nil {
		return nil, err
	}

	return u.proposeLoanIdempotent(ctx, params)
}

func (u *loanUsecase) proposeLoanIdempotent(ctx context.Context, params ProposeLoanRequest) (*entity.Loan, error) {
	txCtx, cancel := context.WithTimeout(ctx, proposeLoanTransactionTimeout)
	defer cancel()

	tx, err := u.transactor.BeginTxx(txCtx, nil)
	if err != nil {
		slog.Error("failed begin tx", "error", err.Error())
		return nil, entity.ErrorFailedProposeLoanProcess
	}
	defer tx.Rollback()

	idempotencyRepo := u.idempotencyRepository.WithTx(tx)
	loanRepo := u.loanRepository.WithTx(tx)

	reserved, err := idempotencyRepo.ReserveKey(txCtx, repository.IdempotencyScopeProposeLoan, params.IdempotencyKey)
	if err != nil {
		slog.Error("failed to reserve idempotency key", "error", err.Error())
		return nil, entity.ErrorFailedProposeLoanProcess
	}

	if !reserved {
		response, err := idempotencyRepo.GetResponse(txCtx, repository.IdempotencyScopeProposeLoan, params.IdempotencyKey)
		if err != nil {
			slog.Error("failed to get idempotent response", "error", err.Error())
			return nil, entity.ErrorFailedProposeLoanProcess
		}

		var loan entity.Loan
		if err := json.Unmarshal(response, &loan); err != nil {
			slog.Error("failed unmarshal", "error", err.Error())
			return nil, entity.ErrorFailedProposeLoanProcess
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
		slog.Error("failed to insert new loan", "error", err.Error())
		return nil, entity.ErrorFailedProposeLoanProcess
	}

	response, err := json.Marshal(loan)
	if err != nil {
		slog.Error("faled to marshal idempotent response", "error", err.Error())
		return nil, entity.ErrorFailedProposeLoanProcess
	}
	if err := idempotencyRepo.SaveResponse(txCtx, repository.IdempotencyScopeProposeLoan, params.IdempotencyKey, response); err != nil {
		slog.Error("failed to save idempotent response", "error", err.Error())
		return nil, entity.ErrorFailedProposeLoanProcess
	}

	if err := tx.Commit(); err != nil {
		slog.Error("failed commit tx", "error", err.Error())
		return nil, entity.ErrorFailedProposeLoanProcess
	}

	return loan, nil
}

func (u *loanUsecase) LoanStatus(ctx context.Context, loanID uint64) (*entity.Loan, error) {
	if loanID == 0 {
		return nil, entity.ErrorLoanIDRequired
	}

	loan, err := u.loanRepository.GetLoanByID(ctx, loanID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrorLoanNotFound
		}
		slog.Error("failed get loan", "error", err.Error())
		return nil, entity.ErrorFailedGetLoanStatus
	}

	return loan, nil
}

func (u *loanUsecase) ApproveProposedLoan(ctx context.Context, params ApproveProposedLoanRequest) error {
	if err := params.validate(); err != nil {
		return err
	}

	loan, err := u.loanRepository.GetLoanByID(ctx, params.LoanID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.ErrorLoanNotFound
		}
		slog.Error("failed to get loan", "error", err.Error())
		return entity.ErrorFailedApproveLoanProcess
	}

	if !loan.Status.CanTransitionTo(entity.StatusApproved) {
		return entity.ErrorInvalidLoanState
	}

	fileData, ext, err := readAndValidateFile(params.Image, allowedProofImageExtensions)
	if err != nil {
		slog.Error("read and validate file", "error", err.Error())
		return entity.ErrorFailedApproveLoanProcess
	}

	fileName := fmt.Sprintf("%d-%s.%s", params.LoanID, time.Now().Format("20060102"), ext)
	destinationPath := fmt.Sprintf("loans/%d/approval-proof", params.LoanID)

	if err := u.storageService.UploadImage(fileData, destinationPath, fileName); err != nil {
		slog.Error("failed to upload proof image", "error", err.Error())
		return entity.ErrorFailedApproveLoanProcess
	}

	proofImagePath := fmt.Sprintf("%s/%s", destinationPath, fileName)

	loan.StaffID = params.StaffID
	loan.StaffProofImagePath = proofImagePath
	loan.ApprovalDate = params.Date

	if err := u.loanRepository.UpdateLoanApprovalProof(ctx, loan); err != nil {
		slog.Error("failed update loan approval proof", "error", err.Error())
		return entity.ErrorFailedApproveLoanProcess
	}
	return nil
}

func (u *loanUsecase) DisburseInvestedLoan(ctx context.Context, params DisburseLoadRequest) error {
	if err := params.validate(); err != nil {
		return err
	}

	loan, err := u.loanRepository.GetLoanByID(ctx, params.LoanID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.ErrorLoanNotFound
		}
		slog.Error("failed to get loan", "error", err.Error())
		return entity.ErrorFailedDisburseLoanProcess
	}

	if !loan.Status.CanTransitionTo(entity.StatusDisbursed) {
		return entity.ErrorInvalidLoanState
	}

	if loan.StaffID != params.StaffID {
		return entity.ErrorDisburseStaffMismatch
	}

	fileData, ext, err := readAndValidateFile(params.Image, allowedDisbursementDocExtensions)
	if err != nil {
		slog.Error("read and validate file", "error", err.Error())
		return entity.ErrorFailedDisburseLoanProcess
	}

	fileName := fmt.Sprintf("%d-%s.%s", params.LoanID, time.Now().Format("20060102"), ext)
	destinationPath := fmt.Sprintf("loans/%d/disbursement", params.LoanID)

	if err := u.storageService.UploadImage(fileData, destinationPath, fileName); err != nil {
		slog.Error("failed to upload disbursement document", "error", err.Error())
		return entity.ErrorFailedDisburseLoanProcess
	}

	signaturePath := fmt.Sprintf("%s/%s", destinationPath, fileName)

	loan.BorrowerSignatureImagePath = signaturePath
	loan.DisbursementDate = params.DisbursementDate

	if err := u.loanRepository.UpdateLoanDisbursement(ctx, loan); err != nil {
		slog.Error("failed update loan disbursement", "error", err.Error())
		return entity.ErrorFailedDisburseLoanProcess
	}
	return nil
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
