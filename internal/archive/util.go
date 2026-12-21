package archive

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strconv"
	"strings"

	ckstore "github.com/openclaw/crawlkit/store"
)

func countActive(ctx context.Context, db *sql.DB, table string) (int64, error) {
	var count int64
	if err := db.QueryRowContext(ctx, `select count(*) from `+table+` where deleted_at is null`).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func parseChatID(value string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("chat id must be a positive integer")
	}
	return id, nil
}

func ftsQuery(query string) string {
	value, err := ckstore.FTS5Terms(query, "")
	if err != nil {
		return ckstore.FTS5Phrase(query)
	}
	return value
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func fileSize(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}
