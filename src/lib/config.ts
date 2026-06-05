import type { EyeBreakConfig } from "./tauri";

function clamp(value: number, min: number, max: number) {
  return Math.min(max, Math.max(min, Math.round(value)));
}

export function normalizeConfig(config: EyeBreakConfig): EyeBreakConfig {
  return {
    ...config,
    workIntervalMinutes: clamp(config.workIntervalMinutes, 1, 180),
    breakDurationSeconds: clamp(config.breakDurationSeconds, 5, 300),
  };
}
