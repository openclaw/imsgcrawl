package messages

import (
	"context"
	"path/filepath"

	"github.com/openclaw/crawlkit/store"
	"github.com/openclaw/imsgcrawl/internal/sqlitesnapshot"
)

type snapshot struct {
	sourcePath string
	store      *store.Store
	cleanup    func()
}

func openSnapshot(ctx context.Context, path string) (*snapshot, error) {
	if path == "" {
		path = DefaultChatDBPath()
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	source, err := filepath.EvalSymlinks(absPath)
	if err != nil {
		return nil, err
	}
	private, cleanup, err := sqlitesnapshot.Copy(ctx, source)
	if err != nil {
		return nil, err
	}
	st, err := store.OpenReadOnly(ctx, private)
	if err != nil {
		cleanup()
		return nil, err
	}
	snap := &snapshot{source, st, cleanup}
	if err := requireTables(ctx, st.DB(), "handle", "chat", "chat_handle_join", "message"); err != nil {
		snap.close()
		return nil, err
	}
	return snap, nil
}

func (s *snapshot) close() {
	_ = s.store.Close()
	s.cleanup()
}
