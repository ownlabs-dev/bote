// Package testdb opens the ablage stores the tests of this module run
// against. It is the only package that imports database drivers, and only
// tests import it.
package testdb

import (
	"crypto/rand"
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib" // registers "pgx"
	_ "modernc.org/sqlite"             // registers "sqlite"

	"github.com/ownlabs-dev/ablage"
	"github.com/ownlabs-dev/ablage/memstore"
	"github.com/ownlabs-dev/ablage/sqlstore"
)

// PostgresEnv names the variable holding a Postgres DSN for the tests, e.g.
// postgres://postgres@localhost:55433/postgres?sslmode=disable. Without it
// the Postgres tests skip.
const PostgresEnv = "BOTE_TEST_POSTGRES"

// Backend opens an empty store for a test.
type Backend struct {
	Name string
	Open func(t *testing.T) ablage.Store
}

// All returns every backend: memory, SQLite (pool and one connection) and
// Postgres (skips without PostgresEnv).
func All() []Backend {
	return []Backend{
		{"Memory", func(*testing.T) ablage.Store { return memstore.New() }},
		{"SQLite", func(t *testing.T) ablage.Store { return store(t, SQLite(t), sqlstore.SQLite) }},
		{"SQLiteOneConnection", func(t *testing.T) ablage.Store {
			db := SQLite(t)
			db.SetMaxOpenConns(1)
			return store(t, db, sqlstore.SQLite)
		}},
		{"Postgres", func(t *testing.T) ablage.Store { return store(t, Postgres(t), sqlstore.Postgres) }},
	}
}

func store(t *testing.T, db *sql.DB, d sqlstore.Dialect) *sqlstore.Store {
	t.Helper()
	s, err := sqlstore.New(db, d)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// SQLite opens an empty SQLite database in a temporary file, with the
// settings apps should use with modernc.org/sqlite.
func SQLite(t *testing.T) *sql.DB {
	t.Helper()
	dsn := filepath.Join(t.TempDir(), "test.db") +
		"?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// Postgres opens a connection whose search_path is a new schema, dropped
// after the test. It skips the test without PostgresEnv.
func Postgres(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv(PostgresEnv)
	if dsn == "" {
		t.Skip(PostgresEnv + " not set")
	}
	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })
	name := "bote_test_" + strings.ToLower(rand.Text()[:10])
	if _, err := admin.Exec("CREATE SCHEMA " + name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Exec("DROP SCHEMA " + name + " CASCADE") })
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", name)
	u.RawQuery = q.Encode()
	db, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
