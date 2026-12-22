import type { ReadingDirection } from "./readerPreferences";

export type ReaderGesture = {
  dx: number;
  dy: number;
  duration: number;
  multitouch: boolean;
  zoom: number;
  vertical: boolean;
  overflow: boolean;
  direction: ReadingDirection;
};

export function resolveReaderGesture(
  gesture: ReaderGesture
): "forward" | "backward" | "tap" | null {
  const { dx, dy, duration } = gesture;

  if (
    ![dx, dy, duration, gesture.zoom].every(Number.isFinite) ||
    duration < 0 ||
    gesture.multitouch
  ) return null;

  const x = Math.abs(dx);
  const y = Math.abs(dy);

  if (x <= 10 && y <= 10 && duration <= 300) {
    return "tap";
  }

  if (
    gesture.vertical ||
    gesture.zoom > 100 ||
    gesture.overflow ||
    duration > 700 ||
    x < 60 ||
    x < y * 1.5
  ) return null;

  const forward = gesture.direction === "rtl"
    ? dx > 0
    : dx < 0;

  return forward ? "forward" : "backward";
}
