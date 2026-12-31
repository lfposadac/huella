package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrations embed.FS

// migrate aplica en orden las migraciones que falten. Una migración aplicada
// nunca se edita: los cambios van en un archivo nuevo.
func migrate(ctx context.Context, db *pgxpool.Pool) error {
	if _, err := db.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	names, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)
	for _, name := range names {
		err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			// Un solo proceso migra a la vez.
			if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(7230411)`); err != nil {
				return err
			}
			var done bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name=$1)`, name).Scan(&done); err != nil || done {
				return err
			}
			sql, err := migrations.ReadFile(name)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			_, err = tx.Exec(ctx, `INSERT INTO schema_migrations (name) VALUES ($1)`, name)
			return err
		})
		if err != nil {
			return err
		}
	}
	return nil
}

var errNotFound = errors.New("no encontrado")

func isNotFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows) || errors.Is(err, errNotFound)
}

// fuelFactor busca el factor vigente de un combustible en una fecha.
func fuelFactor(ctx context.Context, q pgx.Tx, fuel, day string) (factor, error) {
	var f factor
	err := q.QueryRow(ctx, `SELECT id, fuel, unit, ttw_kg_per_unit::float8, wtt_kg_per_unit::float8, valid_from::text,
		COALESCE(valid_to::text, ''), source, version FROM fuel_factors
		WHERE fuel=$1 AND valid_from <= $2::date AND (valid_to IS NULL OR valid_to >= $2::date)`, fuel, day).
		Scan(&f.ID, &f.Fuel, &f.Unit, &f.TTWKgPerUnit, &f.WTTKgPerUnit, &f.ValidFrom, &f.ValidTo, &f.Source, &f.Version)
	return f, err
}

func trimmed(s string) string { return strings.TrimSpace(s) }

// collect lee filas en structs por posición; nunca devuelve nil (JSON []).
func collect[T any](rows pgx.Rows) ([]T, error) {
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[T])
	if out == nil {
		out = []T{}
	}
	return out, err
}

func isUnique(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505"
}

func roundTo(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	return math.Round(v*p) / p
}
