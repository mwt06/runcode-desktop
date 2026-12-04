package mail

import (
	"errors"
	"testing"
)

func TestAggregateItemStatusesRequiresEverySuccess(t *testing.T) {
	if got := AggregateItemStatuses([]string{StatusFailed, StatusAccepted}); got == StatusAccepted {
		t.Fatalf("partial failure reported %s", got)
	}
	if got := AggregateItemStatuses([]string{StatusAccepted, StatusSending}); got == StatusAccepted {
		t.Fatalf("in-flight recipient reported %s", got)
	}
	if got := AggregateItemStatuses([]string{StatusAccepted, StatusAccepted}); got != StatusAccepted {
		t.Fatalf("all accepted = %s", got)
	}
}

func TestPersistTerminalStatusIsRecoverableAndNotStuckSending(t *testing.T) {
	var stored string
	got, err := PersistTerminalStatus(
		func(status string) error {
			if status == StatusAccepted {
				return errors.New("disk full")
			}
			stored = status
			return nil
		},
		func() error { return nil },
		StatusAccepted,
	)
	if !errors.Is(err, ErrRecoverablePersist) {
		t.Fatalf("err = %v", err)
	}
	if got == StatusSending || stored == StatusSending || stored == "" {
		t.Fatalf("stuck sending: returned %s stored %q", got, stored)
	}
	if stored != StatusUnknown {
		t.Fatalf("stored %s, want unknown", stored)
	}
}
