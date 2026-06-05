import { formatRemaining } from "../lib/time";

type CountdownRingProps = {
  label?: string;
  remainingSeconds: number;
  totalSeconds: number;
};

export function CountdownRing({
  label = "距离下次休息",
  remainingSeconds,
  totalSeconds,
}: CountdownRingProps) {
  const radius = 58;
  const circumference = 2 * Math.PI * radius;
  const progress = totalSeconds > 0 ? remainingSeconds / totalSeconds : 0;
  const offset = circumference * (1 - Math.max(0, Math.min(1, progress)));

  return (
    <div className="relative grid place-items-center py-2">
      <svg
        className="h-36 w-36 -rotate-90 drop-shadow-[0_12px_36px_var(--eb-ring-glow)]"
        viewBox="0 0 160 160"
        aria-hidden="true"
      >
        <circle
          cx="80"
          cy="80"
          r={radius}
          fill="none"
          stroke="var(--eb-ring-track)"
          strokeWidth="8"
        />
        <circle
          cx="80"
          cy="80"
          r={radius}
          fill="none"
          stroke="var(--eb-accent)"
          strokeDasharray={circumference}
          strokeDashoffset={offset}
          strokeLinecap="round"
          strokeWidth="8"
          className="transition-[stroke-dashoffset] duration-500 ease-out"
        />
      </svg>
      <div className="absolute text-center">
        <p className="text-4xl font-semibold leading-[44px] tabular-nums tracking-normal">
          {formatRemaining(remainingSeconds)}
        </p>
        <p className="mt-1 text-xs text-eb-muted">{label}</p>
      </div>
    </div>
  );
}
