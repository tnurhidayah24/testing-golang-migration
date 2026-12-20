package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/tnurhidayah24/testing-golang-migration/app"
	"github.com/tnurhidayah24/testing-golang-migration/app/config"
	"github.com/tnurhidayah24/testing-golang-migration/app/database/migration"
	repo "github.com/tnurhidayah24/testing-golang-migration/app/database/repo/auth"
	"github.com/tnurhidayah24/testing-golang-migration/app/database/seeder"
	"github.com/tnurhidayah24/testing-golang-migration/app/generator"
	"github.com/tnurhidayah24/testing-golang-migration/app/logger"
	auth "github.com/tnurhidayah24/testing-golang-migration/app/service/auth"
	"github.com/tnurhidayah24/testing-golang-migration/app/utils"
	"golang.org/x/term"
	"io"
	"log/slog"
	"os"
)

func main() {
	logger.Init()
	if err := run(os.Args[1:]); err != nil {
		slog.Error("command_failed", "error", err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) > 0 && args[0] == "generate" {
		dry := args[len(args)-1] == "--dry-run"
		if dry {
			args = args[:len(args)-1]
		}
		if len(args) == 4 && args[1] == "migration" {
			return generator.Migration(".", args[2], args[3], dry, os.Stdout)
		}
		if len(args) != 3 || args[1] != "module" {
			return errors.New("usage: generate module NAME [--dry-run] | generate migration MODULE DESCRIPTION [--dry-run]")
		}
		return generator.Generate(".", args[2], dry, os.Stdout)
	}
	if len(args) >= 2 && args[0] == "migrate" {
		if args[1] == "diff" {
			return generator.Diff(args[2:])
		}
		if len(args) == 3 && args[1] == "validate" && args[2] == "--files" {
			return migration.ValidateFiles()
		}
	}
	if len(args) == 0 {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		a, err := app.New(cfg)
		if err != nil {
			return err
		}
		return a.Run()
	}
	cfg, err := config.LoadDatabase()
	if err != nil {
		return err
	}
	db, err := utils.ConnectDB(cfg)
	if err != nil {
		return err
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer pool.Close()
	if len(args) == 2 && args[0] == "migrate" {
		if err := migration.Run(db, args[1], os.Stdout); err != nil {
			return err
		}
		if args[1] == "up" || args[1] == "down" {
			fmt.Println("Migration complete")
		}
		return nil
	}
	if err := migration.Run(db, "check", io.Discard); err != nil {
		return err
	}
	switch {
	case len(args) == 1 && args[0] == "seed":
		return seeder.Seed(db)
	case len(args) == 3 && args[0] == "set-role":
		if err := auth.SetRole(context.Background(), repo.New(db), args[1], args[2]); err != nil {
			return err
		}
		fmt.Println("Role updated")
	case len(args) == 2 && args[0] == "create-user":
		fmt.Print("Password (15-256 bytes): ")
		password, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return err
		}
		if err := auth.CreateUser(context.Background(), repo.New(db), args[1], password); err != nil {
			return err
		}
		fmt.Println("User created")
	default:
		return errors.New("usage: migrate up|down|status|validate|dry-run|diff | seed | create-user EMAIL | set-role EMAIL ROLE")
	}
	return nil
}
