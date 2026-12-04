package desktop

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wt68/runcode/internal/mail"
	"github.com/wt68/runcode/internal/protocol"
)

func TestIndividualRecipientFailureIsNotOverallSuccess(t *testing.T) {
	st := openTempMailStore(t)
	now := time.Now().UTC()
	sub, items := seedTwoQueuedItems(t, st, now)
	snap := mail.PreparedSnapshot{
		AccountID: "acct-1", Subject: "分别", BodyMarkdown: "你好",
		SendMode: mail.ModeIndividual, DispatchMode: mail.ModeImmediate,
		ResolvedTo: []mail.MailAddress{items[0].Recipient, items[1].Recipient},
	}
	n := 0
	status, _ := deliverItemsSync(st, nil,
		func(context.Context, string) (bool, string) { return true, "" },
		func(context.Context, mail.SubmissionItem, mail.PreparedSnapshot, mail.Submission) (string, string, error) {
			n++
			if n == 1 {
				return mail.StatusFailed, "rcpt rejected", nil
			}
			return mail.StatusAccepted, "", nil
		},
		sub, snap, items,
	)
	if status == mail.StatusAccepted {
		t.Fatalf("individual partial failure reported %s", status)
	}
}

func TestCreateSubmissionFailureLeavesConfirmationRetryable(t *testing.T) {
	st := openTempMailStore(t)
	now := time.Now().UTC()
	conf := mail.Confirmation{
		ID: "conf-1", OwnerScope: mailOwnerLocal, DraftID: "draft-1", DraftRevision: 1,
		SnapshotID: "snap-1", Digest: "abc", ExpiresAtUTC: now.Add(time.Hour), CreatedAtUTC: now,
	}
	if err := st.SaveConfirmation(context.Background(), conf); err != nil {
		t.Fatal(err)
	}
	sub := mail.Submission{
		ID: "sub-1", OwnerScope: mailOwnerLocal, DraftID: "draft-1", DraftRevision: 1,
		SnapshotID: "snap-1", ConfirmationID: conf.ID, Status: mail.StatusQueued,
		CreatedAtUTC: now, UpdatedAtUTC: now,
	}
	dup := mail.SubmissionItem{
		ID: "item-same", SubmissionID: sub.ID, OwnerScope: mailOwnerLocal,
		Recipient: mail.MailAddress{Address: "a@example.com"}, Status: mail.StatusQueued,
	}
	if _, err := st.CommitConfirmedSubmission(context.Background(), sub, []mail.SubmissionItem{dup, dup}, now); err == nil {
		t.Fatal("duplicate item insert succeeded")
	}
	got, err := st.GetConfirmation(context.Background(), conf.ID, mailOwners())
	if err != nil {
		t.Fatal(err)
	}
	if got.UsedAtUTC != nil {
		t.Fatal("confirmation burned after failed submission")
	}
	okItem := dup
	okItem.ID = "item-ok"
	if _, err := st.CommitConfirmedSubmission(context.Background(), sub, []mail.SubmissionItem{okItem}, now); err != nil {
		t.Fatal(err)
	}
	got, err = st.GetConfirmation(context.Background(), conf.ID, mailOwners())
	if err != nil {
		t.Fatal(err)
	}
	if got.UsedAtUTC == nil {
		t.Fatal("confirmation still unused after successful submission")
	}
}

func TestSMTPSuccessPersistFailureIsRecoverable(t *testing.T) {
	stored, err := mail.PersistTerminalStatus(
		func(status string) error {
			if status == mail.StatusAccepted {
				return errors.New("disk full")
			}
			return nil
		},
		func() error { return nil },
		mail.StatusAccepted,
	)
	if !errors.Is(err, mail.ErrRecoverablePersist) {
		t.Fatalf("err = %v", err)
	}
	if stored == mail.StatusSending || stored == mail.StatusAccepted {
		t.Fatalf("status = %s", stored)
	}
}

func TestConfirmReturnsResultWhenDraftWriteConflicts(t *testing.T) {
	app, st := newMailConfirmApp(t)
	_, conf := seedConfirmableDraft(t, st, "draft-conflict")
	prev := saveDraftAfterConfirm
	prevSMTP := mailSMTP
	prevUnprotect := mailUnprotectSecret
	t.Cleanup(func() {
		saveDraftAfterConfirm = prev
		mailSMTP = prevSMTP
		mailUnprotectSecret = prevUnprotect
	})
	saveDraftAfterConfirm = func(context.Context, *mail.Store, mail.Draft) (mail.Draft, error) {
		return mail.Draft{}, mail.ErrConflict
	}
	// 投递成功才会停在不可再确认的状态。密码解不开会先失败，草稿被记成 failed，重试路径仍开着。
	mailUnprotectSecret = func(string) (string, bool) { return "secret", true }
	mailSMTP = acceptMailSMTP{realMailSMTP{}}

	res, err := app.ConfirmMailSend(protocol.ConfirmMailSendRequest{ConfirmationID: conf.ID})
	if err != nil {
		t.Fatal(err)
	}
	if res.SubmissionID == "" {
		t.Fatal("missing submission after draft conflict")
	}
	got, err := st.GetDraft(context.Background(), "draft-conflict", mailOwners())
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != mail.StatusAccepted {
		t.Fatalf("draft status = %s, want accepted", got.Status)
	}
	_, err = app.PrepareMailSend(protocol.PrepareMailSendRequest{DraftID: got.ID, ExpectedRevision: got.Revision})
	if err == nil || !strings.Contains(err.Error(), "不能再次确认") {
		t.Fatalf("second prepare = %v", err)
	}
}

func TestConfirmReturnsResultWhenDraftWriteFails(t *testing.T) {
	app, st := newMailConfirmApp(t)
	_, conf := seedConfirmableDraft(t, st, "draft-disk")
	prev := saveDraftAfterConfirm
	t.Cleanup(func() { saveDraftAfterConfirm = prev })
	saveDraftAfterConfirm = func(context.Context, *mail.Store, mail.Draft) (mail.Draft, error) {
		return mail.Draft{}, errors.New("disk full")
	}

	res, err := app.ConfirmMailSend(protocol.ConfirmMailSendRequest{ConfirmationID: conf.ID})
	if err != nil {
		t.Fatalf("confirm returned the draft write error: %v", err)
	}
	if res.SubmissionID == "" {
		t.Fatal("missing submission after draft write failure")
	}
}

type acceptMailSMTP struct{ realMailSMTP }

func (acceptMailSMTP) SendMessage(context.Context, string, int, string, string, mail.OutboundMessage) (mailDeliveryResult, error) {
	return mailDeliveryResult{Status: mail.StatusAccepted}, nil
}

func newMailConfirmApp(t *testing.T) (*App, *mail.Store) {
	t.Helper()
	isolateConfigDir(t)
	if err := updateRawConfig(func(cfg *desktopConfig) error {
		cfg.MailAccount = &mailAccountRecord{
			ID: "acct-1", Address: "me@example.com", Enabled: true,
			PasswordProtected: "not-a-real-blob", Host: "127.0.0.1", Port: 1,
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	app := New(&recordingSink{})
	st := openTempMailStore(t)
	mailStoreMu.Lock()
	mailStoreInst = st
	mailStoreMu.Unlock()
	t.Cleanup(func() {
		if d := app.mailDispatcher(); d != nil {
			app.mailCtl.mu.Lock()
			app.mailCtl.dispatch = nil
			app.mailCtl.store = nil
			app.mailCtl.mu.Unlock()
			d.Stop()
		}
		mailStoreMu.Lock()
		if mailStoreInst == st {
			mailStoreInst = nil
		}
		mailStoreMu.Unlock()
	})
	return app, st
}

func seedConfirmableDraft(t *testing.T, st *mail.Store, id string) (mail.Draft, mail.Confirmation) {
	t.Helper()
	ctx := context.Background()
	now := time.Now().UTC()
	d, err := st.CreateDraftFromProposal(ctx, mail.Draft{
		ID: id, OwnerScope: mailOwnerLocal, AccountID: "acct-1", Revision: 1,
		Status: mail.StatusDraft, Subject: "周报", BodyMarkdown: "正文",
		To:           []mail.MailAddress{{Address: "a@example.com"}},
		SendMode:     mail.ModeTogether,
		DispatchMode: mail.ModeImmediate,
	})
	if err != nil {
		t.Fatal(err)
	}
	snap, err := mail.BuildPreparedSnapshot(d, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SavePreparedSnapshot(ctx, snap); err != nil {
		t.Fatal(err)
	}
	conf := mail.NewConfirmation(snap, now, time.Hour)
	if err := st.SaveConfirmation(ctx, conf); err != nil {
		t.Fatal(err)
	}
	return d, conf
}

func openTempMailStore(t *testing.T) *mail.Store {
	t.Helper()
	st, err := mail.OpenStore(filepath.Join(t.TempDir(), "mail.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func seedTwoQueuedItems(t *testing.T, st *mail.Store, now time.Time) (mail.Submission, []mail.SubmissionItem) {
	t.Helper()
	ctx := context.Background()
	conf := mail.Confirmation{
		ID: "conf-ind", OwnerScope: mailOwnerLocal, DraftID: "draft-ind", DraftRevision: 1,
		SnapshotID: "snap-ind", Digest: "digest", ExpiresAtUTC: now.Add(time.Hour), CreatedAtUTC: now,
	}
	if err := st.SaveConfirmation(ctx, conf); err != nil {
		t.Fatal(err)
	}
	sub := mail.Submission{
		ID: "sub-ind", OwnerScope: mailOwnerLocal, ConfirmationID: conf.ID,
		SnapshotID: "snap-ind", Status: mail.StatusQueued, CreatedAtUTC: now, UpdatedAtUTC: now,
	}
	items := []mail.SubmissionItem{
		{ID: "item-a", SubmissionID: sub.ID, OwnerScope: mailOwnerLocal, Recipient: mail.MailAddress{Address: "a@example.com"}, Status: mail.StatusQueued},
		{ID: "item-b", SubmissionID: sub.ID, OwnerScope: mailOwnerLocal, Recipient: mail.MailAddress{Address: "b@example.com"}, Status: mail.StatusQueued},
	}
	if _, err := st.CommitConfirmedSubmission(ctx, sub, items, now); err != nil {
		t.Fatal(err)
	}
	return sub, items
}
