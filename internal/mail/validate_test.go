package mail

import (
	"errors"
	"strings"
	"testing"
)

func TestDedupeRecipientListsAcrossToCcBcc(t *testing.T) {
	to, cc, bcc := DedupeRecipientLists(
		[]MailAddress{{Name: "甲", Address: "A@example.com"}, {Address: "b@example.com"}},
		[]MailAddress{{Address: "a@example.com"}, {Address: "c@example.com"}},
		[]MailAddress{{Address: "c@example.com"}, {Address: "d@example.com"}},
	)
	if got := addrs(to); got != "a@example.com,b@example.com" {
		t.Fatalf("to = %s", got)
	}
	if got := addrs(cc); got != "c@example.com" {
		t.Fatalf("cc = %s", got)
	}
	if got := addrs(bcc); got != "d@example.com" {
		t.Fatalf("bcc = %s", got)
	}
	if to[0].Name != "甲" {
		t.Fatalf("kept display name %q", to[0].Name)
	}
}

func TestValidateDraftSubjectAllowsColon(t *testing.T) {
	for _, subject := range []string{"Re: hello", "会议: 周五", "http://example.com/a"} {
		if err := ValidateDraftEdit(sampleDraftEdit(subject)); err != nil {
			t.Fatalf("subject %q: %v", subject, err)
		}
	}
}

func TestValidateDraftSubjectRejectsNewlines(t *testing.T) {
	for _, subject := range []string{"周报\r\nBcc: evil@example.com", "周报\nBcc: evil@example.com"} {
		err := ValidateDraftEdit(sampleDraftEdit(subject))
		if !errors.Is(err, ErrInvalid) {
			t.Fatalf("subject %q err = %v", subject, err)
		}
		if strings.Contains(err.Error(), "冒号") {
			t.Fatalf("newline rejection blamed the colon: %v", err)
		}
	}
}

func sampleDraftEdit(subject string) DraftEdit {
	return DraftEdit{
		AccountID: "acct-1", Subject: subject, BodyMarkdown: "正文",
		To:           []MailAddress{{Address: "a@example.com"}},
		SendMode:     ModeTogether,
		DispatchMode: ModeImmediate,
	}
}

func addrs(in []MailAddress) string {
	out := make([]string, len(in))
	for i, a := range in {
		out[i] = a.Address
	}
	return joinComma(out)
}

func joinComma(in []string) string {
	if len(in) == 0 {
		return ""
	}
	s := in[0]
	for _, v := range in[1:] {
		s += "," + v
	}
	return s
}
