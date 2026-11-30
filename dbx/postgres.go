// Package dbx provides stdlib database/sql connection pool setup, generic transaction
// boundaries (ExecTx), and PostgreSQL SQLSTATE error classification helpers.
package dbx

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Config configures a database/sql connection pool.
type Config struct {
	DriverName      string
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxIdleTime time.Duration
	ConnMaxLifetime time.Duration
	PingTimeout     time.Duration
}

// OpenSQL opens a *sql.DB, applies pool settings, and verifies connectivity with PingContext.
func OpenSQL(ctx context.Context, cfg Config) (*sql.DB, error) {
	driver := cfg.DriverName
	if driver == "" {
		driver = "pgx"
	}
	db, err := sql.Open(driver, cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("dbx: open %s: %w", driver, err)
	}

	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxIdleTime > 0 {
		db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	}
	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}

	timeout := cfg.PingTimeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	pingCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("dbx: ping: %w", err)
	}
	return db, nil
}

// ExecTx runs fn inside a database transaction, rolling back on error or panic and committing on success.
func ExecTx(ctx context.Context, db *sql.DB, opts *sql.TxOptions, fn func(tx *sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("dbx: begin tx: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()

	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("dbx: tx err (%w); rollback err (%v)", err, rbErr)
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("dbx: commit tx: %w", err)
	}
	return nil
}

type sqlStateError interface {
	SQLState() string
}

// HasSQLState reports whether err (or any wrapped error) exposes a PostgreSQL SQLSTATE matching code.
// Works with pgx (pgconn.PgError), lib/pq, and custom driver errors without importing driver packages.
func HasSQLState(err error, code string) bool {
	var se sqlStateError
	return errors.As(err, &se) && se.SQLState() == code
}

// IsUniqueViolation reports whether err is PostgreSQL unique_violation (23505).
func IsUniqueViolation(err error) bool {
	return HasSQLState(err, "23505")
}

// IsForeignKeyViolation reports whether err is PostgreSQL foreign_key_violation (23503).
func IsForeignKeyViolation(err error) bool {
	return HasSQLState(err, "23503")
}

// IsDeadlock reports whether err is PostgreSQL deadlock_detected (40P01).
func IsDeadlock(err error) bool {
	return HasSQLState(err, "40P01")
}
