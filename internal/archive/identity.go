package archive

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/openclaw/imsgcrawl/internal/messages"
)

func reconcileMergeIdentities(ctx context.Context, tx *sql.Tx, data messages.ArchiveData) error {
	incomingHandleRowIDs := make(map[int64]bool, len(data.Handles))
	for _, message := range data.Messages {
		incomingHandleRowIDs[message.HandleRowID] = true
		if err := validateStableRow(ctx, tx, "message", "messages", message.SourceRowID, "guid", message.GUID); err != nil {
			return err
		}
	}
	for _, chat := range data.Chats {
		if err := validateStableRow(ctx, tx, "chat", "chats", chat.SourceRowID, "guid", chat.GUID); err != nil {
			return err
		}
	}
	for _, handle := range data.Handles {
		incomingHandleRowIDs[handle.SourceRowID] = true
	}
	for _, participant := range data.Participants {
		incomingHandleRowIDs[participant.HandleRowID] = true
	}
	for _, handle := range data.Handles {
		var existingID, existingService string
		err := tx.QueryRowContext(ctx, `select handle, service from handles where source_rowid = ?`, handle.SourceRowID).Scan(&existingID, &existingService)
		rowIDFree := errors.Is(err, sql.ErrNoRows)
		if err != nil && !rowIDFree {
			return err
		}
		if !rowIDFree && (existingID != handle.ID || existingService != handle.Service) {
			return identityConflict("handle", handle.SourceRowID,
				existingService+"/"+existingID, handle.Service+"/"+handle.ID)
		}
		if strings.TrimSpace(handle.ID) == "" {
			continue
		}
		var matches, existingRowID int64
		if err := tx.QueryRowContext(ctx, `select count(*), coalesce(min(source_rowid), 0) from handles
where service = ? and handle = ? and source_rowid > 0 and source_rowid <> ?`,
			handle.Service, handle.ID, handle.SourceRowID).Scan(&matches, &existingRowID); err != nil {
			return err
		}
		if matches == 0 {
			continue
		}
		if matches == 1 && handle.SourceRowID > 0 && rowIDFree && !incomingHandleRowIDs[existingRowID] {
			if err := moveHandle(ctx, tx, existingRowID, handle.SourceRowID); err != nil {
				return err
			}
			continue
		}
		return fmt.Errorf("source handle %q also exists at rowid %d instead of only rowid %d; run imsgcrawl sync --restore to replace the archive",
			handle.Service+"/"+handle.ID, existingRowID, handle.SourceRowID)
	}
	return validateIncomingIdentities(data)
}

func moveHandle(ctx context.Context, tx *sql.Tx, fromRowID, toRowID int64) error {
	var referenced bool
	if err := tx.QueryRowContext(ctx, `select exists(select 1 from chat_participants where handle_rowid = ?1)
or exists(select 1 from messages where handle_rowid = ?1)`, toRowID).Scan(&referenced); err != nil {
		return err
	}
	if referenced {
		return fmt.Errorf("archive already refers to handle rowid %d; run imsgcrawl sync --restore to replace the archive", toRowID)
	}
	for _, statement := range []string{
		`update handles set source_rowid = ? where source_rowid = ?`,
		`update chat_participants set handle_rowid = ? where handle_rowid = ?`,
		`update messages set handle_rowid = ? where handle_rowid = ?`,
	} {
		if _, err := tx.ExecContext(ctx, statement, toRowID, fromRowID); err != nil {
			return err
		}
	}
	return nil
}

func validateStableRow(ctx context.Context, tx *sql.Tx, entity, table string, sourceRowID int64, key, stableID string) error {
	var existingID string
	err := tx.QueryRowContext(ctx, `select `+key+` from `+table+` where source_rowid = ?`, sourceRowID).Scan(&existingID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err == nil && existingID != stableID {
		return identityConflict(entity, sourceRowID, existingID, stableID)
	}
	if strings.TrimSpace(stableID) == "" {
		return nil
	}
	var existingRowID int64
	err = tx.QueryRowContext(ctx, `select source_rowid from `+table+` where `+key+` = ? and source_rowid > 0 and source_rowid <> ? order by source_rowid limit 1`, stableID, sourceRowID).Scan(&existingRowID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("source %s %q moved from rowid %d to %d; run imsgcrawl sync --restore to replace the archive", entity, stableID, existingRowID, sourceRowID)
}

func validateIncomingIdentities(data messages.ArchiveData) error {
	messageRows := map[int64]string{}
	messageGUIDs := map[string]int64{}
	for _, message := range data.Messages {
		if err := rememberStableIdentity("message", message.SourceRowID, message.GUID, messageRows, messageGUIDs); err != nil {
			return err
		}
	}
	chatRows := map[int64]string{}
	chatGUIDs := map[string]int64{}
	for _, chat := range data.Chats {
		if err := rememberStableIdentity("chat", chat.SourceRowID, chat.GUID, chatRows, chatGUIDs); err != nil {
			return err
		}
	}
	handleRows := map[int64]string{}
	handleIdentities := map[string]int64{}
	for _, handle := range data.Handles {
		identity := handle.Service + "\x00" + handle.ID
		if existing, ok := handleRows[handle.SourceRowID]; ok && existing != identity {
			return identityConflict("handle", handle.SourceRowID, existing, identity)
		}
		handleRows[handle.SourceRowID] = identity
		if strings.TrimSpace(handle.ID) != "" {
			if existing, ok := handleIdentities[identity]; ok && existing != handle.SourceRowID {
				return fmt.Errorf("source handle %q appears at rowids %d and %d; run imsgcrawl sync --restore after repairing the source",
					handle.Service+"/"+handle.ID, existing, handle.SourceRowID)
			}
			handleIdentities[identity] = handle.SourceRowID
		}
	}
	return nil
}

func rememberStableIdentity(entity string, rowID int64, stableID string, rows map[int64]string, stableIDs map[string]int64) error {
	if existing, ok := rows[rowID]; ok && existing != stableID {
		return identityConflict(entity, rowID, existing, stableID)
	}
	rows[rowID] = stableID
	if strings.TrimSpace(stableID) == "" {
		return nil
	}
	if existing, ok := stableIDs[stableID]; ok && existing != rowID {
		return fmt.Errorf("source %s %q appears at rowids %d and %d; run imsgcrawl sync --restore after repairing the source", entity, stableID, existing, rowID)
	}
	stableIDs[stableID] = rowID
	return nil
}

func identityConflict(entity string, rowID int64, existingID, incomingID string) error {
	return fmt.Errorf("source %s rowid %d changed identity from %q to %q; run imsgcrawl sync --restore to replace the archive", entity, rowID, existingID, incomingID)
}
