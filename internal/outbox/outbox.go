package outbox

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/imanuelnickles/amartha-solution/internal/entity"
	"github.com/imanuelnickles/amartha-solution/internal/mail"
	"github.com/imanuelnickles/amartha-solution/internal/pdf"
	"github.com/imanuelnickles/amartha-solution/internal/repository"
)

const (
	defaultPollInterval = 5 * time.Second
	defaultBatchSize    = 20
)

type Worker interface {
	Start(ctx context.Context)
	Stop()
}

type worker struct {
	outboxRepository repository.OutboxRepository
	loanRepository   repository.LoanRepository
	lendRepository   repository.LendRepository
	userRepository   repository.UserRepository
	mail             mail.Mail
	pdf              pdf.Generator
	pollInterval     time.Duration
	batchSize        int
	hostDomain       string

	wg     sync.WaitGroup
	cancel context.CancelFunc
}

func NewWorker(outboxRepository repository.OutboxRepository, loanRepository repository.LoanRepository, lendRepository repository.LendRepository, userRepository repository.UserRepository, mail mail.Mail, pdf pdf.Generator, hostDomain string) Worker {
	return &worker{
		outboxRepository: outboxRepository,
		loanRepository:   loanRepository,
		lendRepository:   lendRepository,
		userRepository:   userRepository,
		mail:             mail,
		pdf:              pdf,
		pollInterval:     defaultPollInterval,
		batchSize:        defaultBatchSize,
		hostDomain:       hostDomain,
	}
}

func (w *worker) Start(ctx context.Context) {
	ctx, w.cancel = context.WithCancel(ctx)

	w.wg.Add(1)
	go w.loop(ctx)

	slog.Info("outbox worker started", "poll_interval", w.pollInterval, "batch_size", w.batchSize)
}

func (w *worker) Stop() {
	if w.cancel != nil {
		w.cancel()
	}
	w.wg.Wait()
	slog.Info("outbox worker stopped")
}

func (w *worker) loop(ctx context.Context) {
	defer w.wg.Done()

	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.processBatch(ctx)
		}
	}
}

func (w *worker) processBatch(ctx context.Context) {
	events, err := w.outboxRepository.ClaimPending(ctx, entity.OutboxEventLoanInvestedAgreement, w.batchSize)
	if err != nil {
		slog.Error("outbox: failed to claim pending events", "error", err)
		return
	}

	for _, event := range events {
		msg, err := w.buildAgreementMail(ctx, event)
		if err != nil {
			slog.Error("outbox: failed to build mail", "event_id", event.ID, "error", err)
			if markErr := w.outboxRepository.MarkFailed(ctx, event.ID, err.Error()); markErr != nil {
				slog.Error("outbox: failed to mark event failed", "event_id", event.ID, "error", markErr)
			}
			continue
		}

		if err := w.pdf.SaveAgreement(msg, ""); err != nil {
			slog.Error("outbox: failed to save agreement pdf", "event_id", event.ID, "error", err)
			if markErr := w.outboxRepository.MarkFailed(ctx, event.ID, err.Error()); markErr != nil {
				slog.Error("outbox: failed to mark event failed", "event_id", event.ID, "error", markErr)
			}
			continue
		}

		msg.DocumentLink = fmt.Sprintf("%s/v1/agreements/loans/%d/investors/%d", w.hostDomain, event.LoanID, event.InvestorID)

		if err := w.mail.Send(ctx, msg); err != nil {
			slog.Error("outbox: failed to send event", "event_id", event.ID, "error", err)
			if markErr := w.outboxRepository.MarkFailed(ctx, event.ID, err.Error()); markErr != nil {
				slog.Error("outbox: failed to mark event failed", "event_id", event.ID, "error", markErr)
			}
			continue
		}

		if err := w.outboxRepository.MarkSent(ctx, event.ID); err != nil {
			slog.Error("outbox: sent but failed to mark event sent", "event_id", event.ID, "error", err)
		}
	}
}

func (w *worker) buildAgreementMail(ctx context.Context, event entity.OutboxEvent) (entity.AgreementMail, error) {
	loan, err := w.loanRepository.GetLoanByID(ctx, event.LoanID)
	if err != nil {
		return entity.AgreementMail{}, fmt.Errorf("get loan: %v", err)
	}

	amount, err := w.lendRepository.GetInvestedAmount(ctx, event.InvestorID, event.LoanID)
	if err != nil {
		return entity.AgreementMail{}, fmt.Errorf("get invested amount: %v", err)
	}

	investor, err := w.userRepository.GetUserByID(ctx, event.InvestorID)
	if err != nil {
		return entity.AgreementMail{}, fmt.Errorf("get investor: %v", err)
	}

	profit := amount * uint64(loan.ROI) * uint64(loan.Duration) / 100 / 12

	return entity.AgreementMail{
		InvestorID:  event.InvestorID,
		Email:       investor.Email,
		LoanID:      event.LoanID,
		Amount:      amount,
		TotalProfit: profit,
		TotalEquity: amount + profit,
		ROI:         loan.ROI,
		Duration:    loan.Duration,
	}, nil
}
