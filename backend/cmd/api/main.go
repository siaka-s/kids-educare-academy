// Command api starts the Kids Educare Academy REST API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/config"
	"github.com/siaka-s/kids-educare-academy/backend/internal/handlers"
	"github.com/siaka-s/kids-educare-academy/backend/internal/mail"
	"github.com/siaka-s/kids-educare-academy/backend/internal/repository"
	"github.com/siaka-s/kids-educare-academy/backend/internal/services"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Stop gracefully on Ctrl+C or when the server asks the process to stop.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := repository.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	slog.Info("database connected")

	// The config refuses the console driver in production.
	var sender mail.Sender = mail.NewConsoleSender(os.Stdout, cfg.MailFrom)
	if cfg.MailDriver == config.MailSMTP {
		sender = mail.NewSMTPSender(mail.SMTPConfig{
			Host:     cfg.SMTPHost,
			Port:     cfg.SMTPPort,
			Username: cfg.SMTPUsername,
			Password: cfg.SMTPPassword,
			From:     cfg.MailFrom,
			FromName: cfg.MailFromName,
		})
	}
	slog.Info("e-mail driver", "driver", cfg.MailDriver)
	notify := services.NewNotifications(sender, cfg.ClientNotificationEmails, cfg.SiteURL)

	router := handlers.NewRouter(handlers.Dependencies{
		DB:              pool,
		Tours:           services.NewTourService(repository.NewTourRepository(pool), notify),
		Enrollments:     services.NewEnrollmentService(repository.NewEnrollmentRepository(pool), notify),
		Contacts:        services.NewContactService(repository.NewContactRepository(pool), notify),
		Reviews:         services.NewReviewService(repository.NewReviewRepository(pool), notify),
		Auth:            services.NewAuthService(repository.NewAdminRepository(pool), cfg.SessionTTL),
		TourAdmin:       services.NewTourAdminService(repository.NewTourRepository(pool), notify),
		EnrollmentAdmin: services.NewEnrollmentAdminService(repository.NewEnrollmentRepository(pool)),
		ContactAdmin:    services.NewContactAdminService(repository.NewContactRepository(pool)),
		ReviewAdmin:     services.NewReviewAdminService(repository.NewReviewRepository(pool)),
	}, handlers.Options{
		Production:     cfg.IsProduction(),
		AllowedOrigins: cfg.AllowedOrigins,
		TrustedProxies: cfg.TrustedProxies,
	})

	server := &http.Server{
		Addr:              ":" + cfg.APIPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("api listening", "port", cfg.APIPort, "env", cfg.AppEnv)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
