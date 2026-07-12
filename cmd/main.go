package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/imanuelnickles/amartha-solution/internal/config"
	"github.com/imanuelnickles/amartha-solution/internal/db"
	"github.com/imanuelnickles/amartha-solution/internal/handler"
	"github.com/imanuelnickles/amartha-solution/internal/mail"
	"github.com/imanuelnickles/amartha-solution/internal/outbox"
	"github.com/imanuelnickles/amartha-solution/internal/pdf"
	"github.com/imanuelnickles/amartha-solution/internal/repository"
	"github.com/imanuelnickles/amartha-solution/internal/server"
	"github.com/imanuelnickles/amartha-solution/internal/storage"
	"github.com/imanuelnickles/amartha-solution/internal/usecase"
)

func main() {
	gin.SetMode(gin.DebugMode)

	routeHandlers, outboxWorker := initializeDependencies()

	workerCtx, stopWorker := context.WithCancel(context.Background())
	outboxWorker.Start(workerCtx)

	r := server.RegisterRoutes(routeHandlers)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("server listening on :8080")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}

	// stop accepting new work, then wait for the worker's current batch to drain.
	stopWorker()
	outboxWorker.Stop()

	log.Println("server stopped")
}

func initializeDependencies() (*server.RouteHandler, outbox.Worker) {
	config, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db := db.NewDB(config.DB)

	// initialize services
	storageService := storage.NewStorage()
	mailService := mail.NewMail()
	pdfGenerator := pdf.NewGenerator()

	// initialize repositories
	loanRepository := repository.NewLoanRepository(db)
	lendRepository := repository.NewLendRepository(db)
	outboxRepository := repository.NewOutboxRepository(db)
	userRepository := repository.NewUserRepository(db)
	idempotencyRepository := repository.NewIdempotencyRepository(db)

	// initialize usecases
	loanUsecase := usecase.NewLoanUsecase(loanRepository, idempotencyRepository, storageService, db)
	lendUsecase := usecase.NewLendUsecase(lendRepository, loanRepository, outboxRepository, idempotencyRepository, db)
	userUsecase := usecase.NewUserUsecase(userRepository)

	// initialize workers
	outboxWorker := outbox.NewWorker(outboxRepository, loanRepository, lendRepository, userRepository, mailService, pdfGenerator, config.HostDomain)

	// initialize handlers
	loanHandler := handler.NewLoanHandler(loanUsecase, userUsecase)
	lendHandler := handler.NewLendHandler(lendUsecase, userUsecase)
	userHandler := handler.NewUserHandler(userUsecase)
	agreementHandler := handler.NewAgreementHandler("./local/agreements", config.HostDomain)

	return &server.RouteHandler{
		LoanHandler:      loanHandler,
		LendHandler:      lendHandler,
		UserHandler:      userHandler,
		AgreementHandler: agreementHandler,
	}, outboxWorker
}
