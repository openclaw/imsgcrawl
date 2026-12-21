//go:build unix

package archive

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/openclaw/imsgcrawl/internal/messages"
)

func TestSyncLockAcrossProcesses(t *testing.T) {
	if path := os.Getenv("IMSGCRAWL_TEST_LOCK"); path != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		unlock, err := lockSync(ctx, path)
		if unlock != nil {
			unlock()
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("child lock = %v", err)
		}
		return
	}
	path := filepath.Join(t.TempDir(), "archive.db")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	unlock, err := lockSync(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	cmd := exec.Command(os.Args[0], "-test.run=^TestSyncLockAcrossProcesses$")
	cmd.Env = append(os.Environ(), "IMSGCRAWL_TEST_LOCK="+path)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("child: %v\n%s", err, output)
	}
}

func TestSyncRejectsHardlinkedArchiveBeforeExtraction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "archive.db")
	st, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(path, filepath.Join(filepath.Dir(path), "alias.db")); err != nil {
		t.Fatal(err)
	}
	_, err = syncArchive(context.Background(), path, filepath.Join(t.TempDir(), "source.db"), false,
		func(context.Context, string) (messages.ArchiveData, error) {
			t.Error("hardlinked archive reached extraction")
			return messages.ArchiveData{}, nil
		})
	if err == nil {
		t.Fatal("hardlinked writable archive accepted")
	}
}

func TestSyncWaitsForLockBeforeArchiveInspection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "archive.db")
	unlock, err := lockSync(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	// Invalid bytes make any inspection before the owner's lock is released
	// fail deterministically, without depending on WAL writer timing.
	if err := os.WriteFile(path, []byte("synthetic in-progress state"), 0o600); err != nil {
		t.Fatal(err)
	}
	before := captureBundle(t, path)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_, err = syncArchive(ctx, path, filepath.Join(t.TempDir(), "source.db"), false,
		func(context.Context, string) (messages.ArchiveData, error) {
			t.Error("archive inspection and extraction must wait for the lock")
			return messages.ArchiveData{}, nil
		})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("sync inspected the archive before waiting: %v", err)
	}
	assertBundle(t, path, before)
}

func TestSyncSerializesExtractionThroughImport(t *testing.T) {
	for _, kind := range []string{"same path", "dangling symlink", "trailing space first", "trailing space second"} {
		t.Run(kind, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			root := t.TempDir()
			path := filepath.Join(root, "archive.db")
			source := filepath.Join(root, "source.db")
			first, second := path, path
			switch kind {
			case "dangling symlink":
				first = filepath.Join(root, "alias.db")
				if err := os.Symlink(filepath.Base(path), first); err != nil {
					t.Fatal(err)
				}
			case "trailing space first":
				first += " "
			case "trailing space second":
				second += " "
			}

			firstStarted, firstRelease := make(chan struct{}), make(chan struct{})
			firstDone := make(chan error, 1)
			go func() {
				_, err := syncArchive(ctx, first, source, false,
					func(ctx context.Context, _ string) (messages.ArchiveData, error) {
						close(firstStarted)
						select {
						case <-firstRelease:
						case <-ctx.Done():
							return messages.ArchiveData{}, ctx.Err()
						}
						data := fixtureArchiveData()
						data.SourcePath = source
						return data, nil
					})
				firstDone <- err
			}()
			select {
			case <-firstStarted:
			case err := <-firstDone:
				t.Fatalf("first sync did not reach extraction: %v", err)
			case <-ctx.Done():
				t.Fatalf("waiting for first extraction: %v", ctx.Err())
			}
			wait, stop := context.WithTimeout(ctx, 100*time.Millisecond)
			defer stop()
			_, err := syncArchive(wait, second, source, false, func(context.Context, string) (messages.ArchiveData, error) {
				t.Error("second extraction ran before first import")
				return messages.ArchiveData{}, nil
			})
			close(firstRelease)
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("second sync = %v", err)
			}
			select {
			case err := <-firstDone:
				if err != nil {
					t.Fatal(err)
				}
			case <-ctx.Done():
				t.Fatalf("waiting for first import: %v", ctx.Err())
			}
			if _, err := os.Stat(path + " .sync.lock"); !os.IsNotExist(err) {
				t.Fatalf("created separate whitespace lock: %v", err)
			}
			if kind == "dangling symlink" {
				if _, err := os.Stat(first + ".sync.lock"); !os.IsNotExist(err) {
					t.Fatalf("created separate symlink lock: %v", err)
				}
			}
		})
	}
}

func TestSyncReleasesLockAfterExtractionError(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "archive.db")
	source := filepath.Join(t.TempDir(), "source.db")
	want := errors.New("synthetic extraction failure")
	_, err := syncArchive(ctx, path, source, false, func(context.Context, string) (messages.ArchiveData, error) {
		return messages.ArchiveData{}, want
	})
	if !errors.Is(err, want) {
		t.Fatalf("extraction error = %v", err)
	}
	unlock, err := lockSync(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	unlock()
}
