import type { ReactNode } from "react";

type SettingRowProps = {
  label: string;
  value?: string;
  children?: ReactNode;
};

export function SettingRow({ children, label, value }: SettingRowProps) {
  return (
    <div className="flex h-8 w-full items-center justify-between border-b border-eb-border text-left last:border-b-0">
      <span className="text-sm text-eb-muted">{label}</span>
      {children ?? <span className="text-sm text-eb-text">{value}</span>}
    </div>
  );
}
