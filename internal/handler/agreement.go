package handler

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/imanuelnickles/amartha-solution/internal/dto"
)

type agreementHandler struct {
	agreementDir string
	hostDomain   string
}

type AgreementHandler interface {
	GetAgreement(c *gin.Context)
	ListAgreements(c *gin.Context)
}

func NewAgreementHandler(agreementDir string, hostDomain string) AgreementHandler {
	if agreementDir == "" {
		agreementDir = "./local/agreements"
	}
	return &agreementHandler{agreementDir: agreementDir, hostDomain: hostDomain}
}

func (h *agreementHandler) GetAgreement(c *gin.Context) {
	loanID, err := strconv.ParseUint(c.Param("loan_id"), 10, 64)
	if err != nil {
		writeErrorResponse(c, 400, "Invalid loan id")
		return
	}

	investorID, err := strconv.ParseUint(c.Param("investor_id"), 10, 64)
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

func (h *agreementHandler) ListAgreements(c *gin.Context) {
	loanID, err := strconv.ParseUint(c.Param("loan_id"), 10, 64)
	if err != nil {
		writeErrorResponse(c, 400, "invalid loan id")
		return
	}

	entries, err := os.ReadDir(h.agreementDir)
	if err != nil {
		writeErrorResponse(c, 404, "agreements not found")
		return
	}

	prefix := fmt.Sprintf("agreement_loan_%d_investor_", loanID)
	agreements := make([]dto.AgreementItem, 0)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".pdf") {
			continue
		}

		investorID, err := strconv.ParseUint(strings.TrimSuffix(strings.TrimPrefix(name, prefix), ".pdf"), 10, 64)
		if err != nil {
			continue
		}

		agreements = append(agreements, dto.AgreementItem{
			InvestorID: investorID,
			Link:       fmt.Sprintf("%s/v1/agreements/loans/%d/investors/%d", h.hostDomain, loanID, investorID),
		})
	}

	if len(agreements) == 0 {
		writeErrorResponse(c, 404, "agreements not found")
		return
	}

	sort.Slice(agreements, func(i, j int) bool {
		return agreements[i].InvestorID < agreements[j].InvestorID
	})

	writeSuccessResponse(c, dto.ListAgreementsResponse{
		LoanID:     loanID,
		Agreements: agreements,
	})
}
