// Command admin manages the accounts of the admin area.
//
// Usage, from backend/:
//
//	go run ./cmd/admin create <username>          create an account
//	go run ./cmd/admin reset-password <username>  set a new password (signs out everywhere)
//
// The password is typed twice in the terminal and never shown: it never
// appears on screen, in the shell history or in the process list.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"

	"github.com/siaka-s/kids-educare-academy/backend/internal/config"
	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
	"github.com/siaka-s/kids-educare-academy/backend/internal/repository"
	"github.com/siaka-s/kids-educare-academy/backend/internal/services"
)

const usage = "usage: admin create <username> | admin reset-password <username>"

// accounts is what the command needs from services.AdminService.
type accounts interface {
	CreateAdmin(ctx context.Context, username, password string) (*models.AdminUser, error)
	ResetPassword(ctx context.Context, username, password string) error
}

// readPassword reads one password without showing it.
type readPassword func(prompt string) ([]byte, error)

func main() {
	if err := mainErr(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func mainErr() error {
	args := os.Args[1:]
	if err := checkArgs(args); err != nil {
		return err
	}
	// Refuse pipes and files: the password must be typed, not stored somewhere.
	stdin := int(os.Stdin.Fd())
	if !term.IsTerminal(stdin) {
		return errors.New("run this command in a terminal: the password is typed, not piped")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	pool, err := repository.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	read := func(prompt string) ([]byte, error) {
		fmt.Fprint(os.Stderr, prompt)
		pw, err := term.ReadPassword(stdin)
		fmt.Fprintln(os.Stderr) // the Enter key is not echoed either
		return pw, err
	}
	accounts := services.NewAdminService(repository.NewAdminRepository(pool))
	return run(ctx, args, read, accounts, os.Stdout)
}

func checkArgs(args []string) error {
	if len(args) != 2 || (args[0] != "create" && args[0] != "reset-password") {
		return errors.New(usage)
	}
	return nil
}

func run(ctx context.Context, args []string, read readPassword, accounts accounts, out io.Writer) error {
	if err := checkArgs(args); err != nil {
		return err
	}
	command, username := args[0], services.NormalizeUsername(args[1])

	password, err := askPassword(read)
	if err != nil {
		return err
	}

	switch command {
	case "create":
		_, err = accounts.CreateAdmin(ctx, username, password)
		if errors.Is(err, models.ErrUsernameTaken) {
			return fmt.Errorf("the account %q already exists (use reset-password to change its password)", username)
		}
		if err != nil {
			return explain(err)
		}
		fmt.Fprintf(out, "Admin account %q created.\n", username)
	case "reset-password":
		err = accounts.ResetPassword(ctx, username, password)
		if errors.Is(err, models.ErrNotFound) {
			return fmt.Errorf("no account named %q", username)
		}
		if err != nil {
			return explain(err)
		}
		fmt.Fprintf(out, "Password of %q changed. All its sessions were signed out.\n", username)
	}
	return nil
}

// askPassword reads the password twice and checks both match.
func askPassword(read readPassword) (string, error) {
	first, err := read(fmt.Sprintf("New password (at least %d characters): ", services.MinPasswordLength))
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	second, err := read("Type it again: ")
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	if !bytes.Equal(first, second) {
		return "", errors.New("the two passwords are different, nothing was changed")
	}
	return string(first), nil
}

// explain turns validation errors into readable lines.
func explain(err error) error {
	var invalid *services.ValidationError
	if !errors.As(err, &invalid) {
		return err
	}
	msg := "nothing was changed:"
	for _, field := range []string{"username", "password"} {
		if m, ok := invalid.Fields[field]; ok {
			msg += fmt.Sprintf("\n  %s: %s", field, m)
		}
	}
	return errors.New(msg)
}
