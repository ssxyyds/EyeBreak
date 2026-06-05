use std::sync::Mutex;

use crate::commands::config::{load_config, EyeBreakConfig};
use crate::state::break_scheduler::{BreakScheduler, SchedulerEvent};

pub type SharedAppState = Mutex<AppState>;

#[derive(Debug, Clone)]
pub struct AppState {
    pub config: EyeBreakConfig,
    pub scheduler: BreakScheduler,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct ReminderActions {
    pub show_notification: bool,
    pub show_main_window: bool,
}

impl Default for AppState {
    fn default() -> Self {
        let config = load_config();
        let now = now_epoch_seconds();

        Self {
            scheduler: BreakScheduler::new(
                now,
                config.work_interval_minutes,
                config.break_duration_seconds,
            ),
            config,
        }
    }
}

pub fn reminder_actions(config: &EyeBreakConfig, event: SchedulerEvent) -> ReminderActions {
    if event != SchedulerEvent::BreakStarted {
        return ReminderActions {
            show_notification: false,
            show_main_window: false,
        };
    }

    ReminderActions {
        show_notification: config.enable_notification,
        show_main_window: config.enable_popup,
    }
}

pub fn test_break_actions(config: &EyeBreakConfig) -> ReminderActions {
    ReminderActions {
        show_notification: config.enable_notification,
        show_main_window: true,
    }
}

pub fn now_epoch_seconds() -> i64 {
    use std::time::{SystemTime, UNIX_EPOCH};

    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .expect("system time before unix epoch")
        .as_secs() as i64
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn break_started_uses_enabled_notification_and_main_window_channels() {
        let config = EyeBreakConfig {
            enable_popup: true,
            enable_notification: false,
            ..EyeBreakConfig::default()
        };

        let actions = reminder_actions(&config, SchedulerEvent::BreakStarted);

        assert!(actions.show_main_window);
        assert!(!actions.show_notification);
    }

    #[test]
    fn non_break_events_do_not_trigger_reminders() {
        let config = EyeBreakConfig::default();

        let actions = reminder_actions(&config, SchedulerEvent::None);

        assert!(!actions.show_main_window);
        assert!(!actions.show_notification);
    }

    #[test]
    fn test_break_always_shows_main_window_but_respects_notification_setting() {
        let config = EyeBreakConfig {
            enable_notification: false,
            enable_popup: false,
            ..EyeBreakConfig::default()
        };

        let actions = test_break_actions(&config);

        assert!(actions.show_main_window);
        assert!(!actions.show_notification);
    }
}
