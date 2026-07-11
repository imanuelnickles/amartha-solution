package usecase_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/golang/mock/gomock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/suite"

	"github.com/imanuelnickles/amartha-solution/internal/entity"
	"github.com/imanuelnickles/amartha-solution/internal/repository"
	"github.com/imanuelnickles/amartha-solution/internal/usecase"
	mock_db "github.com/imanuelnickles/amartha-solution/tests/mock/db"
	mock_repository "github.com/imanuelnickles/amartha-solution/tests/mock/repository"
)

type LendUsecaseTestSuite struct {
	suite.Suite
	mockCtrl        *gomock.Controller
	lendRepo        *mock_repository.MockLendRepository
	loanRepo        *mock_repository.MockLoanRepository
	outboxRepo      *mock_repository.MockOutboxRepository
	idempotencyRepo *mock_repository.MockIdempotencyRepository
	transactor      *mock_db.MockTransactor

	sqlDB   *sqlx.DB
	sqlMock sqlmock.Sqlmock

	lendUsecase usecase.LendUsecase
}

func TestLendUsecaseTestSuite(t *testing.T) {
	suite.Run(t, new(LendUsecaseTestSuite))
}

func (suite *LendUsecaseTestSuite) BeforeTest(string, string) {
	suite.mockCtrl = gomock.NewController(suite.T())

	suite.lendRepo = mock_repository.NewMockLendRepository(suite.mockCtrl)
	suite.loanRepo = mock_repository.NewMockLoanRepository(suite.mockCtrl)
	suite.outboxRepo = mock_repository.NewMockOutboxRepository(suite.mockCtrl)
	suite.idempotencyRepo = mock_repository.NewMockIdempotencyRepository(suite.mockCtrl)
	suite.transactor = mock_db.NewMockTransactor(suite.mockCtrl)

	db, sqlMock, err := sqlmock.New()
	suite.Require().NoError(err)
	suite.sqlDB = sqlx.NewDb(db, "sqlmock")
	suite.sqlMock = sqlMock

	suite.lendUsecase = usecase.NewLendUsecase(
		suite.lendRepo,
		suite.loanRepo,
		suite.outboxRepo,
		suite.idempotencyRepo,
		suite.transactor,
	)
}

func (suite *LendUsecaseTestSuite) AfterTest(string, string) {
	suite.sqlDB.Close()
	suite.mockCtrl.Finish()
}

func (suite *LendUsecaseTestSuite) beginTx() *sqlx.Tx {
	suite.sqlMock.ExpectBegin()
	tx, err := suite.sqlDB.BeginTxx(context.Background(), nil)
	suite.Require().NoError(err)
	return tx
}

func (suite *LendUsecaseTestSuite) TestSimulateLend() {
	ctx := context.Background()
	loanID := uint64(10)

	testCases := []struct {
		title    string
		params   usecase.SimulateLendRequest
		mockFunc func()
		wantErr  bool
		expected usecase.SimulateLendResult
	}{
		{
			title:    "amount is zero",
			params:   usecase.SimulateLendRequest{InvestorID: 1, LoanID: loanID, Amount: 0},
			mockFunc: func() {},
			wantErr:  true,
		},
		{
			title:  "loan is not approved",
			params: usecase.SimulateLendRequest{InvestorID: 1, LoanID: loanID, Amount: 1000000},
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(ctx, loanID).
					Return(&entity.Loan{ID: loanID, Status: entity.StatusProposed}, nil)
			},
			wantErr: true,
		},
		{
			title:  "success",
			params: usecase.SimulateLendRequest{InvestorID: 1, LoanID: loanID, Amount: 1000000},
			mockFunc: func() {
				suite.loanRepo.EXPECT().
					GetLoanByID(ctx, loanID).
					Return(&entity.Loan{
						ID:       loanID,
						Amount:   10000000,
						ROI:      10,
						Duration: 6,
						Status:   entity.StatusApproved,
					}, nil)
			},
			wantErr: false,
			expected: usecase.SimulateLendResult{
				TotalProfit: 50000,
				TotalEquity: 1050000,
				Duration:    6,
				ROI:         10,
			},
		},
	}

	for _, test := range testCases {
		suite.Run(test.title, func() {
			test.mockFunc()
			res, err := suite.lendUsecase.SimulateLend(ctx, test.params)
			suite.Equal(test.wantErr, err != nil)
			suite.Equal(test.expected, res)
		})
	}
}

func (suite *LendUsecaseTestSuite) TestLend() {
	ctx := context.Background()
	key := "xyz"
	loanID := uint64(10)
	investorID := uint64(123)
	params := usecase.LendRequest{
		InvestorID:     investorID,
		LoanID:         loanID,
		Amount:         1000000,
		IdempotencyKey: key,
	}

	approvedLoan := &entity.Loan{
		ID:       loanID,
		Amount:   10000000,
		ROI:      10,
		Duration: 6,
		Status:   entity.StatusApproved,
	}

	// The lend a duplicate request would replay from storage.
	storedLend := entity.Lend{
		InvestorID:  investorID,
		LoanID:      loanID,
		Amount:      1000000,
		Duration:    6,
		ROI:         10,
		TotalProfit: 50000,
		TotalEquity: 1050000,
	}
	storedResponse, err := json.Marshal(storedLend)
	suite.Require().NoError(err)

	testCases := []struct {
		title    string
		params   usecase.LendRequest
		mockFunc func()
		wantErr  bool
		lend     *entity.Lend
	}{
		{
			title:    "idempotency key is required",
			params:   usecase.LendRequest{InvestorID: investorID, LoanID: loanID, Amount: 1000000},
			mockFunc: func() {},
			wantErr:  true,
			lend:     nil,
		},
		{
			title:  "failed to reserve idempotency key",
			params: params,
			mockFunc: func() {
				tx := suite.beginTx()
				suite.transactor.EXPECT().BeginTxx(gomock.Any(), gomock.Any()).Return(tx, nil)
				suite.loanRepo.EXPECT().WithTx(gomock.Any()).Return(suite.loanRepo)
				suite.lendRepo.EXPECT().WithTx(gomock.Any()).Return(suite.lendRepo)
				suite.idempotencyRepo.EXPECT().WithTx(gomock.Any()).Return(suite.idempotencyRepo)
				suite.idempotencyRepo.EXPECT().
					ReserveKey(gomock.Any(), repository.IdempotencyScopeLend, key).
					Return(false, errors.New("error"))
				suite.sqlMock.ExpectRollback()
			},
			wantErr: true,
			lend:    nil,
		},
		{
			title:  "duplicate returns stored response",
			params: params,
			mockFunc: func() {
				tx := suite.beginTx()
				suite.transactor.EXPECT().BeginTxx(gomock.Any(), gomock.Any()).Return(tx, nil)
				suite.loanRepo.EXPECT().WithTx(gomock.Any()).Return(suite.loanRepo)
				suite.lendRepo.EXPECT().WithTx(gomock.Any()).Return(suite.lendRepo)
				suite.idempotencyRepo.EXPECT().WithTx(gomock.Any()).Return(suite.idempotencyRepo)
				suite.idempotencyRepo.EXPECT().
					ReserveKey(gomock.Any(), repository.IdempotencyScopeLend, key).
					Return(false, nil)
				suite.idempotencyRepo.EXPECT().
					GetResponse(gomock.Any(), repository.IdempotencyScopeLend, key).
					Return(storedResponse, nil)
				suite.sqlMock.ExpectRollback()
			},
			wantErr: false,
			lend:    &storedLend,
		},
		{
			title:  "loan is not approved",
			params: params,
			mockFunc: func() {
				tx := suite.beginTx()
				suite.transactor.EXPECT().BeginTxx(gomock.Any(), gomock.Any()).Return(tx, nil)
				suite.loanRepo.EXPECT().WithTx(gomock.Any()).Return(suite.loanRepo)
				suite.lendRepo.EXPECT().WithTx(gomock.Any()).Return(suite.lendRepo)
				suite.idempotencyRepo.EXPECT().WithTx(gomock.Any()).Return(suite.idempotencyRepo)
				suite.idempotencyRepo.EXPECT().
					ReserveKey(gomock.Any(), repository.IdempotencyScopeLend, key).
					Return(true, nil)
				suite.loanRepo.EXPECT().
					GetLoanByIDForUpdate(gomock.Any(), loanID).
					Return(&entity.Loan{ID: loanID, Status: entity.StatusProposed}, nil)
				suite.sqlMock.ExpectRollback()
			},
			wantErr: true,
			lend:    nil,
		},
		{
			title:  "success partial investment",
			params: params,
			mockFunc: func() {
				tx := suite.beginTx()
				suite.transactor.EXPECT().BeginTxx(gomock.Any(), gomock.Any()).Return(tx, nil)
				suite.loanRepo.EXPECT().WithTx(gomock.Any()).Return(suite.loanRepo)
				suite.lendRepo.EXPECT().WithTx(gomock.Any()).Return(suite.lendRepo)
				suite.idempotencyRepo.EXPECT().WithTx(gomock.Any()).Return(suite.idempotencyRepo)
				suite.idempotencyRepo.EXPECT().
					ReserveKey(gomock.Any(), repository.IdempotencyScopeLend, key).
					Return(true, nil)
				suite.loanRepo.EXPECT().
					GetLoanByIDForUpdate(gomock.Any(), loanID).
					Return(approvedLoan, nil)
				suite.lendRepo.EXPECT().
					SumInvestedByLoanID(gomock.Any(), loanID).
					Return(uint64(0), nil)
				suite.lendRepo.EXPECT().
					InsertInvest(gomock.Any(), gomock.Any()).
					Return(nil)
				suite.idempotencyRepo.EXPECT().
					SaveResponse(gomock.Any(), repository.IdempotencyScopeLend, key, gomock.Any()).
					Return(nil)
				suite.sqlMock.ExpectCommit()
			},
			wantErr: false,
			lend: &entity.Lend{
				InvestorID:  investorID,
				LoanID:      loanID,
				Amount:      1000000,
				Duration:    6,
				ROI:         10,
				TotalProfit: 50000,
				TotalEquity: 1050000,
			},
		},
	}

	for _, test := range testCases {
		suite.Run(test.title, func() {
			test.mockFunc()
			res, err := suite.lendUsecase.Lend(ctx, test.params)
			suite.Equal(test.wantErr, err != nil)
			suite.Equal(test.lend, res)
			suite.NoError(suite.sqlMock.ExpectationsWereMet())
		})
	}
}
