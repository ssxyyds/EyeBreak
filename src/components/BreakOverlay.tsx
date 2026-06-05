import { Check, Pause, Play, X } from "lucide-react";

type BreakOverlayProps = {
  embedded?: boolean;
  paused?: boolean;
  remainingSeconds: number;
  onDone?: () => void;
  onPause?: () => void;
  onSkip?: () => void;
};

export function BreakOverlay({
  embedded = false,
  paused = false,
  remainingSeconds,
  onDone,
  onPause,
  onSkip,
}: BreakOverlayProps) {
  const containerClass = embedded
    ? "grid flex-1 place-items-center text-eb-text transition-colors duration-300"
    : "eb-app-bg grid min-h-screen place-items-center px-5 text-eb-text transition-colors duration-300";
  const panelClass = embedded
    ? "w-full rounded-lg border border-eb-border bg-eb-surface/82 px-5 py-6 text-center shadow-2xl"
    : "w-full max-w-[360px] rounded-lg border border-eb-border bg-eb-surface/95 px-6 py-6 text-center shadow-2xl";

  return (
    <main className={containerClass}>
      <section className={panelClass}>
        <p className="text-sm text-eb-muted">该休息了</p>
        <div className="my-6 text-7xl font-semibold leading-[88px] tabular-nums tracking-normal text-eb-accent">
          {remainingSeconds}
        </div>
        <p className="mx-auto max-w-[260px] text-sm leading-6 text-eb-muted">
          看向远处，放松眼睛。
        </p>
        <div className="mt-6 flex gap-2">
          <button
            className="flex h-10 flex-1 items-center justify-center gap-2 rounded-md border border-eb-border text-sm text-eb-text transition hover:border-eb-accent/60 active:scale-[0.98]"
            onClick={onSkip}
            type="button"
          >
            <X size={16} />
            跳过
          </button>
          <button
            className="flex h-10 flex-1 items-center justify-center gap-2 rounded-md border border-eb-border text-sm text-eb-text transition hover:border-eb-warning/70 active:scale-[0.98]"
            onClick={onPause}
            type="button"
          >
            {paused ? <Play size={16} /> : <Pause size={16} />}
            {paused ? "继续" : "暂停"}
          </button>
          <button
            className="flex h-10 flex-1 items-center justify-center gap-2 rounded-md bg-eb-accent text-sm font-semibold text-eb-on-accent transition hover:brightness-105 active:scale-[0.98]"
            onClick={onDone}
            type="button"
          >
            <Check size={16} />
            完成
          </button>
        </div>
      </section>
    </main>
  );
}
