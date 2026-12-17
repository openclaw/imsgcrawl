with activity as (
  select
    c.source_rowid,
    count(cm.message_rowid) as messages,
    coalesce(max(m.date), 0) as latest_message,
    (select count(*) from chat_participants cp
     where cp.chat_rowid = c.source_rowid and cp.deleted_at is null) as participants
  from chats c
  left join chat_messages cm on cm.chat_rowid = c.source_rowid and cm.deleted_at is null
  left join messages m on m.source_rowid = cm.message_rowid and m.deleted_at is null
  where c.deleted_at is null
  {{WHERE}}
  group by c.source_rowid
)
select
  c.source_rowid,
  c.guid,
  coalesce(nullif(trim(c.display_name), ''), nullif(trim(c.room_name), ''), nullif(trim(c.chat_identifier), ''), c.guid) as title,
  case
    when a.participants > 1 or nullif(trim(c.room_name), '') is not null then 'group'
    else 'direct'
  end as kind,
  coalesce(c.chat_identifier, ''),
  coalesce(c.room_name, ''),
  coalesce(c.service_name, ''),
  a.participants,
  a.messages,
  a.latest_message
from activity a
join chats c on c.source_rowid = a.source_rowid
order by a.latest_message desc, c.source_rowid desc
