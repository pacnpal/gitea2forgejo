package remote

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/pacnpal/gitea2forgejo/internal/config"
)

func TestStripSQLiteShorthand(t *testing.T) {
	cases := []struct{ in, want string }{
		{"/data/gitea.db", "/data/gitea.db"},
		{"file:/data/gitea.db?_journal_mode=WAL", "file:/data/gitea.db"},
		{"/data/gitea.db?_busy_timeout=5s&_journal=wal", "/data/gitea.db"},
		{"/data/gitea.db?_txlock=immediate&_fk=1", "/data/gitea.db?_txlock=immediate"},
		{"/data/gitea.db?_pragma=busy_timeout%285000%29", "/data/gitea.db?_pragma=busy_timeout%285000%29"},
		{"/data/gitea.db?_sync=FULL&_query_only=1&_vacuum=1&_timeout=10&_synchronous=1&_foreign_keys=on&_auto_vacuum=0", "/data/gitea.db"},
	}
	for _, c := range cases {
		if got := stripSQLiteShorthand(c.in); got != c.want {
			t.Errorf("stripSQLiteShorthand(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestOpenDBLeavesJournalMode checks that a DSN asking for WAL does not change
// the journal mode of the file OpenDB opens, and that a duration-style busy
// timeout does not fail the open.
func TestOpenDBLeavesJournalMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gitea.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec("CREATE TABLE t (id INTEGER)"); err != nil {
		t.Fatal(err)
	}
	raw.Close()

	db, err := OpenDB(config.DB{Dialect: "sqlite3", DSN: path + "?_journal_mode=WAL&_busy_timeout=5s"})
	if err != nil {
		t.Fatalf("OpenDB: %v", err)
	}
	defer db.Close()
	var mode string
	if err := db.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil {
		t.Fatal(err)
	}
	if mode != "delete" {
		t.Fatalf("journal_mode = %q, want delete", mode)
	}
}
