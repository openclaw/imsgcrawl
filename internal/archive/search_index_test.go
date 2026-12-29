package archive

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/openclaw/imsgcrawl/internal/messages"
)

func TestMergeKeepsCurrentSearchRows(t *testing.T) {
	ctx := context.Background()
	st := openTestArchive(t, ctx)
	defer st.Close()
	data := fixtureArchiveData()
	now := data.ExtractedAt
	if err := st.Import(ctx, data, now, false); err != nil {
		t.Fatal(err)
	}
	db := st.store.DB()
	assertCount(t, db, "messages_fts", 2)
	stateRows := scalar(t, db, "select count(*) from sync_state")
	before := scalar(t, db, "select total_changes()")
	if err := st.Import(ctx, messages.ArchiveData{SourcePath: data.SourcePath}, now.Add(time.Minute), false); err != nil {
		t.Fatal(err)
	}
	if changes := scalar(t, db, "select total_changes()") - before; changes != stateRows {
		t.Fatalf("empty merge changed %d rows, want only %d sync state writes", changes, stateRows)
	}
}

func TestMergeRepairsLegacySearchRows(t *testing.T) {
	ctx := context.Background()
	st := openTestArchive(t, ctx)
	defer st.Close()
	db := st.store.DB()
	if _, err := db.Exec(`
insert into messages(source_rowid, guid, text, deleted_at) values
  (-7, 'negative', 'shared', null), (1, 'collision', 'shared', null),
  (7, 'empty', null, null), (8, 'edit', 'replacement', null),
  (9, 'deleted', 'withdrawn', 'deleted'), (51, 'missing', 'retained', null);
insert into messages_fts(source_rowid, text) values
  (-7, 'shared'), (1, 'shared'), (1, 'shared'), (null, 'orphan');
insert into messages_fts(rowid, source_rowid, text) values
  (7, 7, null), (8, 8, 'obsolete'), (9, 9, 'withdrawn');`); err != nil {
		t.Fatal(err)
	}
	if err := st.Import(ctx, messages.ArchiveData{}, time.Unix(0, 0), false); err != nil {
		t.Fatal(err)
	}
	assertCount(t, db, "messages_fts", 5)
	if got := scalar(t, db, `select count(*) from messages_fts f join messages m on m.source_rowid = f.rowid
where m.deleted_at is null and f.source_rowid = m.source_rowid and f.text = coalesce(m.text, '')`); got != 5 {
		t.Fatalf("correctly indexed rows = %d, want 5", got)
	}
	if got := scalar(t, db, `select count(*) from messages_fts where messages_fts match 'obsolete OR withdrawn OR orphan'`); got != 0 {
		t.Fatalf("stale search hits = %d", got)
	}
}

func TestMergeRollsBackSearchChanges(t *testing.T) {
	ctx := context.Background()
	st := openTestArchive(t, ctx)
	defer st.Close()
	data := fixtureArchiveData()
	if err := st.Import(ctx, data, data.ExtractedAt, false); err != nil {
		t.Fatal(err)
	}
	before := archiveContents(t, st)
	if _, err := st.store.DB().Exec(`create temp trigger reject_sync before update on sync_state
begin select raise(abort, 'reject sync state'); end`); err != nil {
		t.Fatal(err)
	}
	data.Messages[0].Text = "replacement"
	err := st.Import(ctx, data, data.ExtractedAt.Add(time.Minute), false)
	if err == nil || !strings.Contains(err.Error(), "reject sync state") {
		t.Fatalf("unexpected merge error: %v", err)
	}
	assertArchiveUnchanged(t, st, before)
	for term, want := range map[string]int64{"original": 1, "replacement": 0} {
		if got, err := st.CountSearch(ctx, term); err != nil || got != want {
			t.Fatalf("search %q = %d, %v; want %d", term, got, err, want)
		}
	}
}
