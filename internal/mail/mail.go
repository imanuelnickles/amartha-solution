package mail

import (
	"context"
	"log/slog"

	"github.com/imanuelnickles/amartha-solution/internal/entity"
)

type mail struct {
}

type Mail interface {
	Send(ctx context.Context, msg entity.AgreementMail) error
}

func NewMail() Mail {
	return &mail{}
}

func (m *mail) Send(ctx context.Context, msg entity.AgreementMail) error {
	// TODO:
	//  compose and send a real email using SMTP
	//  for now just print
	slog.Info("mail: sending agreement email",
		"investor_id", msg.InvestorID,
		"email", msg.Email,
		"loan_id", msg.LoanID,
		"amount", msg.Amount,
		"total_profit", msg.TotalProfit,
		"total_equity", msg.TotalEquity,
		"document_file", msg.DocumentFile,
	)
	return nil
}
