use crate::state::app_state::{
    now_epoch_seconds, reminder_actions, test_break_actions, SharedAppState,
};
use crate::state::break_scheduler::SchedulerSnapshot;

#[tauri::command]
pub fn get_timer_snapshot(
    app: tauri::AppHandle,
    state: tauri::State<'_, SharedAppState>,
) -> SchedulerSnapshot {
    let now = now_epoch_seconds();
    let (snapshot, actions) = {
        let mut app_state = state.lock().expect("app state poisoned");
        let event = app_state.scheduler.tick(now);
        let actions = reminder_actions(&app_state.config, event);

        (app_state.scheduler.snapshot(now), actions)
    };

    if actions.show_notification {
        let _ = crate::commands::notification::notify_break_due(app.clone());
    }

    if actions.show_main_window {
        let _ = crate::commands::window::show_main_window(app);
    }

    snapshot
}

#[tauri::command]
pub fn pause_timer(state: tauri::State<'_, SharedAppState>) -> SchedulerSnapshot {
    let now = now_epoch_seconds();
    let mut app_state = state.lock().expect("app state poisoned");

    app_state.scheduler.pause(now);
    app_state.scheduler.snapshot(now)
}

#[tauri::command]
pub fn resume_timer(state: tauri::State<'_, SharedAppState>) -> SchedulerSnapshot {
    let now = now_epoch_seconds();
    let mut app_state = state.lock().expect("app state poisoned");

    app_state.scheduler.resume(now);
    app_state.scheduler.snapshot(now)
}

#[tauri::command]
pub fn start_break(
    app: tauri::AppHandle,
    state: tauri::State<'_, SharedAppState>,
) -> SchedulerSnapshot {
    let now = now_epoch_seconds();
    let (snapshot, actions) = {
        let mut app_state = state.lock().expect("app state poisoned");

        app_state.scheduler.start_break(now);
        (
            app_state.scheduler.snapshot(now),
            test_break_actions(&app_state.config),
        )
    };

    if actions.show_notification {
        let _ = crate::commands::notification::notify_break_due(app.clone());
    }

    if actions.show_main_window {
        let _ = crate::commands::window::show_main_window(app);
    }

    snapshot
}

#[tauri::command]
pub fn complete_break(state: tauri::State<'_, SharedAppState>) -> SchedulerSnapshot {
    let now = now_epoch_seconds();
    let mut app_state = state.lock().expect("app state poisoned");

    app_state.scheduler.complete_break(now);
    app_state.scheduler.snapshot(now)
}

#[tauri::command]
pub fn skip_break(state: tauri::State<'_, SharedAppState>) -> SchedulerSnapshot {
    let now = now_epoch_seconds();
    let mut app_state = state.lock().expect("app state poisoned");

    app_state.scheduler.skip_break(now);
    app_state.scheduler.snapshot(now)
}
