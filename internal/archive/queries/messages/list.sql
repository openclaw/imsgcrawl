select
  m.source_rowid,
  m.guid,
  cm.chat_rowid,
  m.handle_rowid,
  coalesce(h.handle, ''),
  m.date,
  coalesce(m.service, ''),
  m.is_from_me,
  coalesce(m.text, ''),
  m.has_attachments,
  coalesce(c.display_name, ''),
  (select count(*) from chat_participants where chat_rowid = ?1 and deleted_at is null)
from chat_messages cm
join messages m on m.source_rowid = cm.message_rowid
left join handles h on h.source_rowid = m.handle_rowid and h.deleted_at is null
left join chats c on c.source_rowid = cm.chat_rowid and c.deleted_at is null
where cm.chat_rowid = ?1
  and cm.deleted_at is null
  and m.deleted_at is null
order by m.date {{ORDER}}, m.source_rowid {{ORDER}}
{{LIMIT}}
