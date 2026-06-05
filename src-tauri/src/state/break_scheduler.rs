use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum AppStatus {
    Running,
    Paused,
    Break,
    Snoozed,
    Disabled,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum SchedulerEvent {
    None,
    BreakStarted,
    BreakCompleted,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct SchedulerSnapshot {
    pub status: AppStatus,
    pub now: i64,
    pub next_break_at: Option<i64>,
    pub break_ends_at: Option<i64>,
    pub paused_remaining_seconds: Option<i64>,
    pub paused_from: Option<AppStatus>,
    pub work_interval_minutes: u16,
    pub break_duration_seconds: u16,
    pub breaks_taken_today: u16,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct BreakScheduler {
    pub status: AppStatus,
    pub next_break_at: Option<i64>,
    pub break_ends_at: Option<i64>,
    pub paused_remaining_seconds: Option<i64>,
    paused_from: Option<AppStatus>,
    pub work_interval_minutes: u16,
    pub break_duration_seconds: u16,
    pub breaks_taken_today: u16,
}

impl BreakScheduler {
    pub fn new(now: i64, work_interval_minutes: u16, break_duration_seconds: u16) -> Self {
        Self {
            status: AppStatus::Running,
            next_break_at: Some(now + i64::from(work_interval_minutes) * 60),
            break_ends_at: None,
            paused_remaining_seconds: None,
            paused_from: None,
            work_interval_minutes,
            break_duration_seconds,
            breaks_taken_today: 0,
        }
    }

    pub fn tick(&mut self, now: i64) -> SchedulerEvent {
        if self.status == AppStatus::Running
            && self.next_break_at.is_some_and(|target| now >= target)
        {
            return self.start_break(now);
        }

        if self.status == AppStatus::Break && self.break_ends_at.is_some_and(|target| now >= target)
        {
            self.complete_break(now);
            return SchedulerEvent::BreakCompleted;
        }

        SchedulerEvent::None
    }

    pub fn start_break(&mut self, now: i64) -> SchedulerEvent {
        if self.status == AppStatus::Break {
            return SchedulerEvent::None;
        }

        self.status = AppStatus::Break;
        self.next_break_at = None;
        self.break_ends_at = Some(now + i64::from(self.break_duration_seconds));
        self.paused_remaining_seconds = None;
        self.paused_from = None;

        SchedulerEvent::BreakStarted
    }

    pub fn pause(&mut self, now: i64) {
        if self.status == AppStatus::Paused {
            return;
        }

        let paused_from = self.status;
        let remaining = match self.status {
            AppStatus::Break => self
                .break_ends_at
                .map(|target| (target - now).max(0))
                .unwrap_or_else(|| i64::from(self.break_duration_seconds)),
            _ => self
                .next_break_at
                .map(|target| (target - now).max(0))
                .or(self.paused_remaining_seconds)
                .unwrap_or_else(|| i64::from(self.work_interval_minutes) * 60),
        };

        self.status = AppStatus::Paused;
        self.next_break_at = None;
        self.break_ends_at = None;
        self.paused_remaining_seconds = Some(remaining);
        self.paused_from = Some(paused_from);
    }

    pub fn resume(&mut self, now: i64) {
        let remaining = self
            .paused_remaining_seconds
            .take()
            .unwrap_or_else(|| i64::from(self.work_interval_minutes) * 60);

        if self.paused_from.take() == Some(AppStatus::Break) {
            self.status = AppStatus::Break;
            self.next_break_at = None;
            self.break_ends_at = Some(now + remaining.max(0));
            return;
        }

        self.status = AppStatus::Running;
        self.next_break_at = Some(now + remaining.max(0));
        self.break_ends_at = None;
    }

    pub fn complete_break(&mut self, now: i64) {
        self.status = AppStatus::Running;
        self.breaks_taken_today = self.breaks_taken_today.saturating_add(1);
        self.next_break_at = Some(now + i64::from(self.work_interval_minutes) * 60);
        self.break_ends_at = None;
        self.paused_remaining_seconds = None;
        self.paused_from = None;
    }

    pub fn skip_break(&mut self, now: i64) {
        self.status = AppStatus::Running;
        self.next_break_at = Some(now + i64::from(self.work_interval_minutes) * 60);
        self.break_ends_at = None;
        self.paused_remaining_seconds = None;
        self.paused_from = None;
    }

    pub fn apply_config(
        &mut self,
        now: i64,
        work_interval_minutes: u16,
        break_duration_seconds: u16,
    ) {
        self.work_interval_minutes = work_interval_minutes;
        self.break_duration_seconds = break_duration_seconds;

        match self.status {
            AppStatus::Running => {
                self.next_break_at = Some(now + i64::from(work_interval_minutes) * 60);
            }
            AppStatus::Break => {
                self.break_ends_at = Some(now + i64::from(break_duration_seconds));
            }
            AppStatus::Paused => {
                self.paused_remaining_seconds
                    .get_or_insert_with(|| i64::from(work_interval_minutes) * 60);
            }
            AppStatus::Snoozed | AppStatus::Disabled => {}
        }
    }

    pub fn snapshot(&self, now: i64) -> SchedulerSnapshot {
        SchedulerSnapshot {
            status: self.status,
            now,
            next_break_at: self.next_break_at,
            break_ends_at: self.break_ends_at,
            paused_remaining_seconds: self.paused_remaining_seconds,
            paused_from: self.paused_from,
            work_interval_minutes: self.work_interval_minutes,
            break_duration_seconds: self.break_duration_seconds,
            breaks_taken_today: self.breaks_taken_today,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn new_scheduler_starts_running_with_absolute_next_break() {
        let now = 1_000_000;
        let scheduler = BreakScheduler::new(now, 20, 20);

        assert_eq!(scheduler.status, AppStatus::Running);
        assert_eq!(scheduler.next_break_at, Some(now + 20 * 60));
        assert_eq!(scheduler.break_ends_at, None);
    }

    #[test]
    fn due_scheduler_enters_break() {
        let now = 1_000_000;
        let mut scheduler = BreakScheduler::new(now, 20, 20);

        let event = scheduler.tick(now + 20 * 60);

        assert_eq!(scheduler.status, AppStatus::Break);
        assert_eq!(scheduler.break_ends_at, Some(now + 20 * 60 + 20));
        assert_eq!(event, SchedulerEvent::BreakStarted);
    }

    #[test]
    fn completing_break_schedules_next_work_interval() {
        let now = 1_000_000;
        let mut scheduler = BreakScheduler::new(now, 20, 20);
        scheduler.tick(now + 20 * 60);

        scheduler.complete_break(now + 20 * 60 + 8);

        assert_eq!(scheduler.status, AppStatus::Running);
        assert_eq!(scheduler.breaks_taken_today, 1);
        assert_eq!(scheduler.next_break_at, Some(now + 20 * 60 + 8 + 20 * 60));
    }

    #[test]
    fn pause_freezes_remaining_time_and_resume_continues_it() {
        let now = 1_000_000;
        let mut scheduler = BreakScheduler::new(now, 20, 20);

        scheduler.pause(now + 600);

        assert_eq!(scheduler.status, AppStatus::Paused);
        assert_eq!(scheduler.next_break_at, None);
        assert_eq!(scheduler.paused_remaining_seconds, Some(600));

        scheduler.resume(now + 700);

        assert_eq!(scheduler.status, AppStatus::Running);
        assert_eq!(scheduler.next_break_at, Some(now + 700 + 600));
        assert_eq!(scheduler.paused_remaining_seconds, None);
    }

    #[test]
    fn pause_during_break_resumes_break_countdown() {
        let now = 1_000_000;
        let mut scheduler = BreakScheduler::new(now, 20, 20);
        scheduler.tick(now + 20 * 60);

        scheduler.pause(now + 20 * 60 + 5);
        scheduler.resume(now + 20 * 60 + 12);

        assert_eq!(scheduler.status, AppStatus::Break);
        assert_eq!(scheduler.break_ends_at, Some(now + 20 * 60 + 12 + 15));
        assert_eq!(scheduler.next_break_at, None);
    }

    #[test]
    fn applying_config_reschedules_running_timer_from_now() {
        let now = 1_000_000;
        let mut scheduler = BreakScheduler::new(now, 20, 20);

        scheduler.apply_config(now + 120, 35, 45);

        assert_eq!(scheduler.work_interval_minutes, 35);
        assert_eq!(scheduler.break_duration_seconds, 45);
        assert_eq!(scheduler.next_break_at, Some(now + 120 + 35 * 60));
    }

    #[test]
    fn starting_break_now_enters_break_without_recording_completion() {
        let now = 1_000_000;
        let mut scheduler = BreakScheduler::new(now, 20, 20);

        let event = scheduler.start_break(now + 10);

        assert_eq!(event, SchedulerEvent::BreakStarted);
        assert_eq!(scheduler.status, AppStatus::Break);
        assert_eq!(scheduler.next_break_at, None);
        assert_eq!(scheduler.break_ends_at, Some(now + 30));
        assert_eq!(scheduler.breaks_taken_today, 0);
    }

    #[test]
    fn paused_snapshot_exposes_source_status() {
        let now = 1_000_000;
        let mut scheduler = BreakScheduler::new(now, 20, 20);
        scheduler.start_break(now + 10);

        scheduler.pause(now + 15);
        let snapshot = scheduler.snapshot(now + 15);

        assert_eq!(snapshot.status, AppStatus::Paused);
        assert_eq!(snapshot.paused_from, Some(AppStatus::Break));
    }
}
