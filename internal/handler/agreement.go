package handler

import (
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
)

type agreementHandler struct {
	agreementDir string
}

type AgreementHandler interface {
	GetAgreement(c *gin.Context)
}

func NewAgreementHandler(agreementDir string) AgreementHandler {
	if agreementDir == "" {
		agreementDir = "./local/agreements"
	}
	return &agreementHandler{agreementDir: agreementDir}
}

func (h *agreementHandler) GetAgreement(c *gin.Context) {
	loanID, err := strconv.ParseUint(c.Param("loanID"), 10, 64)
	if err != nil {
		writeErrorResponse(c, 400, "Invalid loan id")
		return
	}

	investorID, err := strconv.ParseUint(c.Param("investorID"), 10, 64)
	if err != nil {
		writeErrorResponse(c, 400, "invalid investor id")
		return
	}

	filename := "agreement_loan_" + strconv.FormatUint(loanID, 10) +
		"_investor_" + strconv.FormatUint(investorID, 10) + ".pdf"
	fullPath := filepath.Join(h.agreementDir, filename)

	if _, err := os.Stat(fullPath); err != nil {
		writeErrorResponse(c, 404, "agreement not found")
		return
	}

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.File(fullPath)
}
