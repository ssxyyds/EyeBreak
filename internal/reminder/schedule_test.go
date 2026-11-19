package reminder

import (
	"testing"
	"time"
)

var start = time.Unix(1760000000, 0)

const work = 20 * time.Minute

func deadlineIs(t *testing.T, s Schedule, want time.Time) {
	t.Helper()
	if got := s.Deadline(); !got.Equal(want) {
		t.Fatalf("deadline: %v, want %v", got, want)
	}
}

func TestDueIsIndependentOfUserAction(t *testing.T) {
	s := New(start, work)
	due := start.Add(work)
	deadlineIs(t, s, due)
	if s.Due(due.Add(-time.Millisecond)) {
		t.Fatal("sent early")
	}
	if !s.Due(due) {
		t.Fatal("missed a fresh reminder")
	}
	if s.Due(due) {
		t.Fatal("sent twice")
	}
	deadlineIs(t, s, due.Add(work))
	if !s.Due(due.Add(work)) {
		t.Fatal("schedule waited for the user to complete a break")
	}
}

func TestStaleReminderIsDropped(t *testing.T) {
	s := New(start, work)
	wake := start.Add(3 * work)
	if s.Due(wake) {
		t.Fatal("sent a missed reminder")
	}
	deadlineIs(t, s, wake.Add(work))
}

func TestPausePreservesRemainingTime(t *testing.T) {
	s := New(start, work)
	s.Pause(start.Add(3 * time.Minute))
	deadlineIs(t, s, time.Time{})
	later := start.Add(5 * work)
	if s.Due(later) || s.Snooze(later) {
		t.Fatal("paused schedules should not produce or move a reminder")
	}
	if got := s.Remaining(later); got != 17*time.Minute {
		t.Fatalf("paused remaining = %v", got)
	}
	s.Resume(later)
	deadlineIs(t, s, later.Add(17*time.Minute))
}

func TestSnoozeSchedulesExactlyOneShortInterval(t *testing.T) {
	s := New(start, work)
	due := start.Add(work)
	if !s.Due(due) || !s.Snooze(due.Add(time.Second)) || !s.Snoozed() {
		t.Fatal("snooze did not take effect")
	}
	extra := due.Add(time.Second + 5*time.Minute)
	deadlineIs(t, s, extra)
	if s.Due(extra.Add(-time.Second)) || !s.Due(extra) || s.Snoozed() {
		t.Fatal("invalid snooze delivery")
	}
	deadlineIs(t, s, extra.Add(work))
}

func TestUnlockOrWakeRestartsWithoutCatchup(t *testing.T) {
	s := New(start, work)
	s.Snooze(start.Add(time.Minute))
	s.SetAvailable(start.Add(2*time.Minute), false)
	later := start.Add(7 * work)
	deadlineIs(t, s, time.Time{})
	if s.Snooze(later) || s.Due(later) {
		t.Fatal("sent a reminder while unavailable")
	}
	s.SetAvailable(later, true)
	if s.Snoozed() || s.Due(later) {
		t.Fatal("sent or kept a stale reminder")
	}
	deadlineIs(t, s, later.Add(work))
}

func TestWakeKeepsExplicitPause(t *testing.T) {
	s := New(start, work)
	s.Pause(start.Add(time.Minute))
	s.SetAvailable(start.Add(2*time.Minute), false)
	later := start.Add(7 * work)
	s.SetAvailable(later, true)
	s.Restart(later)
	if !s.Paused() || s.Remaining(later) != 19*time.Minute {
		t.Fatal("wake lost the user's pause")
	}
	deadlineIs(t, s, time.Time{})
}

func TestResumeWhileUnavailableAndRepeatedUnlock(t *testing.T) {
	s := New(start, work)
	s.Pause(start)
	s.SetAvailable(start, false)
	s.Resume(start.Add(time.Minute))
	deadlineIs(t, s, time.Time{})
	s.SetAvailable(start.Add(2*time.Minute), true)
	s.SetAvailable(start.Add(3*time.Minute), true)
	deadlineIs(t, s, start.Add(22*time.Minute))
}

func TestIntervalChangeOnlyRearmsForNewInterval(t *testing.T) {
	s := New(start, work)
	later := start.Add(6 * time.Minute)
	s.SetInterval(later, work)
	deadlineIs(t, s, start.Add(work))
	s.SetInterval(later, 30*time.Minute)
	deadlineIs(t, s, later.Add(30*time.Minute))
	s.Pause(later)
	s.SetInterval(later.Add(time.Minute), time.Hour)
	if !s.Paused() || s.Remaining(later) != time.Hour {
		t.Fatal("paused interval did not update")
	}
}
