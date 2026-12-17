package archive

import (
	"context"
	"reflect"
	"testing"
)

func TestChatActivityCountsAndOrdering(t *testing.T) {
	ctx := context.Background()
	st := openTestArchive(t, ctx)
	defer func() { _ = st.Close() }()
	_, err := st.store.DB().ExecContext(ctx, `
insert into chats(source_rowid,guid,display_name,room_name,deleted_at) values
(1,'empty','Empty',null,null),(2,'direct','Direct',null,null),
(3,'group','Group',null,null),(4,'room','Room','room',null),(5,'gone','Gone',null,'deleted');
insert into handles(source_rowid,handle,service) values (1,'alpha','test'),(2,'beta','test'),(3,'gamma','test');
insert into chat_participants(chat_rowid,handle_rowid,deleted_at) values
(2,1,null),(2,2,'deleted'),(3,1,null),(3,2,null),(3,3,null);
insert into messages(source_rowid,guid,handle_rowid,date,deleted_at) values
(1,'m1',1,10,null),(2,'m2',2,20,null),(3,'m3',1,30,'deleted'),(4,'m4',1,40,null);
insert into chat_messages(chat_rowid,message_rowid,deleted_at) values
(2,2,null),(3,1,null),(3,2,null),(3,3,null),(3,4,'deleted'),(5,4,null);`)
	if err != nil {
		t.Fatal(err)
	}
	chats, err := st.Chats(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(chats) != 4 {
		t.Fatalf("live chats = %d", len(chats))
	}
	for i, want := range []struct {
		id, kind                       string
		participants, messages, latest int64
	}{
		{"3", "group", 3, 3, 20},
		{"2", "direct", 1, 1, 20},
		{"4", "group", 0, 0, 0},
		{"1", "direct", 0, 0, 0},
	} {
		got := chats[i]
		if got.ChatID != want.id || got.Kind != want.kind || got.ParticipantCount != want.participants || got.MessageCount != want.messages || got.LatestMessageDate != want.latest {
			t.Fatalf("chat %d = %+v, want %+v", i, got, want)
		}
		single, err := st.Chat(ctx, want.id)
		if err != nil || !reflect.DeepEqual(single, got) {
			t.Fatalf("chat %s = %+v, err = %v", want.id, single, err)
		}
	}
	page, err := st.Chats(ctx, 1)
	if err != nil || !reflect.DeepEqual(page, chats[:1]) {
		t.Fatalf("first chat = %+v, err = %v", page, err)
	}
	for _, tc := range []struct{ chat, label string }{{"2", "Direct"}, {"3", "beta"}} {
		rows, err := st.Messages(ctx, tc.chat, 1, false)
		if err != nil || len(rows) != 1 || rows[0].SenderLabel != tc.label {
			t.Fatalf("messages for %s = %+v, err = %v", tc.chat, rows, err)
		}
	}
}
