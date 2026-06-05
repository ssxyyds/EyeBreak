import { invoke } from "@tauri-apps/api/core";

export type AppStatus = "running" | "paused" | "break" | "snoozed" | "disabled";

export type EyeBreakConfig = {
  version: 1;
  workIntervalMinutes: number;
  breakDurationSeconds: number;
  enablePopup: boolean;
  enableNotification: boolean;
  enableSound: boolean;
  enableAutostart: boolean;
  theme: "system" | "light" | "dark";
  strictMode: boolean;
};

export type SchedulerSnapshot = {
  status: AppStatus;
  now: number;
  nextBreakAt: number | null;
  breakEndsAt: number | null;
  pausedRemainingSeconds: number | null;
  pausedFrom: AppStatus | null;
  workIntervalMinutes: number;
  breakDurationSeconds: number;
  breaksTakenToday: number;
};

const fallbackStartedAt = Math.floor(Date.now() / 1000);
let fallbackStatus: AppStatus = "running";
let fallbackBreakEndsAt: number | null = null;
let fallbackPausedFrom: AppStatus | null = null;
let fallbackPausedRemainingSeconds: number | null = null;

function isTauriRuntime() {
  return "__TAURI_INTERNALS__" in window;
}

function fallbackSnapshot(): SchedulerSnapshot {
  const now = Math.floor(Date.now() / 1000);

  return {
    status: fallbackStatus,
    now,
    nextBreakAt:
      fallbackStatus === "running" ? fallbackStartedAt + 20 * 60 : null,
    breakEndsAt: fallbackStatus === "break" ? fallbackBreakEndsAt : null,
    pausedRemainingSeconds:
      fallbackStatus === "paused" ? fallbackPausedRemainingSeconds : null,
    pausedFrom: fallbackStatus === "paused" ? fallbackPausedFrom : null,
    workIntervalMinutes: 20,
    breakDurationSeconds: 20,
    breaksTakenToday: 6,
  };
}

export function getConfig() {
  if (!isTauriRuntime()) {
    return Promise.resolve<EyeBreakConfig>({
      version: 1,
      workIntervalMinutes: 20,
      breakDurationSeconds: 20,
      enablePopup: true,
      enableNotification: true,
      enableSound: false,
      enableAutostart: true,
      theme: "system",
      strictMode: false,
    });
  }

  return invoke<EyeBreakConfig>("get_config");
}

export function setConfig(config: EyeBreakConfig) {
  if (!isTauriRuntime()) {
    return Promise.resolve(config);
  }

  return invoke<EyeBreakConfig>("set_config", { config });
}

export function getTimerSnapshot() {
  if (!isTauriRuntime()) {
    return Promise.resolve(fallbackSnapshot());
  }

  return invoke<SchedulerSnapshot>("get_timer_snapshot");
}

export function pauseTimer() {
  if (!isTauriRuntime()) {
    const now = Math.floor(Date.now() / 1000);
    fallbackPausedFrom = fallbackStatus;
    fallbackPausedRemainingSeconds =
      fallbackStatus === "break" && fallbackBreakEndsAt
        ? Math.max(0, fallbackBreakEndsAt - now)
        : 20 * 60;
    fallbackStatus = "paused";
    return Promise.resolve(fallbackSnapshot());
  }

  return invoke<SchedulerSnapshot>("pause_timer");
}

export function resumeTimer() {
  if (!isTauriRuntime()) {
    if (fallbackPausedFrom === "break") {
      fallbackStatus = "break";
      fallbackBreakEndsAt =
        Math.floor(Date.now() / 1000) + (fallbackPausedRemainingSeconds ?? 20);
    } else {
      fallbackStatus = "running";
    }
    fallbackPausedFrom = null;
    fallbackPausedRemainingSeconds = null;
    return Promise.resolve(fallbackSnapshot());
  }

  return invoke<SchedulerSnapshot>("resume_timer");
}

export function completeBreak() {
  if (!isTauriRuntime()) {
    fallbackStatus = "running";
    fallbackBreakEndsAt = null;
    fallbackPausedFrom = null;
    fallbackPausedRemainingSeconds = null;
    return Promise.resolve(fallbackSnapshot());
  }

  return invoke<SchedulerSnapshot>("complete_break");
}

export function skipBreak() {
  if (!isTauriRuntime()) {
    fallbackStatus = "running";
    fallbackBreakEndsAt = null;
    fallbackPausedFrom = null;
    fallbackPausedRemainingSeconds = null;
    return Promise.resolve(fallbackSnapshot());
  }

  return invoke<SchedulerSnapshot>("skip_break");
}

export function startBreak() {
  if (!isTauriRuntime()) {
    fallbackStatus = "break";
    fallbackBreakEndsAt = Math.floor(Date.now() / 1000) + 20;
    fallbackPausedFrom = null;
    fallbackPausedRemainingSeconds = null;
    return Promise.resolve(fallbackSnapshot());
  }

  return invoke<SchedulerSnapshot>("start_break");
}

export function getAutostartEnabled() {
  if (!isTauriRuntime()) {
    return Promise.resolve(true);
  }

  return invoke<boolean>("get_autostart_enabled");
}

export function setAutostartEnabled(enabled: boolean) {
  if (!isTauriRuntime()) {
    return Promise.resolve(enabled);
  }

  return invoke<boolean>("set_autostart_enabled", { enabled });
}
