import { useEffect } from "react";
import { BreakOverlay } from "../components/BreakOverlay";
import { CountdownRing } from "../components/CountdownRing";
import { NumberStepper } from "../components/NumberStepper";
import { SettingRow } from "../components/SettingRow";
import { StatusCard } from "../components/StatusCard";
import { WindowShell } from "../components/WindowShell";
import { applyTheme, type ThemeMode } from "../lib/theme";
import { getRemainingSeconds } from "../lib/time";
import type { AppStatus, EyeBreakConfig, SchedulerSnapshot } from "../lib/tauri";
import { useAppStore } from "../stores/useAppStore";

const statusLabels: Record<AppStatus, string> = {
  break: "休息中",
  disabled: "已关闭",
  paused: "已暂停",
  running: "运行中",
  snoozed: "稍后提醒",
};

const themeOptions: Array<{ label: string; value: ThemeMode }> = [
  { label: "系统", value: "system" },
  { label: "浅色", value: "light" },
  { label: "深色", value: "dark" },
];

export function App() {
  const {
    complete,
    config,
    error,
    pause,
    resume,
    skip,
    snapshot,
    testBreak,
    updateConfig,
  } = useAppStore();
  const status = snapshot?.status ?? "running";
  const isResting = isRestSnapshot(snapshot);
  const currentConfig = config ?? {
    version: 1,
    workIntervalMinutes: 20,
    breakDurationSeconds: 20,
    enablePopup: true,
    enableNotification: true,
    enableSound: false,
    enableAutostart: true,
    theme: "system" as const,
    strictMode: false,
  };
  const remainingSeconds = snapshot
    ? getDisplayedRemainingSeconds(snapshot)
    : currentConfig.workIntervalMinutes * 60;
  const totalSeconds =
    isResting
      ? currentConfig.breakDurationSeconds
      : currentConfig.workIntervalMinutes * 60;

  useEffect(() => {
    applyTheme(currentConfig.theme);
  }, [currentConfig.theme]);

  function updateNumberSetting(
    key: "workIntervalMinutes" | "breakDurationSeconds",
    value: number,
  ) {
    void updateConfig({ [key]: value });
  }

  function toggleSetting(key: "enablePopup" | "enableAutostart") {
    void updateConfig({ [key]: !currentConfig[key] });
  }

  function updateThemeSetting(theme: EyeBreakConfig["theme"]) {
    void updateConfig({ theme });
  }

  async function handleBreakPauseToggle() {
    if (status === "paused") {
      await resume();
    } else {
      await pause();
    }
  }

  return (
    <WindowShell>
      <header className="flex items-center justify-between">
        <div>
          <p className="text-xs text-eb-muted">EyeBreak</p>
          <h1 className="text-xl font-semibold tracking-normal">护眼提醒</h1>
        </div>
        <span className="inline-flex h-8 items-center gap-2 rounded-full border border-eb-border px-3 text-xs text-eb-accent">
          <span className="h-1.5 w-1.5 rounded-full bg-eb-accent shadow-[0_0_12px_var(--eb-accent-glow)]" />
          {statusLabels[status]}
        </span>
      </header>

      {isResting ? (
        <>
          <BreakOverlay
            embedded
            paused={status === "paused"}
            remainingSeconds={remainingSeconds}
            onDone={() => void complete()}
            onPause={() => void handleBreakPauseToggle()}
            onSkip={() => void skip()}
          />

          {error ? <p className="mt-2 text-xs text-eb-danger">{error}</p> : null}
        </>
      ) : (
        <>
          <CountdownRing
            label="距离下次休息"
            remainingSeconds={remainingSeconds}
            totalSeconds={totalSeconds}
          />

          <StatusCard
            status={status}
            onPause={pause}
            onResume={resume}
            onTest={() => void testBreak()}
          />

          {error ? <p className="mt-2 text-xs text-eb-danger">{error}</p> : null}

          <section className="mt-2 grid grid-cols-2 gap-2">
            <div className="rounded-md border border-eb-border bg-eb-surface/75 px-3 py-1.5">
              <p className="text-xs text-eb-muted">今日</p>
              <div className="mt-1 flex items-baseline justify-between">
                <span className="text-sm text-eb-text">已休息</span>
                <span className="text-sm font-semibold tabular-nums text-eb-accent">
                  {snapshot?.breaksTakenToday ?? 0} 次
                </span>
              </div>
            </div>
            <div className="rounded-md border border-eb-border bg-eb-surface/75 px-3 py-1.5">
              <p className="text-xs text-eb-muted">本次</p>
              <div className="mt-1 flex items-baseline justify-between">
                <span className="text-sm text-eb-text">休息时长</span>
                <span className="text-sm font-semibold tabular-nums text-eb-accent">
                  {currentConfig.breakDurationSeconds} 秒
                </span>
              </div>
            </div>
          </section>

          <section className="mt-2">
            <h2 className="mb-1 text-sm font-semibold text-eb-text">设置</h2>
            <div className="rounded-md border border-eb-border bg-eb-surface/75 px-3">
              <SettingRow label="主题">
                <ThemeSegmentedControl
                  onChange={updateThemeSetting}
                  value={currentConfig.theme}
                />
              </SettingRow>
              <SettingRow label="工作间隔">
                <NumberStepper
                  label="工作间隔"
                  max={180}
                  min={1}
                  onChange={(value) =>
                    updateNumberSetting("workIntervalMinutes", value)
                  }
                  step={5}
                  unit="分钟"
                  value={currentConfig.workIntervalMinutes}
                />
              </SettingRow>
              <SettingRow label="休息时长">
                <NumberStepper
                  label="休息时长"
                  max={300}
                  min={5}
                  onChange={(value) =>
                    updateNumberSetting("breakDurationSeconds", value)
                  }
                  step={5}
                  unit="秒"
                  value={currentConfig.breakDurationSeconds}
                />
              </SettingRow>
              <SettingRow label="到点显示">
                <button
                  className="h-7 min-w-12 rounded-full border border-eb-border px-3 text-xs text-eb-text transition hover:border-eb-accent/60"
                  onClick={() => toggleSetting("enablePopup")}
                  type="button"
                >
                  {currentConfig.enablePopup ? "开" : "关"}
                </button>
              </SettingRow>
              <SettingRow label="开机启动">
                <button
                  className="h-7 min-w-12 rounded-full border border-eb-border px-3 text-xs text-eb-text transition hover:border-eb-accent/60"
                  onClick={() => toggleSetting("enableAutostart")}
                  type="button"
                >
                  {currentConfig.enableAutostart ? "开" : "关"}
                </button>
              </SettingRow>
            </div>
          </section>
        </>
      )}
    </WindowShell>
  );
}

type ThemeSegmentedControlProps = {
  onChange: (theme: ThemeMode) => void;
  value: ThemeMode;
};

function ThemeSegmentedControl({ onChange, value }: ThemeSegmentedControlProps) {
  return (
    <div className="grid h-7 grid-cols-3 rounded-md border border-eb-border bg-eb-surface-raised/80 p-0.5">
      {themeOptions.map((option) => {
        const active = option.value === value;

        return (
          <button
            aria-pressed={active}
            className={
              active
                ? "rounded-[5px] bg-eb-accent px-2 text-xs font-semibold text-eb-on-accent transition"
                : "rounded-[5px] px-2 text-xs text-eb-muted transition hover:text-eb-text"
            }
            key={option.value}
            onClick={() => onChange(option.value)}
            type="button"
          >
            {option.label}
          </button>
        );
      })}
    </div>
  );
}

function getDisplayedRemainingSeconds(snapshot: SchedulerSnapshot) {
  if (snapshot.status === "break") {
    return getRemainingSeconds(snapshot.breakEndsAt, snapshot.now);
  }

  if (snapshot.status === "paused") {
    return Math.max(0, snapshot.pausedRemainingSeconds ?? 0);
  }

  return getRemainingSeconds(snapshot.nextBreakAt, snapshot.now);
}

function isRestSnapshot(snapshot: SchedulerSnapshot | null) {
  return (
    snapshot?.status === "break" ||
    (snapshot?.status === "paused" && snapshot.pausedFrom === "break")
  );
}
