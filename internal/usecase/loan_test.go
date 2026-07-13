package usecase_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"mime/multipart"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/golang/mock/gomock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/suite"

	"github.com/imanuelnickles/amartha-solution/internal/entity"
	"github.com/imanuelnickles/amartha-solution/internal/repository"
	"github.com/imanuelnickles/amartha-solution/internal/usecase"
	mock_db "github.com/imanuelnickles/amartha-solution/tests/mock/db"
	mock_repository "github.com/imanuelnickles/amartha-solution/tests/mock/repository"
	mock_storage "github.com/imanuelnickles/amartha-solution/tests/mock/storage"
)

var textContent = []byte("just some plain text content")

func (suite *LoanUsecaseTestSuite) pngContent() []byte {
	buf := &bytes.Buffer{}
	err := png.Encode(buf, image.NewRGBA(image.Rect(0, 0, 1, 1)))
	suite.Require().NoError(err)
	return buf.Bytes()
}

func (suite *LoanUsecaseTestSuite) makeFileHeader(content []byte) *multipart.FileHeader {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "upload")
	suite.Require().NoError(err)
	_, err = part.Write(content)
	suite.Require().NoError(err)
	suite.Require().NoError(writer.Close())

	reader := multipart.NewReader(body, writer.Boundary())
	form, err := reader.ReadForm(int64(len(content)) + 1024)
	suite.Require().NoError(err)

	return form.File["file"][0]
}

type LoanUsecaseTestSuite struct {
	suite.Suite
	mockCtrl        *gomock.Controller
	loanRepo        *mock_repository.MockLoanRepository
	idempotencyRepo *mock_repository.MockIdempotencyRepository
	storage         *mock_storage.MockStorage
	transactor      *mock_db.MockTransactor

	sqlDB   *sqlx.DB
	sqlMock sqlmock.Sqlmock

	loanUsecase usecase.LoanUsecase
}

func TestLoanUsecaseTestSuite(t *testing.T) {
	suite.Run(t, new(LoanUsecaseTestSuite))
}

func (suite *LoanUsecaseTestSuite) BeforeTest(string, string) {
	suite.mockCtrl = gomock.NewController(suite.T())

	suite.loanRepo = mock_repository.NewMockLoanRepository(suite.mockCtrl)
	suite.idempotencyRepo = mock_repository.NewMockIdempotencyRepository(suite.mockCtrl)
	suite.storage = mock_storage.NewMockStorage(suite.mockCtrl)
	suite.transactor = mock_db.NewMockTransactor(suite.mockCtrl)

	db, sqlMock, err := sqlmock.New()
	suite.Require().NoError(err)
	suite.sqlDB = sqlx.NewDb(db, "sqlmock")
	suite.sqlMock = sqlMock

	suite.loanUsecase = usecase.NewLoanUsecase(
		suite.loanRepo,
		suite.idempotencyRepo,
		suite.storage,
		suite.transactor,
	)
}

func (suite *LoanUsecaseTestSuite) AfterTest(string, string) {
	suite.sqlDB.Close()
	suite.mockCtrl.Finish()
}

func (suite *LoanUsecaseTestSuite) beginTx() *sqlx.Tx {
	suite.sqlMock.ExpectBegin()
	tx, err := suite.sqlDB.BeginTxx(context.Background(), nil)
	suite.Require().NoError(err)
	return tx
}

func (suite *LoanUsecaseTestSuite) TestSimulateLoan() {
	ctx := context.Background()

	testCases := []struct {
		title    string
		params   usecase.SimulateLoanRequest
		wantErr  bool
		expected usecase.SimulateLoanResult
	}{
		{
			title: "invalid rate below platform margin",
			params: usecase.SimulateLoanRequest{
				BorrowerID: 1,
				Amount:     1000000,
				Rate:       1,
				Duration:   6,
			},
			wantErr: true,
		},
		{
			title: "success",
			params: usecase.SimulateLoanRequest{
				BorrowerID: 1,
				Amount:     1000000,
				Rate:       10,
				Duration:   6,
			},
			wantErr: false,
			expected: usecase.SimulateLoanResult{
				MonthlyPayment:  175000,
				TotalInterest:   50000,
				PrincipalAmount: 1000000,
				TotalPayment:    1050000,
			},
		},
	}

	for _, test := range testCases {
		suite.Run(test.title, func() {
			res, err := suite.loanUsecase.SimulateLoan(ctx, test.params)
			suite.Equal(test.wantErr, err != nil)
			suite.Equal(test.expected, res)
		})
	}
}

func (suite *LoanUsecaseTestSuite) TestProposeLoan() {
	ctx := context.Background()
	key := "xyz"
	params := usecase.ProposeLoanRequest{
		BorrowerID:     123,
		Amount:         1000000,
		Rate:           10,
		Duration:       6,
		IdempotencyKey: key,
	}

	storedLoan := entity.Loan{
		ID:         7,
		BorrowerID: 123,
		Amount:     1000000,
		Rate:       10,
		ROI:        8,
		Duration:   6,
		Status:     entity.StatusProposed,
	}
	storedResponse, err := json.Marshal(storedLoan)
	suite.Require().NoError(err)

	testCases := []struct {
		title    string
		params   usecase.ProposeLoanRequest
		mockFunc func()
		wantErr  bool
		loan     *entity.Loan
	}{
		{
			title:    "idempotency key is required",
			params:   usecase.ProposeLoanRequest{BorrowerID: 123, Amount: 1000000, Rate: 10, Duration: 6},
			mockFunc: func() {},
			wantErr:  true,
			loan:     nil,
		},
		{
			title:  "failed to reserve idempotency key",
			params: params,
			mockFunc: func() {
				tx := suite.beginTx()
				suite.transactor.EXPECT().BeginTxx(gomock.Any(), gomock.Any()).Return(tx, nil)
				suite.idempotencyRepo.EXPECT().WithTx(gomock.Any()).Return(suite.idempotencyRepo)
				suite.loanRepo.EXPECT().WithTx(gomock.Any()).Return(suite.loanRepo)
				suite.idempotencyRepo.EXPECT().
					ReserveKey(gomock.Any(), repository.IdempotencyScopeProposeLoan, key).
					Return(false, errors.New("error"))
				suite.sqlMock.ExpectRollback()
			},
			wantErr: true,
			loan:    nil,
		},
		{
			title:  "duplicate returns stored response",
			params: params,
			mockFunc: func() {
				tx := suite.beginTx()
				suite.transactor.EXPECT().BeginTxx(gomock.Any(), gomock.Any()).Return(tx, nil)
				suite.idempotencyRepo.EXPECT().WithTx(gomock.Any()).Return(suite.idempotencyRepo)
				suite.loanRepo.EXPECT().WithTx(gomock.Any()).Return(suite.loanRepo)
				suite.idempotencyRepo.EXPECT().
					ReserveKey(gomock.Any(), repository.IdempotencyScopeProposeLoan, key).
					Return(false, nil)
				suite.idempotencyRepo.EXPECT().
					GetResponse(gomock.Any(), repository.IdempotencyScopeProposeLoan, key).
					Return(storedResponse, nil)
				suite.sqlMock.ExpectRollback()
			},
			wantErr: false,
			loan:    &storedLoan,
		},
		{
			title:  "failed to insert loan",
			params: params,
			mockFunc: func() {
				tx := suite.beginTx()
				suite.transactor.EXPECT().BeginTxx(gomock.Any(), gomock.Any()).Return(tx, nil)
				suite.idempotencyRepo.EXPECT().WithTx(gomock.Any()).Return(suite.idempotencyRepo)
				suite.loanRepo.EXPECT().WithTx(gomock.Any()).Return(suite.loanRepo)
				suite.idempotencyRepo.EXPECT().
					ReserveKey(gomock.Any(), repository.IdempotencyScopeProposeLoan, key).
					Return(true, nil)
				suite.loanRepo.EXPECT().
					InsertNewLoan(gomock.Any(), gomock.Any()).
					Return(errors.New("error"))
				suite.sqlMock.ExpectRollback()
			},
			wantErr: true,
			loan:    nil,
		},
		{
			title:  "success",
			params: params,
			mockFunc: func() {
				tx := suite.beginTx()
				suite.transactor.EXPECT().BeginTxx(gomock.Any(), gomock.Any()).Return(tx, nil)
				suite.idempotencyRepo.EXPECT().WithTx(gomock.Any()).Return(suite.idempotencyRepo)
				suite.loanRepo.EXPECT().WithTx(gomock.Any()).Return(suite.loanRepo)
				suite.idempotencyRepo.EXPECT().
					ReserveKey(gomock.Any(), repository.IdempotencyScopeProposeLoan, key).
					Return(true, nil)
				suite.loanRepo.EXPECT().
					InsertNewLoan(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, e *entity.Loan) error {
						e.ID = 1
						return nil
					})
				suite.idempotencyRepo.EXPECT().
					SaveResponse(gomock.Any(), repository.IdempotencyScopeProposeLoan, key, gomock.Any()).
					Return(nil)
				suite.sqlMock.ExpectCommit()
			},
			wantErr: false,
			loan: &entity.Loan{
				ID:         1,
				BorrowerID: 123,
				Amount:     1000000,
				Rate:       10,
				ROI:        8,
				Duration:   6,
				Status:     entity.StatusProposed,
			},
		},
	}

	for _, test := range testCases {
		suite.Run(test.title, func() {
			test.mockFunc()
			res, err := suite.loanUsecase.ProposeLoan(ctx, test.params)
			suite.Equal(test.wantErr, err != nil)
			suite.Equal(test.loan, res)
			suite.NoError(suite.sqlMock.ExpectationsWereMet())
		})
	}
}

func (suite *LoanUsecaseTestSuite) TestLoanStatus() {
	ctx := context.Background()

	storedLoan := &entity.Loan{
		ID:                  7,
		BorrowerID:          123,
		Amount:              1000000,
		Rate:                10,
		ROI:                 8,
		Duration:            6,
		Status:              entity.StatusInvested,
		AgreementLetterLink: "/v1/agreements/loans/7",
	}

	testCases := []struct {
		title    string
		loanID   uint64
		mockFunc func()
		wantErr  error
		loan     *entity.Loan
	}{
		{
			title:    "loan_id is required",
			loanID:   0,
			mockFunc: func() {},
			wantErr:  entity.ErrorLoanIDRequired,
			loan:     nil,
		},
		{
			title:  "loan not found",
			loanID: 7,
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(nil, sql.ErrNoRows)
			},
			wantErr: entity.ErrorLoanNotFound,
			loan:    nil,
		},
		{
			title:  "failed to get loan",
			loanID: 7,
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(nil, errors.New("error"))
			},
			wantErr: entity.ErrorFailedGetLoanStatus,
			loan:    nil,
		},
		{
			title:  "success",
			loanID: 7,
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(storedLoan, nil)
			},
			wantErr: nil,
			loan:    storedLoan,
		},
	}

	for _, test := range testCases {
		suite.Run(test.title, func() {
			test.mockFunc()
			res, err := suite.loanUsecase.LoanStatus(ctx, test.loanID)
			suite.Equal(test.wantErr, err)
			suite.Equal(test.loan, res)
		})
	}
}

func (suite *LoanUsecaseTestSuite) TestApproveProposedLoan() {
	ctx := context.Background()
	approvalDate := time.Date(2026, 7, 11, 0, 0, 0, 0, time.UTC)

	validParams := func() usecase.ApproveProposedLoanRequest {
		return usecase.ApproveProposedLoanRequest{
			Image:   suite.makeFileHeader(suite.pngContent()),
			LoanID:  7,
			StaffID: 42,
			Date:    approvalDate,
		}
	}

	testCases := []struct {
		title    string
		params   usecase.ApproveProposedLoanRequest
		mockFunc func()
		wantErr  bool
	}{
		{
			title:    "invalid request",
			params:   usecase.ApproveProposedLoanRequest{},
			mockFunc: func() {},
			wantErr:  true,
		},
		{
			title:  "failed to get loan",
			params: validParams(),
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(nil, errors.New("error"))
			},
			wantErr: true,
		},
		{
			title:  "invalid status transition",
			params: validParams(),
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(&entity.Loan{ID: 7, Status: entity.StatusDisbursed}, nil)
			},
			wantErr: true,
		},
		{
			title: "unsupported file type",
			params: usecase.ApproveProposedLoanRequest{
				Image:   suite.makeFileHeader(textContent),
				LoanID:  7,
				StaffID: 42,
				Date:    approvalDate,
			},
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(&entity.Loan{ID: 7, Status: entity.StatusProposed}, nil)
			},
			wantErr: true,
		},
		{
			title:  "failed to upload proof image",
			params: validParams(),
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(&entity.Loan{ID: 7, Status: entity.StatusProposed}, nil)
				suite.storage.EXPECT().
					UploadImage(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(errors.New("error"))
			},
			wantErr: true,
		},
		{
			title:  "failed to update loan",
			params: validParams(),
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(&entity.Loan{ID: 7, Status: entity.StatusProposed}, nil)
				suite.storage.EXPECT().
					UploadImage(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(nil)
				suite.loanRepo.EXPECT().
					UpdateLoanApprovalProof(gomock.Any(), gomock.Any()).
					Return(errors.New("error"))
			},
			wantErr: true,
		},
		{
			title:  "success",
			params: validParams(),
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(&entity.Loan{ID: 7, Status: entity.StatusProposed}, nil)
				suite.storage.EXPECT().
					UploadImage(gomock.Any(), "loans/7/approval-proof", gomock.Any()).
					Return(nil)
				suite.loanRepo.EXPECT().
					UpdateLoanApprovalProof(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, e *entity.Loan) error {
						suite.Equal(uint64(42), e.StaffID)
						suite.Equal(approvalDate, e.ApprovalDate)
						suite.NotEmpty(e.StaffProofImagePath)
						return nil
					})
			},
			wantErr: false,
		},
	}

	for _, test := range testCases {
		suite.Run(test.title, func() {
			test.mockFunc()
			err := suite.loanUsecase.ApproveProposedLoan(ctx, test.params)
			suite.Equal(test.wantErr, err != nil)
		})
	}
}

func (suite *LoanUsecaseTestSuite) TestDisburseInvestedLoan() {
	ctx := context.Background()
	disbursementDate := time.Date(2026, 7, 11, 0, 0, 0, 0, time.UTC)

	validParams := func() usecase.DisburseLoadRequest {
		return usecase.DisburseLoadRequest{
			Image:            suite.makeFileHeader(suite.pngContent()),
			LoanID:           7,
			StaffID:          42,
			DisbursementDate: disbursementDate,
		}
	}

	testCases := []struct {
		title    string
		params   usecase.DisburseLoadRequest
		mockFunc func()
		wantErr  bool
	}{
		{
			title:    "invalid request",
			params:   usecase.DisburseLoadRequest{},
			mockFunc: func() {},
			wantErr:  true,
		},
		{
			title:  "failed to get loan",
			params: validParams(),
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(nil, errors.New("error"))
			},
			wantErr: true,
		},
		{
			title:  "staff mismatch",
			params: validParams(),
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(&entity.Loan{ID: 7, StaffID: 99, Status: entity.StatusInvested}, nil)
			},
			wantErr: true,
		},
		{
			title:  "invalid status transition",
			params: validParams(),
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(&entity.Loan{ID: 7, StaffID: 42, Status: entity.StatusProposed}, nil)
			},
			wantErr: true,
		},
		{
			title: "unsupported file type",
			params: usecase.DisburseLoadRequest{
				Image:            suite.makeFileHeader(textContent),
				LoanID:           7,
				StaffID:          42,
				DisbursementDate: disbursementDate,
			},
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(&entity.Loan{ID: 7, StaffID: 42, Status: entity.StatusInvested}, nil)
			},
			wantErr: true,
		},
		{
			title:  "failed to upload disbursement document",
			params: validParams(),
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(&entity.Loan{ID: 7, StaffID: 42, Status: entity.StatusInvested}, nil)
				suite.storage.EXPECT().
					UploadImage(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(errors.New("error"))
			},
			wantErr: true,
		},
		{
			title:  "failed to update loan",
			params: validParams(),
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(&entity.Loan{ID: 7, StaffID: 42, Status: entity.StatusInvested}, nil)
				suite.storage.EXPECT().
					UploadImage(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(nil)
				suite.loanRepo.EXPECT().
					UpdateLoanDisbursement(gomock.Any(), gomock.Any()).
					Return(errors.New("error"))
			},
			wantErr: true,
		},
		{
			title:  "success",
			params: validParams(),
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(gomock.Any(), uint64(7)).
					Return(&entity.Loan{ID: 7, StaffID: 42, Status: entity.StatusInvested}, nil)
				suite.storage.EXPECT().
					UploadImage(gomock.Any(), "loans/7/disbursement", gomock.Any()).
					Return(nil)
				suite.loanRepo.EXPECT().
					UpdateLoanDisbursement(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, e *entity.Loan) error {
						suite.Equal(disbursementDate, e.DisbursementDate)
						suite.NotEmpty(e.BorrowerSignatureImagePath)
						return nil
					})
			},
			wantErr: false,
		},
	}

	for _, test := range testCases {
		suite.Run(test.title, func() {
			test.mockFunc()
			err := suite.loanUsecase.DisburseInvestedLoan(ctx, test.params)
			suite.Equal(test.wantErr, err != nil)
		})
	}
}
