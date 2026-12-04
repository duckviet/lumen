// Command admin bootstraps accounts: go run ./cmd/admin create --email you@example.com --name "Tên"
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"lumen/backend/internal/auth"
	"lumen/backend/internal/database"
	repository "lumen/backend/internal/repository/generated"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != "create" {
		fmt.Fprintln(os.Stderr, "usage: admin create --email E --name N [--role admin|editor] [--workspace tran-vang]")
		os.Exit(2)
	}
	fs := flag.NewFlagSet("create", flag.ExitOnError)
	email := fs.String("email", "", "login email")
	name := fs.String("name", "", "display name")
	role := fs.String("role", "admin", "admin or editor")
	ws := fs.String("workspace", "tran-vang", "workspace slug")
	_ = fs.Parse(os.Args[2:])
	if err := run(strings.ToLower(strings.TrimSpace(*email)), strings.TrimSpace(*name), *role, *ws); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(email, name, role, wsSlug string) error {
	if email == "" || name == "" || (role != "admin" && role != "editor") {
		return fmt.Errorf("--email, --name and --role admin|editor are required")
	}
	ctx := context.Background()
	pool, err := database.NewPool(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	q := repository.New(pool)
	ws, err := q.GetWorkspaceBySlug(ctx, wsSlug)
	if err != nil {
		return fmt.Errorf("workspace %q: %w", wsSlug, err)
	}
	// Password comes from LUMEN_PASSWORD, or a random one is printed once.
	password := os.Getenv("LUMEN_PASSWORD")
	generated := password == ""
	if generated {
		if password, err = auth.RandomPassword(); err != nil {
			return err
		}
	}
	if err := auth.ValidatePassword(email, password); err != nil {
		return err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	if _, err := q.CreateAccount(ctx, repository.CreateAccountParams{WorkspaceID: ws.ID, Email: email, DisplayName: name, PasswordHash: hash, Role: role}); err != nil {
		return err
	}
	fmt.Printf("created %s account %s\n", role, email)
	if generated {
		fmt.Printf("password (shown once, change it after login): %s\n", password)
	}
	return nil
}
