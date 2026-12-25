package main

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"cekduitku/internal/api"
	"cekduitku/internal/auth"
	"cekduitku/internal/config"
	"cekduitku/internal/store"
	"cekduitku/web"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("berhenti", "err", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer db.Close()

	if len(args) == 3 && args[0] == "user" && args[1] == "add" {
		return addUser(db, args[2])
	}
	if len(args) > 0 {
		return errors.New("pemakaian: server [user add <username>]")
	}

	gin.SetMode(gin.ReleaseMode)
	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           api.New(db, 500*time.Millisecond, web.FS()),
		ReadHeaderTimeout: 10 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	slog.Info("mendengarkan", "addr", cfg.Listen)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// addUser membaca password dari satu baris stdin (bisa di-pipe). ponytail: input terlihat saat diketik;
// pakai golang.org/x/term kalau ingin disembunyikan.
func addUser(db *sql.DB, username string) error {
	fmt.Fprint(os.Stderr, "Password (minimal 8 karakter): ")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return fmt.Errorf("baca password: %w", err)
	}
	if err := auth.CreateUser(context.Background(), db, username, strings.TrimRight(line, "\r\n")); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "User dibuat.")
	return nil
}
