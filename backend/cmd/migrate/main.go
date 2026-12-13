// Command migrate manages the database schema with goose.
//
// Usage, from backend/:
//
//	go run ./cmd/migrate up             apply every pending migration
//	go run ./cmd/migrate down           roll back the last applied migration
//	go run ./cmd/migrate status         list migrations and whether they are applied
//	go run ./cmd/migrate create <name>  create a new numbered SQL migration file
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
	"github.com/pressly/goose/v3"

	"github.com/siaka-s/kids-educare-academy/backend/internal/config"
)

func main() {
	dir := flag.String("dir", "migrations", "folder containing the SQL migration files")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: migrate [-dir folder] up | down | status | create <name>")
	}
	flag.Parse()

	if err := run(*dir, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(dir string, args []string) error {
	if len(args) == 0 {
		flag.Usage()
		return errors.New("missing command")
	}
	command := args[0]

	// Creating a file does not need the database.
	if command == "create" {
		if len(args) != 2 {
			return errors.New("usage: migrate create <name>")
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create migrations folder: %w", err)
		}
		goose.SetSequential(true) // 00001_name.sql, 00002_name.sql...
		return goose.Create(nil, dir, args[1], "sql")
	}
	if command != "up" && command != "down" && command != "status" {
		flag.Usage()
		return fmt.Errorf("unknown command %q", command)
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS(dir))
	if errors.Is(err, goose.ErrNoMigrations) {
		fmt.Printf("no migration files in %q yet\n", dir)
		return nil
	}
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch command {
	case "up":
		results, err := provider.Up(ctx)
		for _, r := range results {
			fmt.Println(r)
		}
		if err != nil {
			return fmt.Errorf("apply migrations: %w", err)
		}
		if len(results) == 0 {
			fmt.Println("database is already up to date")
		}
	case "down":
		result, err := provider.Down(ctx)
		if errors.Is(err, goose.ErrNoNextVersion) {
			fmt.Println("no applied migration to roll back")
			return nil
		}
		if result != nil {
			fmt.Println(result)
		}
		if err != nil {
			return fmt.Errorf("roll back migration: %w", err)
		}
	case "status":
		statuses, err := provider.Status(ctx)
		if err != nil {
			return fmt.Errorf("read migration status: %w", err)
		}
		for _, s := range statuses {
			applied := ""
			if !s.AppliedAt.IsZero() {
				applied = s.AppliedAt.Local().Format("2006-01-02 15:04")
			}
			fmt.Printf("%-8s %-40s %s\n", s.State, s.Source.Path, applied)
		}
	}
	return nil
}
