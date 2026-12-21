package sqlitesnapshot

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/openclaw/crawlkit/store"
)

func TestCopyWhileWriting(t *testing.T) {
	for _, tc := range []struct {
		name, setup, write, query string
		sidecars                  []string
		count, minimum, maximum   int
	}{
		{
			name: "committed WAL frames",
			setup: `pragma journal_mode=WAL; pragma wal_autocheckpoint=0; pragma cache_size=1;
create table paired(batch integer, side integer, payload blob);
with recursive n(i) as (select 1 union all select i+1 from n where i<8)
insert into paired select i, side, zeroblob(4096) from n cross join (select 1 side union all select 2);`,
			write:    "insert into paired select batch+8, 1, payload from paired where side=1",
			query:    "select count(*), min(batch), max(batch) from paired",
			sidecars: []string{"-wal", "-shm"},
			count:    16, minimum: 1, maximum: 8,
		},
		{
			name: "private journal recovery",
			setup: `pragma journal_mode=DELETE; pragma cache_size=1;
create table item(id integer primary key, value integer, payload blob);
with recursive n(i) as (select 1 union all select i+1 from n where i<32)
insert into item select i, 1, zeroblob(4096) from n;`,
			write:    "update item set value=2, payload=zeroblob(8192)",
			query:    "select count(*), min(value), max(value) from item",
			sidecars: []string{"-journal"},
			count:    32, minimum: 1, maximum: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			source := filepath.Join(t.TempDir(), "source.db")
			writer, err := sql.Open("sqlite", source)
			if err != nil {
				t.Fatal(err)
			}
			defer writer.Close()
			writer.SetMaxOpenConns(1)
			if _, err := writer.Exec(tc.setup); err != nil {
				t.Fatal(err)
			}
			tx, err := writer.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			if _, err := tx.Exec(tc.write); err != nil {
				t.Fatal(err)
			}
			before := map[string][]byte{}
			for _, suffix := range append([]string{""}, tc.sidecars...) {
				before[suffix], err = os.ReadFile(source + suffix)
				if err != nil {
					t.Fatal(err)
				}
			}
			private, cleanup, err := Copy(ctx, source)
			if err != nil {
				t.Fatal(err)
			}
			defer cleanup()
			reader, err := store.OpenReadOnly(ctx, private)
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()
			var count, minimum, maximum int
			if err := reader.DB().QueryRow(tc.query).Scan(&count, &minimum, &maximum); err != nil {
				t.Fatal(err)
			}
			if count != tc.count || minimum != tc.minimum || maximum != tc.maximum {
				t.Fatalf("uncommitted state leaked: count=%d min=%d max=%d", count, minimum, maximum)
			}
			for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
				got, err := os.ReadFile(source + suffix)
				if want, ok := before[suffix]; ok {
					if err != nil || !bytes.Equal(got, want) {
						t.Fatalf("live source changed for %q: %v", suffix, err)
					}
				} else if !os.IsNotExist(err) {
					t.Fatalf("unexpected source sidecar %q: %v", suffix, err)
				}
			}
		})
	}
}

func TestCopyPreservesCancellationDuringFinalVerification(t *testing.T) {
	source := filepath.Join(t.TempDir(), "source.db")
	if err := os.WriteFile(source, []byte("synthetic verification input"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	attempts := 0
	_, cleanup, err := copyWithVerifier(ctx, source, func(context.Context, string) error {
		attempts++
		if attempts == 5 {
			cancel()
			return ctx.Err()
		}
		return errors.New("synthetic verification retry")
	})
	cleanup()
	if attempts != 5 || !errors.Is(err, context.Canceled) {
		t.Fatalf("attempts=%d cancellation=%v", attempts, err)
	}
}
