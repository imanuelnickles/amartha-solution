package handler

import (
	"database/sql"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/imanuelnickles/amartha-solution/internal/dto"
	"github.com/imanuelnickles/amartha-solution/internal/entity"
	"github.com/imanuelnickles/amartha-solution/internal/usecase"
)

type loanHandler struct {
	loanUsecase usecase.LoanUsecase
	userUsecase usecase.UserUsecase
}

type LoanHandler interface {
	ProposeLoan(c *gin.Context)
	LoanStatus(c *gin.Context)
	SimulateLoan(c *gin.Context)
	ApproveLoan(c *gin.Context)
	DisburseLoan(c *gin.Context)
}

func NewLoanHandler(loanUsecase usecase.LoanUsecase, userUsecase usecase.UserUsecase) LoanHandler {
	return &loanHandler{
		loanUsecase: loanUsecase,
		userUsecase: userUsecase,
	}
}

func (h *loanHandler) ProposeLoan(c *gin.Context) {
	var req dto.ProposeLoanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeErrorResponse(c, 400, "invalid request payload")
		return
	}

	idempotencyKey := c.GetHeader("X-Idempotency-Key")
	if idempotencyKey == "" {
		writeErrorResponse(c, 400, "X-Idempotency-Key header is required")
		return
	}

	if err := h.userUsecase.CheckEligibility(c.Request.Context(), req.BorrowerID, []entity.Role{entity.RoleBorrower}); err != nil {
		writeErrorResponse(c, 403, err.Error())
		return
	}

	loan, err := h.loanUsecase.ProposeLoan(c.Request.Context(), usecase.ProposeLoanRequest{
		BorrowerID:     req.BorrowerID,
		Amount:         req.Amount,
		Rate:           req.Rate,
		Duration:       req.Duration,
		IdempotencyKey: idempotencyKey,
	})
	if err != nil {
		slog.Error("failed to propose loan", "error", err)
		writeErrorResponse(c, 500, "failed to propose loan")
		return
	}

	writeSuccessResponse(c, dto.ProposeLoanResponse{
		ID:      loan.ID,
		Message: "loan proposal submitted successfully",
	})
}

func (h *loanHandler) LoanStatus(c *gin.Context) {
	var req dto.LoanStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeErrorResponse(c, 400, "invalid request payload")
		return
	}

	loanID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		writeErrorResponse(c, 400, "Invalid loan id")
		return
	}

	if err := h.userUsecase.CheckEligibility(c.Request.Context(), req.BorrowerID, []entity.Role{entity.RoleBorrower}); err != nil {
		writeErrorResponse(c, 403, err.Error())
		return
	}

	loan, err := h.loanUsecase.LoanStatus(c.Request.Context(), loanID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErrorResponse(c, 404, "Loan not found")
			return
		}
		writeErrorResponse(c, 500, "Failed to get loan status")
		return
	}

	writeSuccessResponse(c, dto.LoanStatusResponse{
		ID:         loan.ID,
		BorrowerID: loan.BorrowerID,
		Amount:     loan.Amount,
		Rate:       loan.Rate,
		ROI:        loan.ROI,
		Duration:   loan.Duration,
		Status:     string(loan.Status),
	})
}

func (h *loanHandler) SimulateLoan(c *gin.Context) {
	var req dto.ProposeLoanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeErrorResponse(c, 400, "Invalid request payload")
		return
	}

	if err := h.userUsecase.CheckEligibility(c.Request.Context(), req.BorrowerID, []entity.Role{entity.RoleBorrower}); err != nil {
		writeErrorResponse(c, 403, err.Error())
		return
	}

	result, err := h.loanUsecase.SimulateLoan(c.Request.Context(), usecase.SimulateLoanRequest{
		BorrowerID: req.BorrowerID,
		Amount:     req.Amount,
		Rate:       req.Rate,
		Duration:   req.Duration,
	})
	if err != nil {
		writeErrorResponse(c, 400, err.Error())
		return
	}

	writeSuccessResponse(c, dto.SimulateLoanResponse{
		MonthlyPayment:  result.MonthlyPayment,
		TotalInterest:   result.TotalInterest,
		PrincipalAmount: result.PrincipalAmount,
		TotalPayment:    result.TotalPayment,
	})
}

func (h *loanHandler) ApproveLoan(c *gin.Context) {
	var req dto.ApproveProposedLoanRequest
	if err := c.ShouldBind(&req); err != nil {
		slog.Error("failed to bind request", "error", err)
		writeErrorResponse(c, 400, "invalid request payload")
		return
	}

	approvalDate, err := time.Parse(time.DateOnly, req.Date)
	if err != nil {
		writeErrorResponse(c, 400, "invalid date, expected format YYYY-MM-DD")
		return
	}

	if err := h.userUsecase.CheckEligibility(c.Request.Context(), req.StaffID, []entity.Role{entity.RoleStaff}); err != nil {
		writeErrorResponse(c, 403, err.Error())
		return
	}

	err = h.loanUsecase.ApproveProposedLoan(c.Request.Context(), usecase.ApproveProposedLoanRequest{
		Image:   req.Image,
		StaffID: req.StaffID,
		LoanID:  req.LoanID,
		Date:    approvalDate,
	})
	if err != nil {
		slog.Error("failed to approve loan", "error", err)
		writeErrorResponse(c, 500, "failed to approve loan")
		return
	}

	writeSuccessResponse(c, gin.H{"message": "loan approved successfully"})
}

func (h *loanHandler) DisburseLoan(c *gin.Context) {
	var req dto.DisburseLoanRequest
	if err := c.ShouldBind(&req); err != nil {
		slog.Error("failed to bind request", "error", err)
		writeErrorResponse(c, 400, "invalid request payload")
		return
	}

	disbursementDate, err := time.Parse(time.DateOnly, req.DisbursementDate)
	if err != nil {
		writeErrorResponse(c, 400, "invalid disbursement_date, expected format YYYY-MM-DD")
		return
	}

	if err := h.userUsecase.CheckEligibility(c.Request.Context(), req.StaffID, []entity.Role{entity.RoleStaff}); err != nil {
		writeErrorResponse(c, 403, err.Error())
		return
	}

	if err := h.loanUsecase.DisburseInvestedLoan(c.Request.Context(), usecase.DisburseLoadRequest{
		Image:            req.Image,
		LoanID:           req.LoanID,
		StaffID:          req.StaffID,
		DisbursementDate: disbursementDate,
	}); err != nil {
		slog.Error("failed to disburse loan", "error", err)
		writeErrorResponse(c, 500, "failed to disburse loan")
		return
	}

	writeSuccessResponse(c, gin.H{"message": "loan disbursed successfully"})
}
