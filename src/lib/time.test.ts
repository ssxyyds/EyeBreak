import { describe, expect, it } from "vitest";
import { formatRemaining, getRemainingSeconds } from "./time";

describe("formatRemaining", () => {
  it("formats minutes and seconds", () => {
    expect(formatRemaining(1122)).toBe("18:42");
  });

  it("pads seconds below 10", () => {
    expect(formatRemaining(20)).toBe("0:20");
  });

  it("clamps negative values", () => {
    expect(formatRemaining(-5)).toBe("0:00");
  });
});

describe("getRemainingSeconds", () => {
  it("calculates remaining time from absolute timestamps", () => {
    expect(getRemainingSeconds(2000, 1850)).toBe(150);
  });

  it("returns zero when there is no target timestamp", () => {
    expect(getRemainingSeconds(null, 1850)).toBe(0);
  });
});
