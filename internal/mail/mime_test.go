package mail

import (
	"strings"
	"testing"
	"time"
)

func TestBuildOutboundMessageDedupesRcptAcrossLists(t *testing.T) {
	msg, err := BuildOutboundMessage(DisplayFrom{Name: "我", Address: "me@example.com"}, PreparedSnapshot{
		Subject:      "周报",
		BodyMarkdown: "你好",
		SendMode:     ModeTogether,
		ResolvedTo:   []MailAddress{{Name: "甲", Address: "a@example.com"}},
		ResolvedCc:   []MailAddress{{Address: "a@example.com"}, {Address: "c@example.com"}},
		ResolvedBcc:  []MailAddress{{Address: "c@example.com"}, {Address: "d@example.com"}},
	}, SubmissionItem{}, time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(msg.To, ","); got != "a@example.com,c@example.com,d@example.com" {
		t.Fatalf("RCPT = %s", got)
	}
	text := string(msg.Data)
	if strings.Count(text, "a@example.com") != 1 {
		t.Fatalf("To header repeated a@example.com:\n%s", text)
	}
	if strings.Contains(text, "Cc:") && strings.Count(text, "c@example.com") != 1 {
		t.Fatalf("Cc repeated c@example.com:\n%s", text)
	}
}
