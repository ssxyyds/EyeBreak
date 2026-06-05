export function formatRemaining(totalSeconds: number): string {
  const safeSeconds = Math.max(0, Math.floor(totalSeconds));
  const minutes = Math.floor(safeSeconds / 60);
  const seconds = safeSeconds % 60;

  return `${minutes}:${seconds.toString().padStart(2, "0")}`;
}

export function getRemainingSeconds(
  targetEpochSeconds: number | null,
  nowEpochSeconds: number,
): number {
  if (targetEpochSeconds === null) {
    return 0;
  }

  return Math.max(0, targetEpochSeconds - nowEpochSeconds);
}
