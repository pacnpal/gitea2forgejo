package remote

import (
	"database/sql"
	"fmt"
	"net/url"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"

	"github.com/pacnpal/gitea2forgejo/internal/config"
)

// OpenDB opens a *sql.DB for the given config.DB and pings it with a 5s
// timeout. The returned DB uses the driver name compatible with the dialect.
func OpenDB(d config.DB) (*sql.DB, error) {
	driver := d.Dialect
	dsn := d.DSN
	if d.Dialect == "sqlite3" {
		driver = "sqlite" // modernc.org/sqlite registers itself as "sqlite"
		dsn = stripSQLiteShorthand(dsn)
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", d.Dialect, err)
	}
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetMaxOpenConns(4)
	if err := pingWithTimeout(db, 5*time.Second); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping %s: %w", d.Dialect, err)
	}
	return db, nil
}

func pingWithTimeout(db *sql.DB, d time.Duration) error {
	ch := make(chan error, 1)
	go func() { ch <- db.Ping() }()
	select {
	case err := <-ch:
		return err
	case <-time.After(d):
		return fmt.Errorf("timeout after %s", d)
	}
}

// sqliteShorthandKeys are the github.com/mattn/go-sqlite3 style DSN keys that
// modernc.org/sqlite started honoring in v1.55.0. Older releases ignored them.
// Each one runs a PRAGMA when a connection opens, and some change the database
// file itself (journal_mode=WAL converts it for good), so they could alter a
// source or target database that this tool only means to read or inspect. A
// duration such as _busy_timeout=5s also fails the open. Dropping them keeps
// the behavior the tool had with earlier driver releases.
var sqliteShorthandKeys = []string{
	"_busy_timeout", "_timeout",
	"_auto_vacuum", "_vacuum",
	"_foreign_keys", "_fk",
	"_journal_mode", "_journal",
	"_synchronous", "_sync",
	"_query_only",
}

// stripSQLiteShorthand removes sqliteShorthandKeys from a sqlite DSN's query
// string and leaves every other parameter, such as _pragma, as it was.
func stripSQLiteShorthand(dsn string) string {
	i := strings.Index(dsn, "?")
	if i < 0 {
		return dsn
	}
	q, err := url.ParseQuery(dsn[i+1:])
	if err != nil {
		return dsn
	}
	changed := false
	for _, k := range sqliteShorthandKeys {
		if _, ok := q[k]; ok {
			q.Del(k)
			changed = true
		}
	}
	if !changed {
		return dsn
	}
	if len(q) == 0 {
		return dsn[:i]
	}
	return dsn[:i+1] + q.Encode()
}
