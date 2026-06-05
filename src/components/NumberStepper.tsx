import { Minus, Plus } from "lucide-react";

type NumberStepperProps = {
  label: string;
  max: number;
  min: number;
  onChange: (value: number) => void;
  step: number;
  unit: string;
  value: number;
};

export function NumberStepper({
  label,
  max,
  min,
  onChange,
  step,
  unit,
  value,
}: NumberStepperProps) {
  const decreaseValue = Math.max(min, value - step);
  const increaseValue = Math.min(max, value + step);

  return (
    <div className="flex h-7 items-center rounded-md border border-eb-border bg-eb-surface-raised/80">
      <button
        aria-label={`减少${label}`}
        className="grid h-7 w-8 place-items-center text-eb-muted transition hover:text-eb-text disabled:cursor-not-allowed disabled:opacity-35"
        disabled={value <= min}
        onClick={() => onChange(decreaseValue)}
        type="button"
      >
        <Minus size={14} />
      </button>
      <span className="min-w-[72px] text-center text-sm tabular-nums text-eb-text">
        {value} {unit}
      </span>
      <button
        aria-label={`增加${label}`}
        className="grid h-7 w-8 place-items-center text-eb-muted transition hover:text-eb-text disabled:cursor-not-allowed disabled:opacity-35"
        disabled={value >= max}
        onClick={() => onChange(increaseValue)}
        type="button"
      >
        <Plus size={14} />
      </button>
    </div>
  );
}
