package mail

import "fmt"

// AggregateItemStatuses 只有每一项都是 accepted 时整体才算成功。
// 任一失败优先于 unknown；仍在发送或未终态时不得报成功。
func AggregateItemStatuses(statuses []string) string {
	if len(statuses) == 0 {
		return StatusFailed
	}
	var failed, unknown, accepted, other int
	for _, st := range statuses {
		switch st {
		case StatusAccepted:
			accepted++
		case StatusFailed, StatusMissed, StatusCancelled:
			failed++
		case StatusUnknown:
			unknown++
		default:
			other++
		}
	}
	switch {
	case failed > 0:
		return StatusFailed
	case unknown > 0:
		return StatusUnknown
	case other > 0 || accepted != len(statuses):
		return StatusSending
	default:
		return StatusAccepted
	}
}

// PersistTerminalStatus 把 SMTP 终态写入存储。想写入的状态落盘失败时改记 unknown，
// 避免投递项停在 sending；无论哪一步失败都返回 ErrRecoverablePersist，不能当成成功。
func PersistTerminalStatus(finish func(status string) error, reconcile func() error, want string) (string, error) {
	if finish == nil || reconcile == nil {
		return StatusSending, fmt.Errorf("%w: missing persistence", ErrRecoverablePersist)
	}
	switch want {
	case StatusAccepted, StatusFailed, StatusUnknown, StatusMissed, StatusCancelled:
	default:
		want = StatusUnknown
	}
	if err := finish(want); err != nil {
		if want != StatusUnknown {
			if err2 := finish(StatusUnknown); err2 != nil {
				return StatusSending, fmt.Errorf("%w: %v", ErrRecoverablePersist, err)
			}
		} else {
			return StatusSending, fmt.Errorf("%w: %v", ErrRecoverablePersist, err)
		}
		if err2 := reconcile(); err2 != nil {
			return StatusUnknown, fmt.Errorf("%w: reconcile: %v", ErrRecoverablePersist, err2)
		}
		return StatusUnknown, fmt.Errorf("%w: %v", ErrRecoverablePersist, err)
	}
	if err := reconcile(); err != nil {
		return want, fmt.Errorf("%w: reconcile: %v", ErrRecoverablePersist, err)
	}
	return want, nil
}
