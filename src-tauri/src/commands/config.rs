#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    #[test]
    fn default_config_matches_mvp_values() {
        let config = EyeBreakConfig::default();

        assert_eq!(config.version, 1);
        assert_eq!(config.work_interval_minutes, 20);
        assert_eq!(config.break_duration_seconds, 20);
        assert!(config.enable_popup);
        assert!(config.enable_notification);
        assert!(!config.enable_sound);
        assert!(config.enable_autostart);
        assert_eq!(config.theme, ThemeMode::System);
        assert!(!config.strict_mode);
    }

    #[test]
    fn migrates_old_python_config() {
        let old = json!({
            "interval": 35,
            "volume": 80,
            "auto_start": false,
            "active": true,
            "show_dialog": false
        });

        let migrated = migrate_config_value(old).expect("migration should work");

        assert_eq!(migrated.work_interval_minutes, 35);
        assert_eq!(migrated.break_duration_seconds, 20);
        assert!(!migrated.enable_popup);
        assert!(migrated.enable_notification);
        assert!(!migrated.enable_sound);
        assert!(!migrated.enable_autostart);
    }

    #[test]
    fn loads_old_python_config_from_path() {
        let path =
            std::env::temp_dir().join(format!("eyebreak-old-config-{}.json", std::process::id()));
        std::fs::write(
            &path,
            r#"{"interval":45,"auto_start":false,"show_dialog":true}"#,
        )
        .expect("write test config");

        let loaded = load_config_from_path(&path).expect("load old config");
        let _ = std::fs::remove_file(&path);

        assert_eq!(loaded.work_interval_minutes, 45);
        assert!(!loaded.enable_autostart);
        assert!(loaded.enable_popup);
    }

    #[test]
    fn versioned_config_missing_theme_defaults_to_system() {
        let value = json!({
            "version": 1,
            "workIntervalMinutes": 25,
            "breakDurationSeconds": 30,
            "enablePopup": true,
            "enableNotification": true,
            "enableSound": false,
            "enableAutostart": false,
            "strictMode": false
        });

        let loaded = migrate_config_value(value).expect("load config with missing theme");

        assert_eq!(loaded.theme, ThemeMode::System);
        assert_eq!(loaded.work_interval_minutes, 25);
    }
}
use serde::{Deserialize, Serialize};
use serde_json::Value;
use std::path::{Path, PathBuf};

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum ThemeMode {
    System,
    Light,
    Dark,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct EyeBreakConfig {
    pub version: u8,
    pub work_interval_minutes: u16,
    pub break_duration_seconds: u16,
    pub enable_popup: bool,
    pub enable_notification: bool,
    pub enable_sound: bool,
    pub enable_autostart: bool,
    pub theme: ThemeMode,
    pub strict_mode: bool,
}

impl Default for EyeBreakConfig {
    fn default() -> Self {
        Self {
            version: 1,
            work_interval_minutes: 20,
            break_duration_seconds: 20,
            enable_popup: true,
            enable_notification: true,
            enable_sound: false,
            enable_autostart: true,
            theme: ThemeMode::System,
            strict_mode: false,
        }
    }
}

pub fn migrate_config_value(value: Value) -> Result<EyeBreakConfig, String> {
    if value.get("version").is_some() {
        return serde_json::from_value(value).map_err(|err| err.to_string());
    }

    let mut config = EyeBreakConfig::default();

    if let Some(interval) = value.get("interval").and_then(Value::as_u64) {
        config.work_interval_minutes = interval.clamp(1, 180) as u16;
    }

    if let Some(auto_start) = value.get("auto_start").and_then(Value::as_bool) {
        config.enable_autostart = auto_start;
    }

    if let Some(show_dialog) = value.get("show_dialog").and_then(Value::as_bool) {
        config.enable_popup = show_dialog;
    }

    Ok(config)
}

pub fn default_config_path() -> PathBuf {
    let home = std::env::var_os("USERPROFILE")
        .or_else(|| std::env::var_os("HOME"))
        .map(PathBuf::from)
        .unwrap_or_else(|| std::env::current_dir().unwrap_or_else(|_| PathBuf::from(".")));

    home.join(".eyebreak.json")
}

pub fn load_config_from_path(path: &Path) -> Result<EyeBreakConfig, String> {
    if !path.exists() {
        let config = EyeBreakConfig::default();
        save_config_to_path(path, &config)?;
        return Ok(config);
    }

    let raw = std::fs::read_to_string(path).map_err(|err| err.to_string())?;
    let value = serde_json::from_str::<Value>(&raw).map_err(|err| err.to_string())?;

    migrate_config_value(value)
}

pub fn load_config() -> EyeBreakConfig {
    let path = default_config_path();

    match load_config_from_path(&path) {
        Ok(config) => config,
        Err(_) => {
            let backup_path = path.with_extension("json.bak");
            let _ = std::fs::rename(&path, backup_path);
            let config = EyeBreakConfig::default();
            let _ = save_config_to_path(&path, &config);
            config
        }
    }
}

pub fn save_config_to_path(path: &Path, config: &EyeBreakConfig) -> Result<(), String> {
    if let Some(parent) = path.parent() {
        std::fs::create_dir_all(parent).map_err(|err| err.to_string())?;
    }

    let json = serde_json::to_string_pretty(config).map_err(|err| err.to_string())?;
    std::fs::write(path, json).map_err(|err| err.to_string())
}

#[tauri::command]
pub fn get_config(
    state: tauri::State<'_, crate::state::app_state::SharedAppState>,
) -> EyeBreakConfig {
    state.lock().expect("app state poisoned").config.clone()
}

#[tauri::command]
pub fn set_config(
    state: tauri::State<'_, crate::state::app_state::SharedAppState>,
    config: EyeBreakConfig,
) -> Result<EyeBreakConfig, String> {
    save_config_to_path(&default_config_path(), &config)?;
    let now = crate::state::app_state::now_epoch_seconds();
    let mut app_state = state.lock().expect("app state poisoned");
    app_state.scheduler.apply_config(
        now,
        config.work_interval_minutes,
        config.break_duration_seconds,
    );
    app_state.config = config.clone();
    Ok(config)
}
