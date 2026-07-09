package handler

import (
	"database/sql"
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/imanuelnickles/amartha-solution/internal/dto"
	"github.com/imanuelnickles/amartha-solution/internal/usecase"
)

type loanHandler struct {
	loanUsecase usecase.LoanUsecase
}

type LoanHandler interface {
	ProposeLoan(c *gin.Context)
	LoanStatus(c *gin.Context)
	SimulateLoan(c *gin.Context)
}

func NewLoanHandler(loanUsecase usecase.LoanUsecase) LoanHandler {
	return &loanHandler{
		loanUsecase: loanUsecase,
	}
}

func (h *loanHandler) ProposeLoan(c *gin.Context) {
	var req dto.ProposeLoanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeErrorResponse(c, 400, "Invalid request payload")
		return
	}

	loan, err := h.loanUsecase.ProposeLoan(c.Request.Context(), usecase.ProposeLoanRequest{
		BorrowerID: req.BorrowerID,
		Amount:     req.Amount,
		Rate:       req.Rate,
		Duration:   req.Duration,
	})
	if err != nil {
		writeErrorResponse(c, 500, "Failed to propose loan")
		return
	}

	writeSuccessResponse(c, dto.ProposeLoanResponse{
		ID:      loan.ID,
		Message: "loan proposal submitted successfully",
	})
}

func (h *loanHandler) LoanStatus(c *gin.Context) {
	loanID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		writeErrorResponse(c, 400, "Invalid loan id")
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

	result, err := h.loanUsecase.SimulateLoan(c.Request.Context(), usecase.ProposeLoanRequest{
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
