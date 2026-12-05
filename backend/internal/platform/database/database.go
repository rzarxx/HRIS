// Package database membuka pool PostgreSQL dan helper transaksi.
package database

import (
	"context"
	"fmt"

	pgxdecimal "github.com/jackc/pgx-shopspring-decimal"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rzarxx/HRIS/backend/internal/store"
)

func Open(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse DSN: %w", err)
	}
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		pgxdecimal.Register(conn.TypeMap())
		return registerEnumArrays(ctx, conn)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("buka pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

// enumArrays adalah enum yang dikirim atau dibaca sebagai array; pgx perlu mengenal tipenya lebih dulu.
// Urutan penting: tipe dasar sebelum tipe array-nya.
var enumArrays = []string{"sdm_section", "_sdm_section", "request_kind", "_request_kind"}

// registerEnumArrays mendaftarkan enum di atas. Tipe yang belum ada (database sebelum migrasi) dilewati.
func registerEnumArrays(ctx context.Context, conn *pgx.Conn) error {
	rows, err := conn.Query(ctx, "SELECT typname FROM pg_type WHERE typname = ANY($1)", enumArrays)
	if err != nil {
		return fmt.Errorf("cari tipe enum: %w", err)
	}
	present, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("cari tipe enum: %w", err)
	}
	found := make(map[string]bool, len(present))
	for _, name := range present {
		found[name] = true
	}
	for _, name := range enumArrays {
		if !found[name] {
			continue
		}
		t, err := conn.LoadType(ctx, name)
		if err != nil {
			return fmt.Errorf("muat tipe %s: %w", name, err)
		}
		conn.TypeMap().RegisterType(t)
	}
	return nil
}

// InTx menjalankan fn dalam satu transaksi; rollback bila fn mengembalikan error.
func InTx(ctx context.Context, pool *pgxpool.Pool, fn func(q *store.Queries) error) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		return fn(store.New(tx))
	})
}
