package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"io/fs"

	"github.com/lib/pq"
	"github.com/sylvesterogoe/jsonlog"
	"starlet.sylvester.net/internal/data"
	"starlet.sylvester.net/internal/data/mailer"
	"github.com/joho/godotenv"
)

const version = "1.0.0"

type config struct {
	port          int
	env           string
	migrationsDir string
	db            struct {
		dsn             string
		maxOpenConns    int
		maxIdleConns    int
		maxConnIdleTime string
	}
	limiter struct {
		rps     float64
		burst   int
		enabled bool
	}
	smtp struct {
		host     string
		port     int
		username string
		password string
		sender   string
	}
}

type application struct {
	config config
	logger *jsonlog.Logger
	models data.Models
	mailer mailer.Mailer
	wg     sync.WaitGroup
}


func main() {
	logger := jsonlog.New(os.Stdout, jsonlog.LevelInfo)
	app := &application{logger: logger}
	
	if err := app.loadConfig(); err != nil {
		logger.PrintFatal(err, nil)
	}
	
	cfg := app.config

	// 1. Make sure the database itself exists.
	err := ensureDatabase(cfg.db.dsn, logger)
	if err != nil {
		logger.PrintFatal(err, nil)
	}

	// 2. Connect to it.
	db, err := openDB(cfg)
	if err != nil {
		logger.PrintFatal(err, nil)
	}
	defer db.Close()

	logger.PrintInfo("database connection pool established", nil)

	// 3. Apply any migrations that haven't run yet.
	err = applyMigrations(db, cfg.migrationsDir, logger)
	if err != nil {
		logger.PrintFatal(err, nil)
	}

	app = &application{
		config: cfg,
		logger: logger,
		models: data.NewModels(db),
		mailer: mailer.New(cfg.smtp.host, cfg.smtp.port, cfg.smtp.username, cfg.smtp.password, cfg.smtp.sender),
	}

	err = app.serve()
	if err != nil {
		logger.PrintFatal(err, nil)
	}
}


func (app *application) loadConfig() error {
	envFile := os.Getenv("STARLET_ENV_FILE")
	if envFile == "" {
		envFile = "../../.env"
	}
	if err := godotenv.Load(envFile); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("loading %s: %w", envFile, err)
	}

	cfg := &app.config
	var errs []string

	flag.IntVar(&cfg.port, "port", app.readEnvInt("STARLET_PORT", 4000, &errs), "API server port")
	flag.StringVar(&cfg.env, "env", app.readEnvString("STARLET_ENV", "development"), "Environment (development|staging|production)")

	flag.IntVar(&cfg.db.maxOpenConns, "maxOpenConns", app.readEnvInt("STARLET_DB_MAX_OPEN_CONNS", 25, &errs), "PostgreSQL max open connections")
	flag.IntVar(&cfg.db.maxIdleConns, "maxIdleConns", app.readEnvInt("STARLET_DB_MAX_IDLE_CONNS", 25, &errs), "PostgreSQL max idle connections")
	flag.StringVar(&cfg.db.maxConnIdleTime, "maxConnIdleTime", app.readEnvString("STARLET_DB_MAX_CONN_IDLE_TIME", "15m"), "PostgreSQL max conn idle time")
	flag.StringVar(&cfg.migrationsDir, "migrations-path", app.readEnvString("STARLET_MIGRATIONS_PATH", "migrations"), "Folder containing *.up.sql migration files")

	flag.Float64Var(&cfg.limiter.rps, "limiter-rps", app.readEnvFloat("STARLET_LIMITER_RPS", 2, &errs), "Rate limiter maximum requests per second")
	flag.IntVar(&cfg.limiter.burst, "limiter-burst", app.readEnvInt("STARLET_LIMITER_BURST", 4, &errs), "Rate limiter maximum burst")
	flag.BoolVar(&cfg.limiter.enabled, "limiter-enabled", app.readEnvBool("STARLET_LIMITER_ENABLED", true, &errs), "Enable rate limiter")

	flag.StringVar(&cfg.smtp.host, "smtp-host", app.readEnvString("STARLET_SMTP_HOST", "sandbox.smtp.mailtrap.io"), "SMTP host")
	flag.IntVar(&cfg.smtp.port, "smtp-port", app.readEnvInt("STARLET_SMTP_PORT", 2525, &errs), "SMTP port")
	flag.StringVar(&cfg.smtp.sender, "smtp-sender", app.readEnvString("STARLET_SMTP_SENDER", "Starlet <starletteam@gmail.com>"), "SMTP sender")

	// Secrets: env / .env only, no flags.
	cfg.db.dsn = app.readEnvString("STARLET_DB_DSN", "")
	cfg.smtp.username = app.readEnvString("STARLET_SMTP_USERNAME", "")
	cfg.smtp.password = app.readEnvString("STARLET_SMTP_PASSWORD", "")

	if len(errs) > 0 {
		return errors.New("invalid configuration:\n  " + strings.Join(errs, "\n  "))
	}

	flag.Parse()

	if cfg.db.dsn == "" {
		return errors.New("STARLET_DB_DSN is required")
	}

	return nil
}

// ensureDatabase creates the database named in the DSN if it doesn't exist.
// The DSN must be in URL form: postgres://user:pass@host:5432/dbname?sslmode=disable
func ensureDatabase(dsn string, logger *jsonlog.Logger) error {
	u, err := url.Parse(dsn)
	if err != nil {
		return fmt.Errorf("invalid DSN: %w", err)
	}

	dbName := strings.TrimPrefix(u.Path, "/")
	if dbName == "" {
		return errors.New("DSN must include a database name, e.g. postgres://user:pass@localhost/dbname?sslmode=disable")
	}

	adminURL := *u
	adminURL.Path = "/postgres"

	admin, err := sql.Open("postgres", adminURL.String())
	if err != nil {
		return err
	}
	defer admin.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var exists bool
	err = admin.QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", dbName).Scan(&exists)
	if err != nil {
		return fmt.Errorf("checking database existence: %w", err)
	}
	if exists {
		return nil
	}

	logger.PrintInfo("database does not exist, creating", map[string]string{"database": dbName})

	_, err = admin.ExecContext(ctx, "CREATE DATABASE "+pq.QuoteIdentifier(dbName))
	if err != nil {
		return fmt.Errorf("creating database %q: %w", dbName, err)
	}
	return nil
}

// applyMigrations runs every *.up.sql file in dir that hasn't been applied
// yet, in filename order. Each file runs in its own transaction.
func applyMigrations(db *sql.DB, dir string, logger *jsonlog.Logger) error {
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("migrations folder %q: %w", dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("migrations path %q is not a folder", dir)
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS applied_migrations (
		filename   text PRIMARY KEY,
		applied_at timestamptz NOT NULL DEFAULT now()
	)`)
	if err != nil {
		return fmt.Errorf("creating applied_migrations table: %w", err)
	}

	files, err := filepath.Glob(filepath.Join(dir, "*.up.sql"))
	if err != nil {
		return err
	}
	sort.Strings(files)

	if len(files) == 0 {
		logger.PrintInfo("no migration files found", map[string]string{"dir": dir})
		return nil
	}

	for _, path := range files {
		name := filepath.Base(path)

		var applied bool
		err := db.QueryRow(
			"SELECT EXISTS (SELECT 1 FROM applied_migrations WHERE filename = $1)", name).Scan(&applied)
		if err != nil {
			return err
		}
		if applied {
			continue
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		tx, err := db.Begin()
		if err != nil {
			return err
		}

		if _, err := tx.Exec(string(content)); err != nil {
			tx.Rollback()
			return fmt.Errorf("applying %s: %w", name, err)
		}
		if _, err := tx.Exec("INSERT INTO applied_migrations (filename) VALUES ($1)", name); err != nil {
			tx.Rollback()
			return fmt.Errorf("recording %s: %w", name, err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}

		logger.PrintInfo("applied migration", map[string]string{"file": name})
	}

	return nil
}

func openDB(cfg config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.db.dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(cfg.db.maxOpenConns)
	db.SetMaxIdleConns(cfg.db.maxIdleConns)

	duration, err := time.ParseDuration(cfg.db.maxConnIdleTime)
	if err != nil {
		return nil, err
	}
	db.SetConnMaxIdleTime(duration)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		return nil, err
	}
	return db, nil
}
