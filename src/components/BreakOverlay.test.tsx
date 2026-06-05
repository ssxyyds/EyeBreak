import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { BreakOverlay } from "./BreakOverlay";

describe("BreakOverlay", () => {
  it("renders the Chinese rest reminder and actions", () => {
    render(<BreakOverlay remainingSeconds={20} />);

    expect(screen.getByText("该休息了")).toBeTruthy();
    expect(screen.getByText("20")).toBeTruthy();
    expect(screen.getByRole("button", { name: "跳过" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "暂停" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "完成" })).toBeTruthy();
  });

  it("shows Chinese resume action when paused", () => {
    render(<BreakOverlay paused remainingSeconds={12} />);

    expect(screen.getByRole("button", { name: "继续" })).toBeTruthy();
  });
});
