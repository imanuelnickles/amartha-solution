package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/imanuelnickles/amartha-solution/internal/entity"
	"github.com/imanuelnickles/amartha-solution/internal/repository"
)

type userUsecase struct {
	userRepository repository.UserRepository
}

type UserUsecase interface {
	CheckEligibility(ctx context.Context, userID uint64, eligibleRoles []entity.Role) error
	CreateUser(ctx context.Context, req CreateUserRequest) (*entity.User, error)
	GetUser(ctx context.Context, userID uint64) (*entity.User, error)
}

type CreateUserRequest struct {
	Email string
	Role  entity.Role
}

func NewUserUsecase(userRepository repository.UserRepository) UserUsecase {
	return &userUsecase{userRepository: userRepository}
}

func (u *userUsecase) CreateUser(ctx context.Context, req CreateUserRequest) (*entity.User, error) {
	user := &entity.User{
		Email: req.Email,
		Role:  req.Role,
	}

	if err := u.userRepository.CreateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (u *userUsecase) GetUser(ctx context.Context, userID uint64) (*entity.User, error) {
	user, err := u.userRepository.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

func (u *userUsecase) CheckEligibility(ctx context.Context, userID uint64, eligibleRoles []entity.Role) error {
	user, err := u.userRepository.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	if !entity.IsEligibleRole(user.Role, eligibleRoles) {
		return errors.New("user is not eligible for this action")
	}

	return nil
}
