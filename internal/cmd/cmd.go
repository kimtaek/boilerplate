package cmd

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"boilerplate/internal/logger"
	"boilerplate/internal/util"
	"boilerplate/server"
	"boilerplate/server/profile"
	"boilerplate/storage"
	"boilerplate/storage/db"
	"boilerplate/storage/db/migrations"
	"golang.org/x/crypto/bcrypt"
)

func Execute(args []string, in io.Reader, out io.Writer) error {
	flags := flag.NewFlagSet("boilerplate", flag.ContinueOnError)
	flags.SetOutput(out)
	config := flags.String("config", "", "JSON configuration file")
	if err := flags.Parse(args); err != nil {
		return err
	}
	p, err := profile.Load(*config)
	if err != nil {
		return err
	}
	args = flags.Args()
	if len(args) == 0 {
		args = []string{"serve"}
	}
	if len(args) == 2 && args[0] == "migrate" && args[1] == "plan" {
		plan, err := migrations.Plan(p.Driver)
		if err != nil {
			return err
		}
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(plan)
	}
	if !(len(args) == 1 && args[0] == "serve") && !(len(args) == 2 && args[0] == "migrate" && (args[1] == "apply" || args[1] == "verify")) && !(len(args) == 3 && args[0] == "user" && args[1] == "create-admin") {
		return errors.New("usage: boilerplate [-config config.json] [serve | migrate plan/apply/verify | user create-admin EMAIL] (password on stdin)")
	}
	if args[0] == "serve" {
		if err := p.ValidateServer(); err != nil {
			return err
		}
	}
	if p.Driver == "sqlite" {
		if err := os.MkdirAll(filepath.Dir(p.DSN), 0700); err != nil {
			return err
		}
	}
	driver, err := db.NewDBDriver(p.Driver, p.DSN)
	if err != nil {
		return err
	}
	defer driver.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := driver.Ping(ctx); err != nil {
		return errors.New("cannot reach configured database")
	}
	if args[0] == "migrate" {
		sqlDriver, ok := driver.(storage.SQLDriver)
		if !ok {
			return errors.New("migration requires SQL driver")
		}
		if args[1] == "apply" {
			err = migrations.Apply(ctx, sqlDriver)
		} else {
			err = migrations.Verify(ctx, sqlDriver)
		}
		if err != nil {
			return err
		}
		fmt.Fprintln(out, "migrate "+args[1]+": OK")
		return nil
	}
	if args[0] == "user" {
		// Administrators are provisioned explicitly, never by public registration or startup.
		scanner := bufio.NewScanner(io.LimitReader(in, 1024))
		if !scanner.Scan() {
			return errors.New("password required on stdin")
		}
		password := scanner.Text()
		email, err := util.ValidateCredentials(args[2], password, "Administrator")
		if err != nil {
			return err
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user, err := driver.CreateUser(ctx, &storage.User{Email: email, Username: "Administrator", PasswordHash: string(hash), Status: 1}, "admin")
		if err != nil {
			return errors.New("administrator creation failed; check migrations and email uniqueness")
		}
		fmt.Fprintf(out, "administrator created: id=%d\n", user.ID)
		return nil
	}
	slog.SetDefault(logger.New())
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	s, err := server.NewServer(runCtx, p, storage.New(driver))
	if err != nil {
		return errors.New("server initialization failed; check database schema, file directory and ports")
	}
	result := make(chan error, 1)
	go func() { result <- s.Start(runCtx) }()
	select {
	case <-runCtx.Done():
	case err = <-result:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			stop()
		}
	}
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if shutdownErr := s.Shutdown(shutdownCtx); shutdownErr != nil {
		return shutdownErr
	}
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
