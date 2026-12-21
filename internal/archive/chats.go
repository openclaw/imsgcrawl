package archive

import (
	"context"
	"database/sql"
	"strings"
)

func (s *Store) Chats(ctx context.Context, limit int) ([]ChatSummary, error) {
	return s.chatSummaries(ctx, "", limit)
}

func (s *Store) Chat(ctx context.Context, chatID string) (ChatSummary, error) {
	id, err := parseChatID(chatID)
	if err != nil {
		return ChatSummary{}, err
	}
	out, err := s.chatSummaries(ctx, "and c.source_rowid = ?", 0, id)
	if err != nil {
		return ChatSummary{}, err
	}
	if len(out) == 0 {
		return ChatSummary{ChatID: chatID, Title: "chat " + chatID, Kind: "unknown"}, nil
	}
	return out[0], nil
}

func (s *Store) chatSummaries(ctx context.Context, where string, limit int, args ...any) ([]ChatSummary, error) {
	query := strings.Replace(chatSummarySQL, "{{WHERE}}", where, 1)
	rows, err := s.queryList(ctx, query, limit, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ChatSummary{}
	for rows.Next() {
		var c ChatSummary
		if err := rows.Scan(&c.ChatID, &c.GUID, &c.Title, &c.Kind, &c.ChatIdentifier, &c.RoomName, &c.Service, &c.ParticipantCount, &c.MessageCount, &c.LatestMessageDate); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		out[i].ParticipantHandles, err = participantHandles(ctx, s.store.DB(), out[i].ChatID)
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func participantHandles(ctx context.Context, db *sql.DB, chatID string) ([]string, error) {
	id, err := parseChatID(chatID)
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, participantHandlesSQL, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var handle string
		if err := rows.Scan(&handle); err != nil {
			return nil, err
		}
		out = append(out, handle)
	}
	return out, rows.Err()
}
