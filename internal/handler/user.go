package handler

import (
	"database/sql"
	"errors"
	"log/slog"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/imanuelnickles/amartha-solution/internal/dto"
	"github.com/imanuelnickles/amartha-solution/internal/entity"
	"github.com/imanuelnickles/amartha-solution/internal/usecase"
)

type userHandler struct {
	userUsecase usecase.UserUsecase
}

type UserHandler interface {
	CreateUser(c *gin.Context)
	GetUser(c *gin.Context)
}

func NewUserHandler(userUsecase usecase.UserUsecase) UserHandler {
	return &userHandler{userUsecase: userUsecase}
}

func (h *userHandler) CreateUser(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeErrorResponse(c, 400, "invalid request payload")
		return
	}

	user, err := h.userUsecase.CreateUser(c.Request.Context(), usecase.CreateUserRequest{
		Email: req.Email,
		Role:  entity.Role(req.Role),
	})
	if err != nil {
		slog.Error("failed to create user", "error", err)
		writeErrorResponse(c, 500, "failed to create user")
		return
	}

	writeSuccessResponse(c, dto.CreateUserResponse{
		ID:      user.ID,
		Message: "user created successfully",
	})
}

func (h *userHandler) GetUser(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		writeErrorResponse(c, 400, "Invalid user id")
		return
	}

	user, err := h.userUsecase.GetUser(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErrorResponse(c, 404, "User not found")
			return
		}
		slog.Error("failed to get user", "error", err)
		writeErrorResponse(c, 500, "failed to get user")
		return
	}

	writeSuccessResponse(c, dto.UserResponse{
		ID:    user.ID,
		Email: user.Email,
		Role:  user.Role.String(),
	})
}
