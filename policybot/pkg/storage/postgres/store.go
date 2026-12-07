// Package postgres implements Policy Bot's storage contract using PostgreSQL.
package postgres

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"

	"istio.io/bots/policybot/pkg/storage"
)

//go:embed schema.sql
var schema string

type store struct{ db *sql.DB }

var _ storage.Store = (*store)(nil)

// NewStore opens the database and installs the schema in the DSN's search_path.
func NewStore(ctx context.Context, dsn string) (storage.Store, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	err = transact(ctx, db, func(tx *sql.Tx) error {
		// Concurrent bot starts must not race to create the same catalog entries.
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext('policybot.schema'), hashtext(current_schema()))`); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, schema)
		return err
	})
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize PostgreSQL store: %w", err)
	}
	return &store{db}, nil
}

func (s *store) Close() error { return s.db.Close() }

func transact(ctx context.Context, db *sql.DB, f func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Storage record fields map to unquoted SQL columns of the same name. Always
// project columns explicitly: deployed tables can have additional columns or a
// different column order. All identifiers here come from code, never callers.
func columns[T any]() []string {
	t := reflect.TypeFor[T]()
	names := make([]string, t.NumField())
	for i := range names {
		names[i] = t.Field(i).Name
	}
	return names
}

func insertSQL[T any](table, key string, replaceAll bool) string {
	names := columns[T]()
	params := make([]string, len(names))
	var updates []string
	keys := strings.Split(key, ", ")
	for i, col := range names {
		params[i] = "$" + strconv.Itoa(i+1)
		if !slices.Contains(keys, col) {
			updates = append(updates, col+" = EXCLUDED."+col)
		}
	}
	q := "INSERT INTO " + table + " (" + strings.Join(names, ",") + ") VALUES (" + strings.Join(params, ",") + ")"
	if !replaceAll {
		q += " ON CONFLICT (" + key + ")"
		if len(updates) == 0 {
			return q + " DO NOTHING"
		}
		q += " DO UPDATE SET " + strings.Join(updates, ",")
	}
	return q
}

func values[T any](record *T) []any {
	v := reflect.ValueOf(record).Elem()
	args := make([]any, v.NumField())
	for i := range args {
		args[i] = v.Field(i).Interface()
		switch val := args[i].(type) {
		case []string:
			args[i] = pq.Array(val)
		case []byte:
			// A run can arrive before its commit is known; Sha is NOT NULL.
			if val == nil {
				args[i] = []byte{}
			}
		case time.Time:
			// A run with no finish time must not appear in the completed-run queries.
			if v.Type().Field(i).Name == "FinishTime" && val.IsZero() {
				args[i] = nil
			}
		}
	}
	return args
}

func writeRows[T any](ctx context.Context, db *sql.DB, table, key string, records []*T, replaceAll bool) error {
	return transact(ctx, db, func(tx *sql.Tx) error {
		if replaceAll {
			// Serialize snapshot replacements, including when the table is empty.
			if _, err := tx.ExecContext(ctx, "LOCK TABLE "+table+" IN SHARE ROW EXCLUSIVE MODE"); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "DELETE FROM "+table); err != nil {
				return err
			}
		}
		if len(records) == 0 {
			return nil
		}
		stmt, err := tx.PrepareContext(ctx, insertSQL[T](table, key, replaceAll))
		if err != nil {
			return err
		}
		defer stmt.Close()
		for i, record := range records {
			if record == nil {
				return fmt.Errorf("%s: nil record at index %d", table, i)
			}
			if _, err := stmt.ExecContext(ctx, values(record)...); err != nil {
				return fmt.Errorf("write %s: %w", table, err)
			}
		}
		return nil
	})
}

type scanner interface{ Scan(...any) error }

type scanFunc func(any) error

func (f scanFunc) Scan(src any) error { return f(src) }

// Some historic nullable columns are represented by zero values in the
// Store contract rather than by a pointer or a sql.Null* field.
func zeroIfNull[T any](dest *T) scanFunc {
	return func(src any) error {
		var n sql.Null[T]
		if err := n.Scan(src); err != nil {
			return err
		}
		*dest = n.V
		return nil
	}
}

func scan[T any](row scanner) (*T, error) {
	record := new(T)
	v := reflect.ValueOf(record).Elem()
	args := make([]any, v.NumField())
	for i := range args {
		f := v.Field(i)
		switch dest := f.Addr().Interface().(type) {
		case *[]string:
			args[i] = pq.Array(dest)
		case *string:
			args[i] = zeroIfNull(dest)
		case *bool:
			args[i] = zeroIfNull(dest)
		case *int64:
			args[i] = zeroIfNull(dest)
		case *time.Time:
			args[i] = scanFunc(func(src any) error {
				var n sql.NullTime
				if err := n.Scan(src); err != nil {
					return err
				}
				*dest = n.Time.UTC()
				return nil
			})
		default:
			args[i] = dest
		}
	}
	if err := row.Scan(args...); err != nil {
		return nil, err
	}
	return record, nil
}

type rowReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readOne[T any](ctx context.Context, db rowReader, table, where string, args ...any) (*T, error) {
	r, err := scan[T](db.QueryRowContext(ctx, "SELECT "+strings.Join(columns[T](), ",")+" FROM "+table+" WHERE "+where, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return r, err
}

func query[T any](ctx context.Context, db *sql.DB, q string, cb func(*T) error, args ...any) error {
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		r, err := scan[T](rows)
		if err != nil {
			return err
		}
		if err := cb(r); err != nil {
			return err
		}
	}
	return rows.Err()
}

func selectRows[T any](ctx context.Context, db *sql.DB, from string, cb func(*T) error, args ...any) error {
	return query(ctx, db, "SELECT "+strings.Join(columns[T](), ",")+" FROM "+from, cb, args...)
}
