import { useCallback, useEffect, useState } from "react";
import { normalizeConfig } from "../lib/config";
import {
  completeBreak,
  getConfig,
  getTimerSnapshot,
  pauseTimer,
  resumeTimer,
  setAutostartEnabled,
  setConfig,
  skipBreak,
  startBreak,
  type EyeBreakConfig,
  type SchedulerSnapshot,
} from "../lib/tauri";

export function useAppStore() {
  const [config, setConfigState] = useState<EyeBreakConfig | null>(null);
  const [snapshot, setSnapshot] = useState<SchedulerSnapshot | null>(null);
  const [error, setError] = useState<string | null>(null);

  const refreshConfig = useCallback(async () => {
    try {
      setConfigState(await getConfig());
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }, []);

  const refresh = useCallback(async () => {
    try {
      setSnapshot(await getTimerSnapshot());
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }, []);

  const pause = useCallback(async () => {
    setSnapshot(await pauseTimer());
  }, []);

  const resume = useCallback(async () => {
    setSnapshot(await resumeTimer());
  }, []);

  const complete = useCallback(async () => {
    setSnapshot(await completeBreak());
  }, []);

  const skip = useCallback(async () => {
    setSnapshot(await skipBreak());
  }, []);

  const testBreak = useCallback(async () => {
    setSnapshot(await startBreak());
  }, []);

  const updateConfig = useCallback(
    async (patch: Partial<EyeBreakConfig>) => {
      const current = config ?? (await getConfig());
      const next = normalizeConfig({ ...current, ...patch });

      if (typeof patch.enableAutostart === "boolean") {
        await setAutostartEnabled(next.enableAutostart);
      }

      setConfigState(await setConfig(next));
      await refresh();
    },
    [config, refresh],
  );

  useEffect(() => {
    void refreshConfig();
    void refresh();
    const timerId = window.setInterval(() => void refresh(), 1000);

    return () => window.clearInterval(timerId);
  }, [refresh, refreshConfig]);

  return {
    complete,
    config,
    error,
    pause,
    refresh,
    resume,
    skip,
    snapshot,
    testBreak,
    updateConfig,
  };
}
