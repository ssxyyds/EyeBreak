use tauri::Manager;

fn main_window_label() -> &'static str {
    "main"
}

#[tauri::command]
pub fn show_main_window(app: tauri::AppHandle) -> Result<(), String> {
    let Some(window) = app.get_webview_window(main_window_label()) else {
        return Err("main window not found".into());
    };

    window.show().map_err(|err| err.to_string())?;
    let _ = window.unminimize();
    window.set_focus().map_err(|err| err.to_string())?;

    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn main_window_command_targets_the_primary_window() {
        assert_eq!(main_window_label(), "main");
    }
}
