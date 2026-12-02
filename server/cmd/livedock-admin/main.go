// Command livedock-admin performs local, interactive administrative recovery.
//
// It never accepts a password as an argument, environment variable or file.
// Passwords are read from the controlling terminal with echo disabled.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/security"
	"golang.org/x/term"
)

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "native" {
		nativeCommand(os.Args[2:])
		return
	}
	dbPath := flag.String("db", "", "path to livedock.db")
	username := flag.String("username", "", "administrator username")
	verify := flag.Bool("verify", false, "verify an administrator password without changing it")
	reset := flag.Bool("reset", false, "replace an administrator password and revoke web sessions")
	flag.Parse()

	if *dbPath == "" || *username == "" || (*verify == *reset) {
		fmt.Fprintln(os.Stderr, "usage: livedock-admin -db /var/lib/livedock/livedock.db -username <admin> -verify|-reset")
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if _, err := os.Stat(*dbPath); err != nil {
		fail("database file not found", err)
	}

	var store *database.Store
	var err error
	if *verify {
		store, err = database.OpenReadOnly(ctx, *dbPath)
	} else {
		store, err = database.Open(ctx, *dbPath)
	}
	if err != nil {
		fail("database unavailable", err)
	}
	defer store.Close()

	user, err := store.GetUserByUsername(ctx, strings.TrimSpace(*username))
	if err != nil {
		fail("administrator not found", err)
	}
	if user.Role != "admin" {
		fail("account is not an administrator", nil)
	}
	if user.Disabled {
		fail("account is disabled; enable it explicitly before recovery", nil)
	}

	if *verify {
		password, err := readPassword("Senha atual: ")
		if err != nil {
			fail("could not read password", err)
		}
		if !security.VerifyPassword(user.PasswordHash, string(password)) {
			fmt.Println("PASSWORD_MATCH=no")
			os.Exit(1)
		}
		fmt.Println("PASSWORD_MATCH=yes")
		fmt.Printf("USER=%s ROLE=%s DISABLED=no\n", mask(user.Username), user.Role)
		return
	}

	fmt.Printf("Redefinir a senha de %s e revogar as sessões web? Digite RESET: ", mask(user.Username))
	var confirmation string
	if _, err := fmt.Fscanln(os.Stdin, &confirmation); err != nil || confirmation != "RESET" {
		fail("reset not confirmed", nil)
	}
	first, err := readPassword("Nova senha: ")
	if err != nil {
		fail("could not read password", err)
	}
	second, err := readPassword("Confirmar nova senha: ")
	if err != nil {
		fail("could not read confirmation", err)
	}
	if string(first) != string(second) {
		fail("passwords do not match", nil)
	}
	if err := security.ValidatePassword(string(first)); err != nil {
		fail("password does not meet the policy", err)
	}
	hash, err := security.HashPassword(string(first))
	if err != nil {
		fail("could not process password", err)
	}
	if err := store.ResetUserPassword(ctx, user.ID, hash); err != nil {
		fail("could not reset password", err)
	}
	fmt.Println("RESET=yes")
	fmt.Printf("USER=%s SESSIONS_REVOKED=yes\n", mask(user.Username))
}

func readPassword(prompt string) ([]byte, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return nil, errors.New("stdin is not a terminal")
	}
	fmt.Fprint(os.Stderr, prompt)
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return nil, err
	}
	return password, nil
}

func mask(username string) string {
	if username == "" {
		return "<empty>"
	}
	return username[:1] + strings.Repeat("*", len(username)-1)
}

func fail(message string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %s: %v\n", message, err)
	} else {
		fmt.Fprintf(os.Stderr, "ERROR: %s\n", message)
	}
	os.Exit(1)
}
