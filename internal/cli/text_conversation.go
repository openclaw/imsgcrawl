package cli

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/openclaw/imsgcrawl/internal/archive"
)

const objectReplacementCharacter = "\uFFFC"

func senderName(fromMe bool, label string) string {
	if fromMe {
		return "me"
	}
	label = strings.TrimSpace(label)
	if label != "" {
		return label
	}
	return "them"
}

func chatTextColumns(width int) []textColumn {
	chatWidth := 6
	kindWidth := 6
	msgsWidth := 5
	latestWidth := 16
	conversationWidth := textColumnWidth(width, chatWidth, kindWidth, msgsWidth, latestWidth)
	return []textColumn{
		{header: "chat", width: chatWidth},
		{header: "kind", width: kindWidth},
		{header: "msgs", width: msgsWidth},
		{header: "latest", width: latestWidth},
		{header: "conversation", width: conversationWidth, wrap: true},
	}
}

func messageTextColumns(width int) []textColumn {
	const dateWidth = 16
	remaining := max(47, width-dateWidth-2*len(textTableGap))
	fromWidth := min(remaining*2/5, 30, remaining-30)
	textWidth := remaining - fromWidth
	return []textColumn{
		{header: "date", width: dateWidth},
		{header: "from", width: fromWidth, wrap: true},
		{header: "text", width: textWidth, wrap: true},
	}
}

func searchTextColumns(width int) []textColumn {
	const dateWidth = 16
	remaining := max(50, width-dateWidth-3*len(textTableGap))
	fromWidth := min(remaining/4, 24)
	conversationWidth := min(max(remaining/3, 18), 52)
	textWidth := remaining - fromWidth - conversationWidth
	return []textColumn{
		{header: "date", width: dateWidth},
		{header: "from", width: fromWidth, wrap: true},
		{header: "conversation", width: conversationWidth, wrap: true},
		{header: "text", width: textWidth, wrap: true},
	}
}

func searchText(item archive.SearchResult) string {
	text := item.Text
	if text == "" {
		text = item.Snippet
	}
	return displayMessageText(text, item.HasAttachments)
}

func displayMessageText(text string, hasAttachments bool) string {
	if hasAttachments && strings.TrimSpace(strings.ReplaceAll(text, objectReplacementCharacter, "")) == "" {
		return "(attachment)"
	}
	return strings.ReplaceAll(text, objectReplacementCharacter, "[attachment]")
}

func chatConversation(item archive.ChatSummary) string {
	title := strings.TrimSpace(item.Title)
	if isMachineChatTitle(title) {
		title = ""
	}
	people := participantPreview(item.ParticipantHandles, item.ParticipantCount)
	if item.Kind == "group" {
		switch {
		case title != "" && people != "":
			return title + " (" + people + ")"
		case title != "":
			return title
		case people != "":
			return "group with " + people
		default:
			return "group chat"
		}
	}
	if title != "" {
		return title
	}
	if people != "" {
		return people
	}
	if item.ChatID != "" {
		return "chat " + item.ChatID
	}
	return "unknown chat"
}

func isMachineChatTitle(title string) bool {
	title = strings.ToLower(strings.TrimSpace(title))
	if len(title) >= 8 && strings.HasPrefix(title, "chat") && allRunes(title[4:], unicode.IsDigit) {
		return true
	}
	if len(title) >= 16 && allRunes(title, isHexRune) {
		return true
	}
	return false
}

func allRunes(value string, match func(rune) bool) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if !match(r) {
			return false
		}
	}
	return true
}

func isHexRune(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')
}

func searchConversation(item archive.SearchResult) string {
	chat := archive.ChatSummary{
		ChatID:             item.ChatID,
		Title:              item.ChatTitle,
		Kind:               item.ChatKind,
		ParticipantCount:   item.ChatParticipantCount,
		ParticipantHandles: item.ChatParticipantHandles,
	}
	return chatConversation(chat)
}

func participantPreview(handles []string, total int64) string {
	if len(handles) == 0 {
		if total > 0 {
			return fmt.Sprintf("%d people", total)
		}
		return ""
	}
	limit := min(len(handles), 4)
	parts := append([]string{}, handles[:limit]...)
	if remaining := int(total) - limit; remaining > 0 {
		parts = append(parts, fmt.Sprintf("+%d more", remaining))
	}
	return strings.Join(parts, ", ")
}
