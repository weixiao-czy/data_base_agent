package main

import (
	"context"
	"testing"
	"time"
)

func TestJobCancellationAndReuse(t *testing.T) {
	a := testApp(t)
	first, finish, err := a.startJob("first", time.Minute, "busy")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := first.Deadline(); !ok {
		t.Fatal("missing timeout")
	}
	other, release, err := a.startJob("other", 0, "busy")
	if err != nil {
		t.Fatal(err)
	}
	defer release()

	a.CancelJob("first")
	if first.Err() != context.Canceled || other.Err() != nil {
		t.Fatal("incorrect cancellation scope")
	}
	if _, _, err := a.startJob("first", 0, "busy"); err == nil || err.Error() != "busy" {
		t.Fatal("ID released before cleanup")
	}
	finish()

	next, cleanup, err := a.startJob("first", 0, "busy")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	a.Cancel()
	if next.Err() != context.Canceled || other.Err() != context.Canceled {
		t.Fatal("cancel missed an active job")
	}
}
