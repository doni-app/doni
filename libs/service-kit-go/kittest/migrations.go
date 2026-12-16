package kittest

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Migrations lê os .sql de uma pasta de migrações do Atlas, na ordem do
// nome (que começa pela data), para passar ao Postgres. O atlas.sum fica de
// fora. Assim o teste usa o mesmo banco que o cluster, sem o binário do Atlas.
//
//	pool := kittest.Postgres(t, kittest.Migrations(t, "../../../migrations")...)
func Migrations(t testing.TB, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("kittest: read migrations: %v", err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		t.Fatalf("kittest: no .sql files in %s", dir)
	}
	slices.Sort(names)
	sqls := make([]string, 0, len(names))
	for _, name := range names {
		b, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // caminho dado pelo próprio teste
		if err != nil {
			t.Fatalf("kittest: read %s: %v", name, err)
		}
		sqls = append(sqls, string(b))
	}
	return sqls
}
