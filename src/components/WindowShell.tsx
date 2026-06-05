import type { ReactNode } from "react";

type WindowShellProps = {
  children: ReactNode;
};

export function WindowShell({ children }: WindowShellProps) {
  return (
    <main className="eb-app-bg h-screen overflow-hidden text-eb-text transition-colors duration-300">
      <section className="mx-auto flex h-screen w-full max-w-[420px] flex-col px-5 py-4">
        {children}
      </section>
    </main>
  );
}
