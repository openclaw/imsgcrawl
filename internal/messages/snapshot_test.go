package messages

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotPathCopiesSQLiteBundle(t *testing.T) {
	source := filepath.Join(t.TempDir(), "chat.db")
	db, err := sql.Open("sqlite", source)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`pragma journal_mode=WAL; pragma wal_autocheckpoint=0;
create table handle(id text); create table chat(guid text); create table chat_handle_join(chat_id integer);
create table message(value text); insert into message values('committed in WAL')`); err != nil {
		t.Fatal(err)
	}
	before := map[string][]byte{}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		before[suffix], err = os.ReadFile(source + suffix)
		if err != nil {
			t.Fatal(err)
		}
	}
	snapshot, err := openSnapshot(context.Background(), source)
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Dir(snapshot.store.Path())
	defer func() {
		snapshot.close()
		if _, err := os.Stat(root); !os.IsNotExist(err) {
			t.Fatalf("snapshot root should be removed: %v", err)
		}
	}()
	var got string
	if err := snapshot.store.DB().QueryRow("select value from message").Scan(&got); err != nil || got != "committed in WAL" {
		t.Fatalf("snapshot value = %q, err = %v", got, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cancelled, err := openSnapshot(ctx, source)
	if err == nil {
		cancelled.close()
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled snapshot error = %v, want context.Canceled", err)
	}
	for suffix, want := range before {
		after, err := os.ReadFile(source + suffix)
		if err != nil || !bytes.Equal(after, want) {
			t.Fatalf("source %q changed: %v", suffix, err)
		}
	}
}

func TestSnapshotPathRejectsCorruption(t *testing.T) {
	source := filepath.Join(t.TempDir(), "chat.db")
	if err := os.WriteFile(source, []byte("not a database"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := openSnapshot(context.Background(), source); err == nil {
		t.Fatal("corrupt source accepted")
	}
}

func TestOpenSnapshotCleansUpMissingTable(t *testing.T) {
	source := filepath.Join(t.TempDir(), "chat.db")
	if err := os.WriteFile(source, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	if snap, err := openSnapshot(t.Context(), source); err == nil {
		snap.close()
		t.Fatal("accepted database without Messages tables")
	} else if err.Error() != "messages database is missing table handle" {
		t.Fatal(err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatalf("snapshot cleanup: files=%v, err=%v", files, err)
	}
}
