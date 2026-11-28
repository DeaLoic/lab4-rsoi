// Package postgres contains the shared database helper: pool creation
// with connection retries, automatic database creation and startup migrations.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	connectAttempts = 10
	connectTimeout  = time.Second

	errCodeInvalidCatalogName = "3D000" // database does not exist
	errCodeDuplicateDatabase  = "42P04" // already created concurrently
)

// Connect creates a pool for the database in url. If the database does not
// exist, it is created first via the maintenance "postgres" database.
func Connect(ctx context.Context, dbURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return nil, fmt.Errorf("parse url: %w", err)
	}

	err = ping(ctx, pool)
	if isDatabaseNotExist(err) {
		log.Printf("database does not exist, creating: %v", err)
		if cerr := createDatabase(ctx, dbURL); cerr != nil {
			pool.Close()
			return nil, fmt.Errorf("create database: %w", cerr)
		}
		err = ping(ctx, pool)
	}
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres unreachable: %w", err)
	}
	return pool, nil
}

// Migrate sequentially executes idempotent SQL statements.
func Migrate(ctx context.Context, pool *pgxpool.Pool, statements []string) error {
	for i, s := range statements {
		if _, err := pool.Exec(ctx, s); err != nil {
			return fmt.Errorf("migration #%d: %w", i, err)
		}
	}
	return nil
}

// ping waits for the database with retries; a missing database is reported
// immediately instead of being retried.
func ping(ctx context.Context, pool *pgxpool.Pool) error {
	var err error
	for i := 1; i <= connectAttempts; i++ {
		pingCtx, cancel := context.WithTimeout(ctx, connectTimeout)
		err = pool.Ping(pingCtx)
		cancel()
		if err == nil {
			return nil
		}
		if isDatabaseNotExist(err) {
			return err
		}
		log.Printf("postgres not ready (attempt %d/%d): %v", i, connectAttempts, err)
		time.Sleep(connectTimeout)
	}
	return err
}

func isDatabaseNotExist(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == errCodeInvalidCatalogName
}

// createDatabase connects to the maintenance "postgres" database
// and executes CREATE DATABASE for the database from dbURL.
func createDatabase(ctx context.Context, dbURL string) error {
	u, err := url.Parse(dbURL)
	if err != nil {
		return err
	}
	name := strings.TrimPrefix(u.Path, "/")
	if name == "" {
		return errors.New("no database name in DATABASE_URL")
	}

	u.Path = "/postgres"
	admin, err := pgx.Connect(ctx, u.String())
	if err != nil {
		return err
	}
	defer admin.Close(ctx)

	_, err = admin.Exec(ctx, fmt.Sprintf("CREATE DATABASE %s", pgx.Identifier{name}.Sanitize()))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == errCodeDuplicateDatabase {
		return nil // база уже создана параллельным сервисом
	}
	return err
}
