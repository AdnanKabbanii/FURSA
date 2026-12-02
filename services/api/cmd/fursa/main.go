// Command fursa runs the FURSA API, migrations and data ingestion.
//
//	fursa migrate          apply database migrations
//	fursa ingest [ids...]  collect approved sources (all approved when no ids given)
//	fursa serve            run the HTTP API
//	fursa worker           run the assessment job worker
//	fursa set-plan -email e -plan p   assign a plan (audited)
//	fursa assess -in f     run one bounded AI assessment (operator tool; spends credits)
//	fursa dev              migrate, ingest if empty, then serve (development only)
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fursa/fursa/services/api/internal/ai"
	"github.com/fursa/fursa/services/api/internal/auth"
	"github.com/fursa/fursa/services/api/internal/config"
	"github.com/fursa/fursa/services/api/internal/db"
	"github.com/fursa/fursa/services/api/internal/httpapi"
	"github.com/fursa/fursa/services/api/internal/ingest"
	"github.com/fursa/fursa/services/api/internal/sources"
	"github.com/fursa/fursa/services/api/internal/speech"
	"github.com/fursa/fursa/services/api/internal/workspace"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: fursa migrate | ingest [source ids] | serve | worker | dev | set-plan | assess -in file")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1], os.Args[2:]); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cmd string, args []string) error {
	// Local secrets file for development only; production uses real env vars.
	if env := os.Getenv("FURSA_ENV"); env == "" || env == "development" {
		if err := config.LoadEnvFile(".env.local"); err != nil {
			return err
		}
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cmd == "dev" && cfg.Env != "development" {
		return errors.New("dev command requires FURSA_ENV=development")
	}

	dbURL := cfg.DatabaseURL
	if cfg.EmbeddedPostgres {
		pg, url, err := startEmbedded(cfg.EmbeddedDataDir)
		if err != nil {
			return err
		}
		defer pg.Stop()
		dbURL = url
	}
	pool, err := db.Open(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	switch cmd {
	case "migrate":
		return migrate(ctx, pool)
	case "ingest":
		return runIngest(ctx, pool, cfg, args)
	case "serve":
		return serve(ctx, pool, cfg)
	case "worker":
		if err := migrate(ctx, pool); err != nil {
			return err
		}
		newWorker(pool, cfg).Run(ctx)
		return nil
	case "set-plan":
		if err := migrate(ctx, pool); err != nil {
			return err
		}
		return setPlan(ctx, pool, args)
	case "assess":
		if err := migrate(ctx, pool); err != nil {
			return err
		}
		return runAssess(ctx, pool, cfg, args)
	case "dev":
		if err := migrate(ctx, pool); err != nil {
			return err
		}
		var n int
		if err := pool.QueryRow(ctx, `select count(*) from ingest_runs where status = 'succeeded'`).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			if err := runIngest(ctx, pool, cfg, nil); err != nil {
				return err
			}
		}
		return serve(ctx, pool, cfg)
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
}

// setPlan assigns a plan to the workspace owned by an email. Plans are local
// quotas with no payment behind them (D30); every change is audited.
func setPlan(ctx context.Context, pool *pgxpool.Pool, args []string) error {
	fs := flag.NewFlagSet("set-plan", flag.ExitOnError)
	email := fs.String("email", "", "owner email")
	plan := fs.String("plan", "", "free | explorer | founder | studio")
	fs.Parse(args)
	if *email == "" || *plan == "" {
		return errors.New("usage: fursa set-plan -email owner@example.com -plan founder")
	}
	id, err := (&workspace.Service{Pool: pool}).SetPlan(ctx, strings.ToLower(*email), *plan)
	if err != nil {
		return err
	}
	slog.Info("plan set", "workspace", id, "plan", *plan)
	return nil
}

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	applied, err := db.Migrate(ctx, pool)
	for _, v := range applied {
		slog.Info("migration applied", "version", v)
	}
	return err
}

func runIngest(ctx context.Context, pool *pgxpool.Pool, cfg config.Config, ids []string) error {
	only := map[string]bool{}
	for _, id := range ids {
		only[id] = true
	}
	outcomes, err := ingest.Run(ctx, pool, sources.NewClient(cfg.UserAgent), only)
	if err != nil {
		return err
	}
	var failed []string
	for _, o := range outcomes {
		if o.Status == "failed" {
			failed = append(failed, o.SourceID)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("ingest failed for: %s", strings.Join(failed, ", "))
	}
	return nil
}

func serve(ctx context.Context, pool *pgxpool.Pool, cfg config.Config) error {
	if err := migrate(ctx, pool); err != nil {
		return err
	}
	mailer, devMailer, err := newMailer(cfg)
	if err != nil {
		return err
	}
	authSvc := &auth.Service{Pool: pool, Mailer: mailer, AppURL: cfg.AppURL}
	wsSvc := &workspace.Service{Pool: pool, Mailer: mailer, AppURL: cfg.AppURL}
	api := &httpapi.Server{
		Pool: pool, AllowedOrigins: cfg.AllowedOrigins, Auth: authSvc, Workspace: wsSvc,
		DevMailer: devMailer, SecureCookies: cfg.SecureCookies, TrustedProxyHops: cfg.TrustedProxyHops,
		AI: ai.NewClient(cfg.AnthropicKey, cfg.OpenAIKey),
	}
	if cfg.DeepgramKey != "" {
		api.Speech = speech.NewDeepgram(cfg.DeepgramKey)
	}
	if cfg.RunWorker {
		go newWorker(pool, cfg).Run(ctx)
	}
	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", cfg.HTTPAddr, "worker", cfg.RunWorker)
		errCh <- srv.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

// newMailer returns the development mailer in development. Other
// environments refuse to start until a real email provider is configured,
// because verification and reset emails would silently go nowhere.
func newMailer(cfg config.Config) (auth.Mailer, *auth.DevMailer, error) {
	if cfg.Env == "development" {
		d := &auth.DevMailer{}
		return d, d, nil
	}
	return nil, nil, errors.New("no email provider configured; FURSA_ENV must be development until one is added")
}

func newWorker(pool *pgxpool.Pool, cfg config.Config) *workspace.Worker {
	return &workspace.Worker{Pool: pool, AI: ai.NewClient(cfg.AnthropicKey, cfg.OpenAIKey)}
}

// startEmbedded runs a local Postgres with data persisted in dataDir.
func startEmbedded(dataDir string) (*embeddedpostgres.EmbeddedPostgres, string, error) {
	abs, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, "", err
	}
	const port = 54329
	pg := embeddedpostgres.NewDatabase(embeddedpostgres.DefaultConfig().
		Version(embeddedpostgres.V17).
		Port(port).
		Database("fursa").
		DataPath(filepath.Join(abs, "data")).
		RuntimePath(filepath.Join(abs, "runtime")).
		BinariesPath(filepath.Join(abs, "bin")).
		Logger(nil))
	if err := pg.Start(); err != nil {
		return nil, "", fmt.Errorf("start embedded postgres: %w", err)
	}
	return pg, fmt.Sprintf("postgres://postgres:postgres@localhost:%d/fursa?sslmode=disable", port), nil
}
