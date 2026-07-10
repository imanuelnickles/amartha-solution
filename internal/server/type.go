package server

import "github.com/imanuelnickles/amartha-solution/internal/handler"

type RouteHandler struct {
	LoanHandler      handler.LoanHandler
	LendHandler      handler.LendHandler
	UserHandler      handler.UserHandler
	AgreementHandler handler.AgreementHandler
}
