package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/openclaw/crawlkit/control"
	"github.com/openclaw/imsgcrawl/internal/archive"
	"github.com/openclaw/imsgcrawl/internal/messages"
)

type statusOutput struct {
	SchemaVersion string                 `json:"schema_version"`
	AppID         string                 `json:"app_id"`
	State         string                 `json:"state"`
	Summary       string                 `json:"summary"`
	Source        *messages.StatusReport `json:"source,omitempty"`
	Archive       *archive.Status        `json:"archive,omitempty"`
	Counts        []control.Count        `json:"counts,omitempty"`
	Warnings      []string               `json:"warnings,omitempty"`
	Errors        []string               `json:"errors,omitempty"`
}

func (r *runtime) runSync(args []string) error {
	fs := newFlagSet("imsgcrawl sync")
	restore := fs.Bool("restore", false, "")
	if err := fs.Parse(args); err != nil {
		return usageErr(err)
	}
	if fs.NArg() != 0 {
		return usageErr(errors.New("sync takes no arguments"))
	}
	result, err := archive.Sync(r.ctx, r.archivePath, r.dbPath, *restore)
	if err != nil {
		return err
	}
	return r.print(result)
}

func (r *runtime) runStatus(args []string) error {
	fs := newFlagSet("imsgcrawl status")
	if err := fs.Parse(args); err != nil {
		return usageErr(err)
	}
	if fs.NArg() != 0 {
		return usageErr(errors.New("status takes no arguments"))
	}
	out := statusOutput{
		SchemaVersion: control.SchemaVersion,
		AppID:         "imsgcrawl",
	}
	source, err := messages.Status(r.ctx, r.dbPath)
	if err != nil {
		out.Errors = append(out.Errors, err.Error())
	} else {
		out.Source = &source
		out.Counts = append(out.Counts,
			control.NewCount("source_handles", "Source handles", source.Handles),
			control.NewCount("source_chats", "Source chats", source.Chats),
			control.NewCount("source_messages", "Source messages", source.Messages),
		)
	}
	out.Archive, err = r.archiveStatus()
	switch {
	case err != nil:
		out.Warnings = append(out.Warnings, err.Error())
	case out.Archive == nil:
		out.Warnings = append(out.Warnings, "archive has not been synced")
	default:
		out.Counts = append(out.Counts,
			control.NewCount("archive_handles", "Archive handles", out.Archive.Handles),
			control.NewCount("archive_chats", "Archive chats", out.Archive.Chats),
			control.NewCount("archive_chat_messages", "Archive chat messages", out.Archive.ChatMessages),
			control.NewCount("archive_messages", "Archive messages", out.Archive.Messages),
		)
	}
	setStatusState(&out, err != nil)
	return r.print(out)
}

func (r *runtime) archiveStatus() (*archive.Status, error) {
	if !archive.Exists(r.archivePath) {
		return nil, nil
	}
	st, err := archive.OpenExisting(r.ctx, r.archivePath)
	if err != nil {
		return nil, fmt.Errorf("archive unreadable: %w", err)
	}
	defer st.Close()
	report, err := st.Status(r.ctx)
	if err != nil {
		return nil, fmt.Errorf("archive status failed: %w", err)
	}
	return &report, nil
}

func setStatusState(out *statusOutput, archiveProblem bool) {
	switch {
	case out.Source == nil && out.Archive == nil:
		out.State = "error"
		out.Summary = "Messages source and archive are unavailable."
	case out.Source == nil:
		out.State = "source_error"
		out.Summary = "Archive is readable, but Messages source could not be read."
	case archiveProblem:
		out.State = "archive_error"
		out.Summary = "Messages source is readable, but archive could not be read."
	case out.Archive != nil:
		out.State = "ok"
		out.Summary = "Messages source and archive are readable."
	default:
		out.State = "ok"
		out.Summary = "Messages source is readable."
	}
}

func (r *runtime) runChats(args []string) error {
	fs := newFlagSet("imsgcrawl chats")
	limitFlag := fs.Int("limit", defaultChatLimit, "")
	all := fs.Bool("all", false, "")
	if err := fs.Parse(args); err != nil {
		return usageErr(err)
	}
	if fs.NArg() != 0 {
		return usageErr(errors.New("chats takes flags only"))
	}
	limit, err := resolveListLimit(fs, "chats", *limitFlag, *all)
	if err != nil {
		return err
	}
	return r.withArchive(func(st *archive.Store) error {
		chats, err := st.Chats(r.ctx, limit)
		if err != nil {
			return err
		}
		total, err := st.CountChats(r.ctx)
		if err != nil {
			return err
		}
		return r.print(chatListOutput{
			listHeader: newListHeader("chats", len(chats), total, limit),
			Items:      chats,
		})
	})
}

func (r *runtime) runMessages(args []string) error {
	fs := newFlagSet("imsgcrawl messages")
	chatID := fs.String("chat", "", "")
	limitFlag := fs.Int("limit", defaultMessageLimit, "")
	all := fs.Bool("all", false, "")
	asc := fs.Bool("asc", false, "")
	if err := fs.Parse(args); err != nil {
		return usageErr(err)
	}
	if fs.NArg() != 0 {
		return usageErr(errors.New("messages takes flags only"))
	}
	if strings.TrimSpace(*chatID) == "" {
		return usageErr(errors.New("messages requires --chat"))
	}
	limit, err := resolveListLimit(fs, "messages", *limitFlag, *all)
	if err != nil {
		return err
	}
	return r.withArchive(func(st *archive.Store) error {
		rows, err := st.Messages(r.ctx, *chatID, limit, *asc)
		if err != nil {
			return err
		}
		chat, err := st.Chat(r.ctx, *chatID)
		if err != nil {
			return err
		}
		total, err := st.CountMessages(r.ctx, *chatID)
		if err != nil {
			return err
		}
		order := "newest-first"
		if *asc {
			order = "oldest-first"
		}
		return r.print(messageListOutput{
			listHeader: newListHeader("messages", len(rows), total, limit),
			ChatID:     *chatID,
			Chat:       &chat,
			Order:      order,
			Items:      rows,
		})
	})
}

func (r *runtime) runSearch(args []string) error {
	fs := newFlagSet("imsgcrawl search")
	limitFlag := fs.Int("limit", defaultSearchLimit, "")
	all := fs.Bool("all", false, "")
	if err := fs.Parse(args); err != nil {
		return usageErr(err)
	}
	query := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if query == "" {
		return usageErr(errors.New("search query is required"))
	}
	limit, err := resolveListLimit(fs, "search", *limitFlag, *all)
	if err != nil {
		return err
	}
	return r.withArchive(func(st *archive.Store) error {
		results, err := st.Search(r.ctx, query, limit)
		if err != nil {
			return err
		}
		total, err := st.CountSearch(r.ctx, query)
		if err != nil {
			return err
		}
		return r.print(searchListOutput{
			listHeader: newListHeader("search", len(results), total, limit),
			Query:      query,
			Items:      results,
		})
	})
}

func (r *runtime) withArchive(fn func(*archive.Store) error) error {
	st, err := archive.OpenExisting(r.ctx, r.archivePath)
	if err != nil {
		return fmt.Errorf("open archive: %w; run imsgcrawl sync first", err)
	}
	defer func() { _ = st.Close() }()
	return fn(st)
}
