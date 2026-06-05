import { describe, expect, it } from "vitest";
import { normalizeConfig } from "./config";
import type { EyeBreakConfig } from "./tauri";

const baseConfig: EyeBreakConfig = {
  version: 1,
  workIntervalMinutes: 20,
  breakDurationSeconds: 20,
  enablePopup: true,
  enableNotification: true,
  enableSound: false,
  enableAutostart: true,
  theme: "system",
  strictMode: false,
};

describe("normalizeConfig", () => {
  it("clamps numeric settings to supported ranges", () => {
    const normalized = normalizeConfig({
      ...baseConfig,
      workIntervalMinutes: 999,
      breakDurationSeconds: 1,
    });

    expect(normalized.workIntervalMinutes).toBe(180);
    expect(normalized.breakDurationSeconds).toBe(5);
  });
});
