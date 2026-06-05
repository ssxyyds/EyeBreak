import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { EyeBreakConfig, SchedulerSnapshot } from "../lib/tauri";
import { App } from "./App";

const mockStore = vi.hoisted(() => ({
  useAppStore: vi.fn(),
}));

vi.mock("../stores/useAppStore", () => ({
  useAppStore: mockStore.useAppStore,
}));

const config: EyeBreakConfig = {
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

const snapshot: SchedulerSnapshot = {
  status: "running",
  now: 1_800,
  nextBreakAt: 2_920,
  breakEndsAt: null,
  pausedRemainingSeconds: null,
  pausedFrom: null,
  workIntervalMinutes: 20,
  breakDurationSeconds: 20,
  breaksTakenToday: 6,
};

function mockAppStore(
  overrides: Partial<ReturnType<typeof useStoreDefaults>> = {},
) {
  mockStore.useAppStore.mockReturnValue({
    ...useStoreDefaults(),
    ...overrides,
  });
}

function useStoreDefaults() {
  return {
    complete: vi.fn(),
    config,
    error: null,
    pause: vi.fn(),
    refresh: vi.fn(),
    resume: vi.fn(),
    skip: vi.fn(),
    snapshot,
    testBreak: vi.fn(),
    updateConfig: vi.fn(),
  };
}

describe("App", () => {
  it("renders the compact Chinese dashboard copy", () => {
    mockAppStore();

    render(<App />);

    expect(screen.getByRole("heading", { name: "护眼提醒" })).toBeTruthy();
    expect(screen.getByText("距离下次休息")).toBeTruthy();
    expect(screen.getByRole("button", { name: "暂停" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "测试休息" })).toBeTruthy();
    expect(screen.getByText("今日")).toBeTruthy();
    expect(screen.getByText("已休息")).toBeTruthy();
    expect(screen.getByText("设置")).toBeTruthy();
    expect(screen.getByText("工作间隔")).toBeTruthy();
    expect(screen.getByText("开机启动")).toBeTruthy();
  });

  it("uses custom steppers instead of native numeric inputs", () => {
    mockAppStore();

    render(<App />);

    expect(screen.queryByRole("spinbutton")).toBeNull();
    expect(screen.getByRole("button", { name: "减少工作间隔" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "增加工作间隔" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "减少休息时长" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "增加休息时长" })).toBeTruthy();
  });

  it("renders a segmented theme control without a dropdown", () => {
    mockAppStore();

    render(<App />);

    expect(screen.getByText("主题")).toBeTruthy();
    expect(
      screen.getByRole("button", { name: "系统" }).getAttribute("aria-pressed"),
    ).toBe("true");
    expect(screen.getByRole("button", { name: "浅色" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "深色" })).toBeTruthy();
    expect(screen.queryByRole("combobox")).toBeNull();
  });

  it("updates the theme from the segmented control", () => {
    const updateConfig = vi.fn();
    mockAppStore({ updateConfig });

    render(<App />);

    fireEvent.click(screen.getByRole("button", { name: "浅色" }));

    expect(updateConfig).toHaveBeenCalledWith({ theme: "light" });
  });

  it("renders the break reminder inside the main window", () => {
    mockAppStore({
      snapshot: {
        ...snapshot,
        status: "break",
        nextBreakAt: null,
        breakEndsAt: 1_815,
      },
    });

    render(<App />);

    expect(screen.getByText("该休息了")).toBeTruthy();
    expect(screen.getByText("看向远处，放松眼睛。")).toBeTruthy();
    expect(screen.getByRole("button", { name: "完成" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "跳过" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "测试休息" })).toBeNull();
    expect(screen.queryByText("设置")).toBeNull();
  });
});
