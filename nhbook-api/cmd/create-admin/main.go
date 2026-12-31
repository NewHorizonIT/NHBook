// Command create-admin adds an ADMIN user to the database from the API config.
// It asks for the password, or reads it from the first line of stdin when that is not a terminal.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/NewHorizonIT/nhbook-api/internal/modules/auth/application"
	"github.com/NewHorizonIT/nhbook-api/internal/modules/auth/application/usecase"
	"github.com/NewHorizonIT/nhbook-api/internal/modules/auth/domain"
	"github.com/NewHorizonIT/nhbook-api/internal/modules/auth/infrastructure"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/config"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/infrastructure/database"
	"golang.org/x/term"
)

func main() {
	log.SetFlags(0)
	email := flag.String("email", "", "email of the new admin")
	username := flag.String("username", "", "username of the new admin")
	flag.Parse()

	if err := run(*email, *username); err != nil {
		log.Fatalf("create admin: %v", err)
	}
}

func run(email, username string) error {
	if email == "" || username == "" {
		return errors.New("-email and -username are required")
	}

	cnf, err := config.Load(config.Path())
	if err != nil {
		return err
	}
	db, err := database.InitDB(&cnf.Db)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer func() { _ = db.Close() }()

	password, err := readPassword()
	if err != nil {
		return fmt.Errorf("read password: %w", err)
	}

	user, err := usecase.NewCreateAdminUsecase(infrastructure.NewUserRepository(db)).Execute(context.Background(),
		&application.CreateUserDTO{Username: username, Email: email, Password: password})
	switch {
	case errors.Is(err, domain.ErrUsernameAlreadyUsed):
		return errors.New("username or email is already used")
	case errors.Is(err, domain.ErrPasswordTooWeak):
		return errors.New("password must have at least 8 characters")
	case err != nil:
		return err
	}
	fmt.Printf("Created admin %s (%s) in database %s\n", user.Username, user.Email, cnf.Db.Name)
	return nil
}

func readPassword() (string, error) {
	stdin := int(os.Stdin.Fd())
	if !term.IsTerminal(stdin) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		return strings.TrimRight(line, "\r\n"), nil
	}

	var entered [2]string
	for i, prompt := range []string{"Password: ", "Repeat password: "} {
		fmt.Fprint(os.Stderr, prompt)
		password, err := term.ReadPassword(stdin)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", err
		}
		entered[i] = string(password)
	}
	if entered[0] != entered[1] {
		return "", errors.New("passwords do not match")
	}
	return entered[0], nil
}
