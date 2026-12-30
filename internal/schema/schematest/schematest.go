// Package schematest opens test databases that already have the current schema.
package schematest

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/schema"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// template is a database file with the current schema. Building one takes
// seconds under the race detector, so each test binary does it once.
var template = sync.OnceValues(func() ([]byte, error) {
	dir, err := os.MkdirTemp("", "neoagent-schema-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	ctx := context.Background()
	path := filepath.Join(dir, "template.db")
	db, err := dbx.Open(ctx, path, dbx.Options{})
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if err := schema.Ensure(ctx, db.W); err != nil {
		return nil, err
	}
	// Everything has to be in the file itself, not in its write-ahead log.
	if _, err := db.W.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
})

// Open creates a database with the current schema at path and closes it when
// the test ends.
func Open(t testing.TB, path string) *dbx.DB {
	t.Helper()
	data, err := template()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := dbx.Open(context.Background(), path, dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
