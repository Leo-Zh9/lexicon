// Command lexicon-api serves the registry, review UI and worker endpoints.
//
//	lexicon-api serve     run the HTTP server
//	lexicon-api migrate   apply MySQL and PostgreSQL migrations and exit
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

	"github.com/prometheus/client_golang/prometheus"

	"github.com/Leo-Zh9/lexicon/internal/api"
	"github.com/Leo-Zh9/lexicon/internal/db"
	"github.com/Leo-Zh9/lexicon/internal/metrics"
	"github.com/Leo-Zh9/lexicon/internal/store"
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var err error
	switch cmd {
	case "serve":
		err = serve(ctx, log)
	case "migrate":
		err = migrate(ctx, log)
	default:
		log.Error("unknown command", "command", cmd)
		os.Exit(2)
	}
	if err != nil {
		log.Error("exit", "err", err)
		os.Exit(1)
	}
}

func migrate(ctx context.Context, log *slog.Logger) error {
	my, err := db.OpenMySQL(env("MYSQL_DSN", "lexicon:lexicon@tcp(127.0.0.1:3306)/lexicon"))
	if err != nil {
		return err
	}
	defer my.Close()
	wctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	if err := db.Wait(wctx, my); err != nil {
		return err
	}
	applied, err := db.MigrateMySQL(ctx, my)
	if err != nil {
		return err
	}
	log.Info("mysql migrated", "applied", applied)
	if dsn := os.Getenv("POSTGRES_DSN"); dsn != "" {
		pg, err := db.OpenPostgres(dsn)
		if err != nil {
			return err
		}
		defer pg.Close()
		if err := db.Wait(wctx, pg); err != nil {
			return err
		}
		applied, err := db.MigratePostgres(ctx, pg)
		if err != nil {
			return err
		}
		log.Info("postgres migrated", "applied", applied)
	}
	return nil
}

func serve(ctx context.Context, log *slog.Logger) error {
	my, err := db.OpenMySQL(env("MYSQL_DSN", "lexicon:lexicon@tcp(127.0.0.1:3306)/lexicon"))
	if err != nil {
		return err
	}
	defer my.Close()
	st := store.New(my, log)
	metrics.Register(prometheus.DefaultRegisterer)
	go metrics.Sample(ctx, st, 15*time.Second, log)
	lease, err := time.ParseDuration(env("JOB_LEASE", "60s"))
	if err != nil {
		return err
	}
	srv := &api.Server{Store: st, DB: my, Log: log, WorkerToken: os.Getenv("WORKER_TOKEN"), WebDir: env("WEB_DIR", "web"), Lease: lease}
	if srv.WorkerToken == "" {
		log.Warn("WORKER_TOKEN is empty; worker endpoints will refuse every request")
	}
	hs := &http.Server{Addr: env("LISTEN_ADDR", ":8080"), Handler: srv.Router(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		hs.Shutdown(sctx)
	}()
	log.Info("listening", "addr", hs.Addr)
	if err := hs.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
