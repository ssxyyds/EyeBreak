use tauri_plugin_notification::NotificationExt;

#[tauri::command]
pub fn notify_break_due(app: tauri::AppHandle) -> Result<(), String> {
    app.notification()
        .builder()
        .title("EyeBreak")
        .body("该休息一下眼睛了，看看远处再回来。")
        .show()
        .map_err(|err| err.to_string())
}
