package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rh *RouteHandler) http.Handler {
	r := gin.New()
	r.Use(gin.Recovery())
	router := r.Group("v1")

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	router.POST("/loans/simulate", rh.LoanHandler.SimulateLoan)
	router.POST("/loans", rh.LoanHandler.ProposeLoan)
	router.POST("/loans/:id", rh.LoanHandler.LoanStatus)
	router.POST("/loans/approve", rh.LoanHandler.ApproveLoan)
	router.POST("/loans/disburse", rh.LoanHandler.DisburseLoan)

	router.POST("/lends/simulate", rh.LendHandler.SimulateLend)
	router.POST("/lends", rh.LendHandler.Lend)

	router.POST("/users", rh.UserHandler.CreateUser)
	router.GET("/users/:id", rh.UserHandler.GetUser)

	router.GET("/agreements/loans/:loanID/investors/:investorID", rh.AgreementHandler.GetAgreement)

	return r
}
