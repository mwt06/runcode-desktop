package desktop

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/wt68/runcode/internal/mail"
	"github.com/wt68/runcode/internal/protocol"
)

// PrepareMailSend 校验草稿修订并签发一次性 confirmationId。
// 不 SMTP；OA 锁在此与 Confirm 双检。v1 不冻结、不发送文件。
func (a *App) PrepareMailSend(req protocol.PrepareMailSendRequest) (protocol.PrepareMailSendResult, error) {
	if err := mailRefuseIfExiting(a); err != nil {
		return protocol.PrepareMailSendResult{}, wireError(err)
	}
	st, err := a.mailStore()
	if err != nil {
		return protocol.PrepareMailSendResult{}, wireError(err)
	}
	ctx := context.Background()
	d, err := st.GetDraft(ctx, req.DraftID, mailOwners())
	if err != nil {
		return protocol.PrepareMailSendResult{}, wireError(err)
	}
	if d.Revision != req.ExpectedRevision {
		return protocol.PrepareMailSendResult{}, wireError(fmt.Errorf("%w: 草稿已被其它位置更新，请刷新后重试", mail.ErrConflict))
	}
	if !draftStatusCanPrepare(d.Status) {
		return protocol.PrepareMailSendResult{}, wireError(fmt.Errorf("%w: 草稿已进入投递，不能再次确认", mail.ErrConflict))
	}
	if err := mailLiveGate(a, d); err != nil {
		return protocol.PrepareMailSendResult{}, wireError(err)
	}
	now := time.Now().UTC()
	snap, err := mail.BuildPreparedSnapshot(d, now)
	if err != nil {
		return protocol.PrepareMailSendResult{}, wireError(err)
	}
	if err := st.SavePreparedSnapshot(ctx, snap); err != nil {
		return protocol.PrepareMailSendResult{}, wireError(err)
	}
	conf := mail.NewConfirmation(snap, now, mail.ConfirmationTTL)
	if err := st.SaveConfirmation(ctx, conf); err != nil {
		return protocol.PrepareMailSendResult{}, wireError(err)
	}
	return protocol.PrepareMailSendResult{
		ConfirmationID: conf.ID,
		ExpiresAtUtc:   conf.ExpiresAtUTC.Format(time.RFC3339Nano),
		Preview:        publicMailSendPreview(d, snap),
	}, nil
}

// ConfirmMailSend 校验令牌后写入 queued/scheduled 投递意图；SMTP 由独立 dispatcher 执行。
func (a *App) ConfirmMailSend(req protocol.ConfirmMailSendRequest) (protocol.ConfirmMailSendResult, error) {
	if err := mailRefuseIfExiting(a); err != nil {
		return protocol.ConfirmMailSendResult{}, wireError(err)
	}
	id := strings.TrimSpace(req.ConfirmationID)
	if id == "" {
		return protocol.ConfirmMailSendResult{}, wireError(fmt.Errorf("%w: confirmationId", mail.ErrInvalid))
	}
	st, err := a.mailStore()
	if err != nil {
		return protocol.ConfirmMailSendResult{}, wireError(err)
	}
	// 入队前必须有派发器：否则确认成功、SMTP 永不发生（自测同步发信会掩盖此缝）。
	if err := a.ensureMailDispatcher(); err != nil {
		return protocol.ConfirmMailSendResult{}, wireError(err)
	}
	ctx := context.Background()
	now := time.Now().UTC()
	conf, err := st.GetConfirmation(ctx, id, mailOwners())
	if err != nil {
		return protocol.ConfirmMailSendResult{}, wireError(err)
	}
	d, err := st.GetDraft(ctx, conf.DraftID, mailOwners())
	if err != nil {
		return protocol.ConfirmMailSendResult{}, wireError(err)
	}
	if err := mail.ConfirmationStillValid(conf, d, now); err != nil {
		return protocol.ConfirmMailSendResult{}, wireError(err)
	}
	if err := mailLiveGate(a, d); err != nil {
		return protocol.ConfirmMailSendResult{}, wireError(err)
	}
	snap, err := st.GetPreparedSnapshot(ctx, conf.SnapshotID, mailOwners())
	if err != nil {
		return protocol.ConfirmMailSendResult{}, wireError(err)
	}
	if snap.Digest != conf.Digest || snap.DraftRevision != d.Revision {
		return protocol.ConfirmMailSendResult{}, wireError(fmt.Errorf("%w: snapshot mismatch", mail.ErrConfirmationExpired))
	}
	status := mail.StatusQueued
	if snap.DispatchMode == mail.ModeScheduledAt {
		status = mail.StatusScheduled
	}
	subID := "sub-" + mailNewID(12)
	items := buildSubmissionItems(snap, subID, status, now)
	sub := mail.Submission{
		ID: subID, OwnerScope: mailOwnerLocal, DraftID: d.ID, DraftRevision: d.Revision,
		SnapshotID: snap.ID, ConfirmationID: conf.ID, Status: status,
		CreatedAtUTC: now, UpdatedAtUTC: now,
	}
	// 先落库投递意图，成功后才消耗确认令牌。落库失败时同一令牌仍可重试。
	if _, err := st.CommitConfirmedSubmission(ctx, sub, items, now); err != nil {
		return protocol.ConfirmMailSendResult{}, wireError(err)
	}
	d.Status = status
	d.UpdatedAtUTC = now
	// 投递意图和令牌已经提交。草稿状态写失败也把这次确认的结果交回去，
	// 避免界面当成失败再开一次确认。修订冲突时改用只写状态，关掉第二条确认路径。
	if err := writeDraftDeliveryStatus(ctx, st, d, status, now); err != nil {
		debugLog("mail: draft status after confirm: %v", err)
	}

	result := protocol.ConfirmMailSendResult{
		SubmissionID: sub.ID,
		Status:       status,
		DraftID:      d.ID,
		Revision:     d.Revision,
	}
	// immediate：与「确认发送测试邮件」同路径同步 SMTP，避免只入队、派发器未跑导致「点了确认却收不到」。
	// scheduled：仍只入队，由 dispatcher 到期投递。
	if snap.DispatchMode != mail.ModeScheduledAt {
		delivStatus, detail := deliverItemsSync(st, a.holdMailAdmission, a.mailAccountGate, a.mailDeliver, sub, snap, items)
		result.Status = delivStatus
		result.Detail = detail
		return result, nil
	}
	a.wakeMailDispatcher()
	return result, nil
}

// saveDraftAfterConfirm 是确认后的草稿 CAS 写。测试可换成一次冲突或失败，不改库实现。
var saveDraftAfterConfirm = func(ctx context.Context, st *mail.Store, d mail.Draft) (mail.Draft, error) {
	return st.SaveDraft(ctx, d, d.Revision)
}

func draftStatusCanPrepare(status string) bool {
	switch status {
	case mail.StatusDraft, mail.StatusFailed, mail.StatusCancelled, mail.StatusMissed, mail.StatusScheduled:
		return true
	default:
		return false
	}
}

// writeDraftDeliveryStatus 在投递意图提交之后更新草稿状态。
// CAS 冲突时只改状态，避免修订已被别人写过的草稿仍停在可再次确认的 draft。
// 其它写失败原样返回，由调用方记日志并仍把已提交的投递结果交给用户。
func writeDraftDeliveryStatus(ctx context.Context, st *mail.Store, d mail.Draft, status string, now time.Time) error {
	d.Status = status
	d.UpdatedAtUTC = now
	if _, err := saveDraftAfterConfirm(ctx, st, d); err == nil {
		return nil
	} else if !errors.Is(err, mail.ErrConflict) {
		return err
	}
	return st.SetDraftStatus(ctx, d.ID, d.OwnerScope, status, now)
}

// deliverItemsSync 在确认线程内认领并投递（与自测信同一 SMTP 预算）；挡住 dispatcher 以免双投。
// 分别发送时任一收件人未成功，整体都不能报 accepted。
func deliverItemsSync(
	st *mail.Store,
	hold func(string) func(),
	gate func(context.Context, string) (bool, string),
	deliver func(context.Context, mail.SubmissionItem, mail.PreparedSnapshot, mail.Submission) (string, string, error),
	sub mail.Submission,
	snap mail.PreparedSnapshot,
	items []mail.SubmissionItem,
) (status, detail string) {
	var release func()
	if hold != nil {
		release = hold("confirm-immediate")
	}
	if release == nil {
		release = func() {}
	}
	defer release()

	ctx, cancel := context.WithTimeout(context.Background(), mailTestSendBudget)
	defer cancel()

	outcomes := make([]string, 0, len(items))
	var lastDetail string
	note := func(detail string) {
		if strings.TrimSpace(detail) != "" {
			lastDetail = detail
		}
	}
	for _, seed := range items {
		now := time.Now().UTC()
		claimed, err := st.ClaimItem(ctx, seed.ID, now)
		if err != nil {
			if errors.Is(err, mail.ErrConflict) {
				if cur, loadErr := st.LoadItem(ctx, seed.ID, mailOwners()); loadErr == nil {
					outcomes = append(outcomes, cur.Status)
					if cur.Status != mail.StatusAccepted {
						note(cur.BlockedReason)
					}
				} else {
					outcomes = append(outcomes, mail.StatusUnknown)
					note(err.Error())
				}
				continue
			}
			outcomes = append(outcomes, mail.StatusFailed)
			note(err.Error())
			if recErr := st.ReconcileSubmission(ctx, sub.ID, now); recErr != nil {
				note(recErr.Error())
			}
			continue
		}
		if recErr := st.ReconcileSubmission(ctx, sub.ID, now); recErr != nil {
			note(recErr.Error())
		}

		if ok, reason := gate(ctx, snap.AccountID); !ok {
			if reason == "" {
				reason = "account_unavailable"
			}
			stored, perr := mail.PersistTerminalStatus(
				func(next string) error { return st.FinishItem(ctx, claimed.ID, next, reason, now) },
				func() error { return st.ReconcileSubmission(ctx, sub.ID, now) },
				mail.StatusFailed,
			)
			outcomes = append(outcomes, stored)
			if perr != nil {
				note(perr.Error())
			} else {
				note(reason)
			}
			continue
		}
		dayKey := time.Now().In(mailQuotaLocation()).Format("2006-01-02")
		if err := st.ReserveQuota(ctx, claimed.OwnerScope, snap.AccountID, dayKey, claimed.ID, 1, mail.DailyQuotaDefault); err != nil {
			reason := "quota_reserve_failed"
			if errors.Is(err, mail.ErrQuotaExceeded) {
				reason = "quota_exceeded"
			}
			stored, perr := mail.PersistTerminalStatus(
				func(next string) error { return st.FinishItem(ctx, claimed.ID, next, reason, now) },
				func() error { return st.ReconcileSubmission(ctx, sub.ID, now) },
				mail.StatusFailed,
			)
			outcomes = append(outcomes, stored)
			if perr != nil {
				note(perr.Error())
			} else {
				note(reason)
			}
			continue
		}

		delivStatus, reason, delivErr := deliver(ctx, claimed, snap, sub)
		fin := time.Now().UTC()
		if reason == "" && delivErr != nil {
			reason = delivErr.Error()
		}
		switch delivStatus {
		case mail.StatusAccepted, mail.StatusUnknown:
			if err := st.ConsumeQuota(ctx, claimed.OwnerScope, claimed.ID); err != nil && reason == "" {
				reason = err.Error()
			}
		case mail.StatusFailed:
			if err := st.ReleaseQuota(ctx, claimed.OwnerScope, claimed.ID); err != nil && reason == "" {
				reason = err.Error()
			}
		default:
			_ = st.ConsumeQuota(ctx, claimed.OwnerScope, claimed.ID)
			delivStatus = mail.StatusUnknown
			reason = "invalid_delivery_status"
		}
		stored, perr := mail.PersistTerminalStatus(
			func(next string) error { return st.FinishItem(ctx, claimed.ID, next, reason, fin) },
			func() error { return st.ReconcileSubmission(ctx, sub.ID, fin) },
			delivStatus,
		)
		outcomes = append(outcomes, stored)
		if perr != nil {
			note(perr.Error())
		} else if stored != mail.StatusAccepted {
			note(reason)
		}
	}
	final := mail.AggregateItemStatuses(outcomes)
	if final == mail.StatusAccepted {
		lastDetail = ""
	}
	return final, lastDetail
}

func mailQuotaLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("CST", 8*3600)
	}
	return loc
}

// mailLiveGate 在 Prepare/Confirm 再过一遍账号与 OA 边界。
func mailLiveGate(a *App, d mail.Draft) error {
	if d.Source.SessionID != "" && a.oaLockedModel(d.Source.SessionID) != "" {
		return fmt.Errorf("来源会话已锁定 OA 内容，不能外发")
	}
	cfg := loadRawConfig().MailAccount
	if cfg == nil || !cfg.Enabled || strings.TrimSpace(cfg.PasswordProtected) == "" {
		return fmt.Errorf("%w: 请先在设置中接入可用邮箱账号", mail.ErrInvalid)
	}
	if strings.TrimSpace(d.AccountID) != "" && d.AccountID != cfg.ID {
		return fmt.Errorf("%w: 草稿账号与当前已保存账号不一致", mail.ErrInvalid)
	}
	if strings.TrimSpace(d.AccountID) == "" {
		return fmt.Errorf("%w: account required", mail.ErrInvalid)
	}
	return nil
}

func buildSubmissionItems(snap mail.PreparedSnapshot, subID, status string, _ time.Time) []mail.SubmissionItem {
	recipients := append([]mail.MailAddress(nil), snap.ResolvedTo...)
	if snap.SendMode == mail.ModeTogether {
		// together：一封多人，单 item 用第一个收件人代表；其余在 SMTP 步展开。
		if len(recipients) == 0 {
			return nil
		}
		it := mail.SubmissionItem{
			ID: "item-" + mailNewID(10), SubmissionID: subID, OwnerScope: mailOwnerLocal,
			Recipient: recipients[0], Status: status, ScheduledAtUTC: snap.ScheduledAtUTC,
		}
		return []mail.SubmissionItem{it}
	}
	out := make([]mail.SubmissionItem, 0, len(recipients))
	for _, r := range recipients {
		out = append(out, mail.SubmissionItem{
			ID: "item-" + mailNewID(10), SubmissionID: subID, OwnerScope: mailOwnerLocal,
			Recipient: r, Status: status, ScheduledAtUTC: snap.ScheduledAtUTC,
		})
	}
	return out
}

func publicMailSendPreview(d mail.Draft, snap mail.PreparedSnapshot) protocol.MailSendPreview {
	p := protocol.MailSendPreview{
		DraftID: d.ID, Revision: d.Revision, AccountID: snap.AccountID,
		Subject: snap.Subject, BodyMarkdown: snap.BodyMarkdown,
		To: toMailAddressViews(snap.ResolvedTo), Cc: toMailAddressViews(snap.ResolvedCc), Bcc: toMailAddressViews(snap.ResolvedBcc),
		SendMode: snap.SendMode, DispatchMode: snap.DispatchMode,
		ScheduledLocal: d.ScheduledLocal, TimeZone: d.TimeZone, Digest: snap.Digest,
	}
	if snap.ScheduledAtUTC != nil {
		p.ScheduledAtUTC = snap.ScheduledAtUTC.Format(time.RFC3339Nano)
	}
	return p
}
