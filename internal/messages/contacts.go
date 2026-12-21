package messages

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/openclaw/crawlkit/control"
)

type handleRow struct {
	ID          string
	DisplayName string
	Messages    int64
	LastMessage int64
}

func ExportContacts(ctx context.Context, path string) ([]control.Contact, error) {
	snap, err := openSnapshot(ctx, path)
	if err != nil {
		return nil, err
	}
	defer snap.close()
	rows, err := snap.store.DB().QueryContext(ctx, phoneHandleRowsSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byPhone := map[string]handleRow{}
	for rows.Next() {
		var row handleRow
		if err := rows.Scan(&row.ID, &row.DisplayName, &row.Messages, &row.LastMessage); err != nil {
			return nil, err
		}
		if !looksPhoneLike(row.ID) {
			continue
		}
		key := normalizePhone(row.ID)
		if key == "" {
			continue
		}
		if current, ok := byPhone[key]; !ok || preferHandle(row, current) {
			byPhone[key] = row
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	order := slices.Collect(maps.Keys(byPhone))
	slices.SortFunc(order, func(left, right string) int {
		if latest := cmp.Compare(byPhone[right].LastMessage, byPhone[left].LastMessage); latest != 0 {
			return latest
		}
		return strings.Compare(left, right)
	})
	out := make([]control.Contact, 0, len(order))
	for _, key := range order {
		row := byPhone[key]
		name := strings.TrimSpace(row.DisplayName)
		if name == "" {
			name = strings.TrimSpace(row.ID)
		}
		out = append(out, control.Contact{DisplayName: name, PhoneNumbers: []string{strings.TrimSpace(row.ID)}})
	}
	return out, nil
}

func preferHandle(candidate, current handleRow) bool {
	if candidate.LastMessage != current.LastMessage {
		return candidate.LastMessage > current.LastMessage
	}
	if candidate.Messages != current.Messages {
		return candidate.Messages > current.Messages
	}
	return utf8.RuneCountInString(candidate.DisplayName) > utf8.RuneCountInString(current.DisplayName)
}

func normalizePhone(phone string) string {
	var b strings.Builder
	for _, r := range phone {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return strings.TrimPrefix(b.String(), "00")
}

func looksPhoneLike(value string) bool {
	value = strings.TrimSpace(value)
	hasDigit := false
	for _, r := range value {
		switch {
		case r >= '0' && r <= '9':
			hasDigit = true
		case r == '+', r == ' ', r == '\t', r == '(', r == ')', r == '-', r == '.':
			continue
		default:
			return false
		}
	}
	return hasDigit
}
