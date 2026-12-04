package mail

import (
	"testing"
	"time"
)

func TestApplyDraftEditPreservesOmittedFields(t *testing.T) {
	now := time.Date(2026, 12, 4, 8, 0, 0, 0, time.UTC)
	d := Draft{
		ID: "draft-1", OwnerScope: "local", AccountID: "acct-1", Revision: 2, Status: StatusDraft,
		Source:       DraftSource{ProposalMD: "模型原文"},
		Subject:      "旧主题",
		BodyMarkdown: "正文",
		To:           []MailAddress{{Name: "甲", Address: "a@example.com"}},
		Cc:           []MailAddress{{Name: "乙", Address: "b@example.com"}},
		Bcc:          []MailAddress{{Address: "c@example.com"}},
		Attachments:  []AttachmentRef{{Name: "note.txt", RelPath: "/tmp/note.txt", ByteSize: 4, ContentSHA256: "abc"}},
		SendMode:     ModeTogether, DispatchMode: ModeImmediate,
	}
	edit := DraftEdit{
		Subject:      "新主题",
		BodyMarkdown: "正文",
		To:           []MailAddress{{Address: "a@example.com"}},
		// Cc、Bcc、文件引用未出现在这次保存里。
	}
	out, err := ApplyDraftEdit(d, edit, now)
	if err != nil {
		t.Fatal(err)
	}
	if out.Subject != "新主题" {
		t.Fatalf("subject = %q", out.Subject)
	}
	if out.Source.ProposalMD != "模型原文" {
		t.Fatalf("proposal cleared: %q", out.Source.ProposalMD)
	}
	if len(out.Cc) != 1 || out.Cc[0].Address != "b@example.com" || out.Cc[0].Name != "乙" {
		t.Fatalf("cc cleared: %+v", out.Cc)
	}
	if len(out.Bcc) != 1 || out.Bcc[0].Address != "c@example.com" {
		t.Fatalf("bcc cleared: %+v", out.Bcc)
	}
	if len(out.Attachments) != 1 || out.Attachments[0].Name != "note.txt" {
		t.Fatalf("file ref cleared: %+v", out.Attachments)
	}
	if out.AccountID != "acct-1" || out.SendMode != ModeTogether {
		t.Fatalf("mode/account cleared: %+v", out)
	}
}

func TestApplyDraftEditClearsExplicitEmptyCc(t *testing.T) {
	d := Draft{
		ID: "draft-1", OwnerScope: "local", AccountID: "acct-1", Revision: 1, Status: StatusDraft,
		Subject: "主题", BodyMarkdown: "正文",
		To:       []MailAddress{{Address: "a@example.com"}},
		Cc:       []MailAddress{{Address: "b@example.com"}},
		SendMode: ModeTogether, DispatchMode: ModeImmediate,
	}
	edit := DraftEdit{
		AccountID: "acct-1", Subject: "主题", BodyMarkdown: "正文",
		To: d.To, Cc: []MailAddress{}, SendMode: ModeTogether, DispatchMode: ModeImmediate,
	}
	out, err := ApplyDraftEdit(d, edit, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Cc) != 0 {
		t.Fatalf("explicit empty cc kept: %+v", out.Cc)
	}
}
