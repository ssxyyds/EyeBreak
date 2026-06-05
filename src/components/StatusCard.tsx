import { Pause, Play, Volume2 } from "lucide-react";
import type { AppStatus } from "../lib/tauri";

type StatusCardProps = {
  status: AppStatus;
  onPause: () => void;
  onResume: () => void;
  onTest: () => void;
};

export function StatusCard({
  status,
  onPause,
  onResume,
  onTest,
}: StatusCardProps) {
  const isPaused = status === "paused";

  return (
    <section className="flex items-center gap-2">
      <button
        className="flex h-10 flex-1 items-center justify-center gap-2 rounded-md bg-eb-accent px-4 text-sm font-semibold text-eb-on-accent transition hover:brightness-105 active:scale-[0.98]"
        onClick={isPaused ? onResume : onPause}
        type="button"
      >
        {isPaused ? <Play size={17} /> : <Pause size={17} />}
        {isPaused ? "继续" : "暂停"}
      </button>
      <button
        className="flex h-10 flex-1 items-center justify-center gap-2 rounded-md border border-eb-border bg-eb-surface-raised px-4 text-sm font-medium text-eb-text transition hover:border-eb-accent/60 active:scale-[0.98]"
        onClick={onTest}
        type="button"
      >
        <Volume2 size={17} />
        测试休息
      </button>
    </section>
  );
}
