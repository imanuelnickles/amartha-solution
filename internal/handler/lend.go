package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/imanuelnickles/amartha-solution/internal/dto"
	"github.com/imanuelnickles/amartha-solution/internal/usecase"
)

type lendHandler struct {
	lendUsecase usecase.LendUsecase
}

type LendHandler interface {
	SimulateLend(c *gin.Context)
	Lend(c *gin.Context)
}

func NewLendHandler(lendUsecase usecase.LendUsecase) LendHandler {
	return &lendHandler{
		lendUsecase: lendUsecase,
	}
}

func (h *lendHandler) SimulateLend(c *gin.Context) {
	var req dto.SimulateLendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeErrorResponse(c, 400, "Invalid request payload")
		return
	}

	result, err := h.lendUsecase.SimulateLend(c.Request.Context(), usecase.SimulateLendRequest{
		InvestorID: req.InvestorID,
		LoanID:     req.LoanID,
		Amount:     req.Amount,
	})
	if err != nil {
		writeErrorResponse(c, 400, err.Error())
		return
	}

	writeSuccessResponse(c, dto.SimulateLendResponse{
		TotalProfit: result.TotalProfit,
		TotalEquity: result.TotalEquity,
		Duration:    result.Duration,
		ROI:         result.ROI,
	})
}

func (h *lendHandler) Lend(c *gin.Context) {
	var req dto.LendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeErrorResponse(c, 400, "Invalid request payload")
		return
	}

	lend, err := h.lendUsecase.Lend(c.Request.Context(), usecase.LendRequest{
		InvestorID: req.InvestorID,
		LoanID:     req.LoanID,
		Amount:     req.Amount,
	})
	if err != nil {
		writeErrorResponse(c, 500, "Failed to process lend")
		return
	}

	writeSuccessResponse(c, dto.LendResponse{
		InvestorID:  lend.InvestorID,
		LoanID:      lend.LoanID,
		Amount:      lend.Amount,
		Duration:    lend.Duration,
		ROI:         lend.ROI,
		TotalProfit: lend.TotalProfit,
		TotalEquity: lend.TotalEquity,
		Message:     "investment submitted successfully",
	})
}
