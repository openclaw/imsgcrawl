# Archive and retention

`imsgcrawl` copies the live Messages database into a temporary read-only SQLite snapshot before reading it. `sync` then stores source-native handles, chats, participants, messages, revisions, and search data in the local archive.

On macOS, snapshots use copy-on-write clones when the source and temporary directory share a supporting filesystem, reducing temporary disk allocation. Other filesystems and cross-volume snapshots use byte copies. Both paths verify the full captured generation and recover journals only in private temporary storage; snapshot reads still scan the files, and recovery or concurrent writes can require additional disk space.

## Merge and restore

A normal sync merges the current snapshot into the archive. Rows missing from one snapshot remain in the archive because absence is not a deletion signal.

Messages can delete a handle and recreate the same service and address under a new row ID. A sync moves the archived handle, with its participants and messages, to the new row ID. If several archived handles match, the snapshot still refers to the old row ID, or the archive already uses the new ID (even in a message or participant without a matching handle), the sync fails without changing the archive.

Each archive is bound to one normalized Messages database path. Pointing it at a different source fails instead of combining unrelated message stores. Use `imsgcrawl sync --restore` only when intentionally replacing the archive with the current source snapshot or changing sources.

The archive keeps one current row per message. Historical events retain the handle ID observed at the time. If a message also appears in the new snapshot under the new handle ID, the archive records that distinct payload once. Repeated syncs of the same payload add no events.

## Deletions

The archive retains explicit deletion tombstones from the Messages sync-delete feeds and marks retracted iMessages as unsent. Chats, messages, handles, and their participant or message relationships carry `deleted_at` and `deletion_reason` where applicable. Normal reads and search omit tombstoned rows.

An ordinary incomplete snapshot does not create deletion tombstones. Only explicit source signals do.

## Edits and retractions

Message revisions are append-only events with deterministic identities. The current message row also retains Apple's edit and retraction timestamps plus raw `message_summary_info`.

Per-part `ec` edit history and `rp` retractions distinguish partial changes from fully unsent messages. The archive reconstructs the visible body from the latest edited parts while omitting retracted parts, so withdrawn text is not indexed. Unrelated summary metadata does not create revisions.

Attributed bodies preserve the complete encoded text, including leading NUL characters. Malformed UTF-8 or UTF-16 bodies are treated as unavailable rather than accepted with truncated or substituted text. UTF-16 must contain complete code units and paired surrogates. A merge retains previously archived text when an unedited body becomes unreadable; an undecodable known edit is omitted from current text and search until a readable current body is available.

Typedstream string lengths accept inline integers and the 16-bit and 32-bit integer encodings. Floating-point markers are rejected as malformed lengths.

## Paths

The defaults are:

| Data | Path |
|---|---|
| Messages source | `~/Library/Messages/chat.db` |
| Local archive | `~/.imsgcrawl/archive.db` |
| Cache | `~/.imsgcrawl/cache` |
| Logs | `~/.imsgcrawl/logs` |

Use `--db PATH` and `--archive PATH` to override the source and archive for one command.

## Privacy boundary

The archive contains message and contact data derived from the source. It is local application data, not a sanitized export. Back it up, inspect it, and disclose it with the same care as the original Messages database.
