// Prevents additional console window on Windows in release, DO NOT REMOVE!!
#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

mod commands;
mod state;

use state::app_state::{reminder_actions, test_break_actions, AppState, SharedAppState};
use state::break_scheduler::AppStatus;
use tauri::menu::{Menu, MenuItem};
use tauri::tray::{MouseButton, MouseButtonState, TrayIconBuilder, TrayIconEvent};
use tauri::{Manager, WindowEvent};
use tauri_plugin_autostart::MacosLauncher;

fn show_primary_window(app: &tauri::AppHandle) {
    let _ = commands::window::show_main_window(app.clone());
}

fn toggle_pause(app: &tauri::AppHandle, pause_item: &MenuItem<tauri::Wry>) {
    if let Some(state) = app.try_state::<SharedAppState>() {
        let now = state::app_state::now_epoch_seconds();
        let mut app_state = state.lock().expect("app state poisoned");

        if app_state.scheduler.status == AppStatus::Paused {
            app_state.scheduler.resume(now);
            let _ = pause_item.set_text("暂停提醒");
        } else {
            app_state.scheduler.pause(now);
            let _ = pause_item.set_text("继续提醒");
        }
    }
}

fn start_test_break(app: &tauri::AppHandle) {
    let actions = if let Some(state) = app.try_state::<SharedAppState>() {
        let now = state::app_state::now_epoch_seconds();
        let mut app_state = state.lock().expect("app state poisoned");
        app_state.scheduler.start_break(now);

        test_break_actions(&app_state.config)
    } else {
        return;
    };

    if actions.show_notification {
        let _ = commands::notification::notify_break_due(app.clone());
    }

    if actions.show_main_window {
        let _ = commands::window::show_main_window(app.clone());
    }
}

fn start_scheduler_worker(app: tauri::AppHandle) {
    std::thread::spawn(move || loop {
        std::thread::sleep(std::time::Duration::from_secs(1));

        let actions = {
            let Some(state) = app.try_state::<SharedAppState>() else {
                continue;
            };
            let now = state::app_state::now_epoch_seconds();
            let mut app_state = state.lock().expect("app state poisoned");
            let event = app_state.scheduler.tick(now);

            reminder_actions(&app_state.config, event)
        };

        if !actions.show_notification && !actions.show_main_window {
            continue;
        }

        let app_for_actions = app.clone();
        let _ = app.run_on_main_thread(move || {
            if actions.show_notification {
                let _ = commands::notification::notify_break_due(app_for_actions.clone());
            }

            if actions.show_main_window {
                let _ = commands::window::show_main_window(app_for_actions.clone());
            }
        });
    });
}

fn main() {
    tauri::Builder::default()
        .manage(SharedAppState::new(AppState::default()))
        .plugin(tauri_plugin_autostart::init(
            MacosLauncher::LaunchAgent,
            None,
        ))
        .plugin(tauri_plugin_notification::init())
        .plugin(
            tauri_plugin_log::Builder::default()
                .level(log::LevelFilter::Info)
                .build(),
        )
        .invoke_handler(tauri::generate_handler![
            commands::autostart::get_autostart_enabled,
            commands::autostart::set_autostart_enabled,
            commands::config::get_config,
            commands::config::set_config,
            commands::notification::notify_break_due,
            commands::timer::get_timer_snapshot,
            commands::timer::pause_timer,
            commands::timer::resume_timer,
            commands::timer::start_break,
            commands::timer::complete_break,
            commands::timer::skip_break,
            commands::window::show_main_window,
        ])
        .setup(|app| {
            start_scheduler_worker(app.handle().clone());

            let show_item = MenuItem::with_id(app, "show", "显示 EyeBreak", true, None::<&str>)?;
            let pause_item = MenuItem::with_id(app, "pause", "暂停提醒", true, None::<&str>)?;
            let test_item = MenuItem::with_id(app, "test", "测试休息", true, None::<&str>)?;
            let quit_item = MenuItem::with_id(app, "quit", "退出", true, None::<&str>)?;
            let menu = Menu::with_items(app, &[&show_item, &pause_item, &test_item, &quit_item])?;

            let icon = app
                .default_window_icon()
                .ok_or_else(|| tauri::Error::AssetNotFound("default window icon".into()))?
                .clone();

            TrayIconBuilder::new()
                .icon(icon)
                .tooltip("EyeBreak")
                .menu(&menu)
                .show_menu_on_left_click(false)
                .on_menu_event(move |app, event| match event.id().as_ref() {
                    "show" => show_primary_window(app),
                    "pause" => toggle_pause(app, &pause_item),
                    "test" => start_test_break(app),
                    "quit" => app.exit(0),
                    _ => {}
                })
                .on_tray_icon_event(|tray, event| {
                    if let TrayIconEvent::Click {
                        button: MouseButton::Left,
                        button_state: MouseButtonState::Up,
                        ..
                    } = event
                    {
                        show_primary_window(tray.app_handle());
                    }
                })
                .build(app)?;

            Ok(())
        })
        .on_window_event(|window, event| {
            if window.label() == "main" {
                if let WindowEvent::CloseRequested { api, .. } = event {
                    api.prevent_close();
                    let _ = window.hide();
                }
            }
        })
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
