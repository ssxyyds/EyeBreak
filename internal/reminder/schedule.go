// Package reminder owns scheduling policy without depending on timers or Windows.
package reminder

import "time"

const (
	SnoozeDuration = 5 * time.Minute
	// A callback that arrives much later than its deadline is stale. This also
	// covers missed sleep messages and delayed delivery during system resume.
	lateGrace = 15 * time.Second
)

type Schedule struct {
	interval  time.Duration
	deadline  time.Time
	pausedFor time.Duration
	available bool
	paused    bool
	snoozed   bool
}

func New(now time.Time, interval time.Duration) Schedule {
	return Schedule{interval: interval, deadline: now.Add(interval), available: true}
}

func (s *Schedule) Deadline() time.Time { return s.deadline }
func (s *Schedule) Paused() bool        { return s.paused }
func (s *Schedule) Available() bool     { return s.available }
func (s *Schedule) Snoozed() bool       { return s.snoozed }

func (s *Schedule) Remaining(now time.Time) time.Duration {
	if s.paused {
		return s.pausedFor
	}
	if s.deadline.IsZero() {
		return 0
	}
	return max(0, s.deadline.Sub(now))
}

func (s *Schedule) Pause(now time.Time) {
	if s.paused {
		return
	}
	s.pausedFor = s.interval
	if !s.deadline.IsZero() {
		s.pausedFor = s.Remaining(now)
	}
	s.paused = true
	s.deadline = time.Time{}
}

func (s *Schedule) Resume(now time.Time) {
	if !s.paused {
		return
	}
	s.paused = false
	if s.available {
		s.deadline = now.Add(s.pausedFor)
	} else {
		s.snoozed = false
	}
}

func (s *Schedule) Snooze(now time.Time) bool {
	if s.paused || !s.available {
		return false
	}
	s.snoozed = true
	s.deadline = now.Add(SnoozeDuration)
	return true
}

func (s *Schedule) SetAvailable(now time.Time, available bool) {
	if s.available == available {
		return
	}
	s.available = available
	if !available {
		s.deadline = time.Time{}
		return
	}
	s.Restart(now)
}

// Restart drops missed reminders without overriding an intentional pause.
func (s *Schedule) Restart(now time.Time) {
	if s.paused {
		return
	}
	s.snoozed = false
	if s.available {
		s.deadline = now.Add(s.interval)
	}
}

func (s *Schedule) SetInterval(now time.Time, interval time.Duration) {
	if s.interval == interval {
		return
	}
	s.interval = interval
	if s.paused {
		s.pausedFor = interval
		s.snoozed = false
		return
	}
	s.Restart(now)
}

// Due consumes at most one deadline; notification delivery does not affect
// the following interval, even when the shell suppresses the notification.
func (s *Schedule) Due(now time.Time) bool {
	if s.deadline.IsZero() || now.Before(s.deadline) {
		return false
	}
	fresh := now.Sub(s.deadline) <= lateGrace
	s.Restart(now)
	return fresh
}
