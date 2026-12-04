package desktop

import (
	"context"
	"testing"
	"time"

	"github.com/wt68/runcode/internal/mail"
)

func TestPrepareMailShutdownIdleDoesNotSleepBudget(t *testing.T) {
	app := New(&recordingSink{})
	app.mailCtl.dispatch = mail.NewDispatcher(nil, mail.SystemClock{}, nil, nil)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	start := time.Now()
	if err := app.prepareMailShutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("idle shutdown waited %s", elapsed)
	}
	if ctx.Err() != nil {
		t.Fatal("idle shutdown consumed the exit deadline")
	}
}

func TestPrepareMailShutdownWaitsOnlyForInFlightSend(t *testing.T) {
	app := New(&recordingSink{})
	app.mailCtl.dispatch = mail.NewDispatcher(nil, mail.SystemClock{}, nil, nil)
	app.beginMailSMTP()
	time.AfterFunc(40*time.Millisecond, app.endMailSMTP)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	start := time.Now()
	if err := app.prepareMailShutdown(ctx); err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(start)
	if elapsed < 20*time.Millisecond {
		t.Fatalf("returned before the in-flight send finished: %s", elapsed)
	}
	if elapsed > time.Second {
		t.Fatalf("waited for the exit budget instead of the send: %s", elapsed)
	}
}

func TestPrepareMailShutdownLeavesTimeToJoinDispatcher(t *testing.T) {
	app := New(&recordingSink{})
	app.mailCtl.dispatch = mail.NewDispatcher(nil, mail.SystemClock{}, nil, nil)
	app.beginMailSMTP()
	defer app.endMailSMTP()

	// 剩余时间不够留给 stopMail 去 join，就不能再睡在这封信上。
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	start := time.Now()
	if err := app.prepareMailShutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 300*time.Millisecond {
		t.Fatalf("shutdown used the join reserve: %s", elapsed)
	}
	if ctx.Err() != nil {
		t.Fatal("exit context was cancelled while a send was still in flight")
	}
}
