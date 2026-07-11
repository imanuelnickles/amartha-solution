package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/suite"

	"github.com/imanuelnickles/amartha-solution/internal/entity"
	"github.com/imanuelnickles/amartha-solution/internal/usecase"
	mock_repository "github.com/imanuelnickles/amartha-solution/tests/mock/repository"
)

type UserUsecaseTestSuite struct {
	suite.Suite
	mockTime    time.Time
	mockCtrl    *gomock.Controller
	userRepo    *mock_repository.MockUserRepository
	userUsecase usecase.UserUsecase
}

func TestUserUsecaseTestSuite(t *testing.T) {
	suite.Run(t, new(UserUsecaseTestSuite))
}

func (suite *UserUsecaseTestSuite) BeforeTest(string, string) {
	suite.mockTime = time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	suite.mockCtrl = gomock.NewController(suite.T())

	suite.userRepo = mock_repository.NewMockUserRepository(suite.mockCtrl)

	suite.userUsecase = usecase.NewUserUsecase(suite.userRepo)
}

func (suite *UserUsecaseTestSuite) AfterTest(string, string) {
	defer suite.mockCtrl.Finish()
}

func (suite *UserUsecaseTestSuite) TestCreateUser() {
	ctx := context.Background()
	req := usecase.CreateUserRequest{
		Email: "investor@example.com",
		Role:  entity.RoleInvestor,
	}

	testCases := []struct {
		title    string
		mockFunc func()
		wantErr  bool
		user     *entity.User
	}{
		{
			title: "failed to create user",
			mockFunc: func() {
				suite.userRepo.EXPECT().
					CreateUser(ctx, gomock.Any()).
					Times(1).
					Return(errors.New("error"))
			},
			wantErr: true,
			user:    nil,
		},
		{
			title: "success",
			mockFunc: func() {
				suite.userRepo.EXPECT().
					CreateUser(ctx, gomock.Any()).
					Times(1).
					DoAndReturn(func(_ context.Context, e *entity.User) error {
						e.ID = 1
						e.CreatedAt = suite.mockTime
						e.UpdatedAt = suite.mockTime
						return nil
					})
			},
			wantErr: false,
			user: &entity.User{
				ID:        1,
				Email:     req.Email,
				Role:      req.Role,
				CreatedAt: suite.mockTime,
				UpdatedAt: suite.mockTime,
			},
		},
	}

	for _, test := range testCases {
		suite.Run(test.title, func() {
			test.mockFunc()
			res, err := suite.userUsecase.CreateUser(ctx, req)
			suite.Equal(test.wantErr, err != nil)
			suite.Equal(test.user, res)
		})
	}
}

func (suite *UserUsecaseTestSuite) TestGetUser() {
	ctx := context.Background()
	userID := uint64(1)

	testCases := []struct {
		title    string
		mockFunc func()
		wantErr  bool
		user     *entity.User
	}{
		{
			title: "user not found",
			mockFunc: func() {
				suite.userRepo.EXPECT().
					GetUserByID(ctx, userID).
					Times(1).
					Return(nil, errors.New("error"))
			},
			wantErr: true,
			user:    nil,
		},
		{
			title: "success",
			mockFunc: func() {
				suite.userRepo.EXPECT().
					GetUserByID(ctx, userID).
					Times(1).
					Return(&entity.User{
						ID:    userID,
						Email: "investor@example.com",
						Role:  entity.RoleInvestor,
					}, nil)
			},
			wantErr: false,
			user: &entity.User{
				ID:    userID,
				Email: "investor@example.com",
				Role:  entity.RoleInvestor,
			},
		},
	}

	for _, test := range testCases {
		suite.Run(test.title, func() {
			test.mockFunc()
			res, err := suite.userUsecase.GetUser(ctx, userID)
			suite.Equal(test.wantErr, err != nil)
			suite.Equal(test.user, res)
		})
	}
}

func (suite *UserUsecaseTestSuite) TestCheckEligibility() {
	ctx := context.Background()
	userID := uint64(1)
	eligibleRoles := []entity.Role{entity.RoleInvestor}

	testCases := []struct {
		title    string
		mockFunc func()
		wantErr  bool
	}{
		{
			title: "failed to fetch user",
			mockFunc: func() {
				suite.userRepo.EXPECT().
					GetUserByID(ctx, userID).
					Times(1).
					Return(nil, errors.New("error"))
			},
			wantErr: true,
		},
		{
			title: "user is not eligible",
			mockFunc: func() {
				suite.userRepo.EXPECT().
					GetUserByID(ctx, userID).
					Times(1).
					Return(&entity.User{ID: userID, Role: entity.RoleBorrower}, nil)
			},
			wantErr: true,
		},
		{
			title: "eligible",
			mockFunc: func() {
				suite.userRepo.EXPECT().
					GetUserByID(ctx, userID).
					Times(1).
					Return(&entity.User{ID: userID, Role: entity.RoleInvestor}, nil)
			},
			wantErr: false,
		},
	}

	for _, test := range testCases {
		suite.Run(test.title, func() {
			test.mockFunc()
			err := suite.userUsecase.CheckEligibility(ctx, userID, eligibleRoles)
			suite.Equal(test.wantErr, err != nil)
		})
	}
}
