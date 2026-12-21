import {
  backgroundNeedsRefresh,
  rememberBackground,
} from "./loginBackground";

export const BACKGROUND_IDLE_DELAY = 30_000;

let reading = false;

const listeners = new Set<() => void>();

export function setBackgroundReading(value: boolean) {
  if (reading === value) return;
  reading = value;

  for (const listener of listeners) {
    listener();
  }
}

/**
 * Runs decorative artwork sampling only after sustained
 * inactivity. Interactive reading always takes priority.
 */
export function scheduleLoginBackground() {
  let disposed = false;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let active: AbortController | undefined;

  function cancel() {
    clearTimeout(timer);
    timer = undefined;
    active?.abort();
  }

  function eligible() {
    return !disposed &&
      !reading &&
      !document.hidden;
  }

  function schedule() {
    cancel();

    if (!eligible()) return;

    timer = setTimeout(() => {
      timer = undefined;

      if (!eligible() ||
          !backgroundNeedsRefresh()) return;

      if (active) {
        // Wait for cancelled work to settle before starting
        // another bounded sampling operation.
        schedule();
        return;
      }

      const controller = new AbortController();
      active = controller;

      void rememberBackground(controller.signal)
        .catch(() => {})
        .finally(() => {
          if (active === controller) {
            active = undefined;
          }
        });
    }, BACKGROUND_IDLE_DELAY);
  }

  const events = [
    "pointerdown",
    "pointermove",
    "keydown",
    "wheel",
    "touchstart",
    "scroll",
  ] as const;

  for (const event of events) {
    window.addEventListener(event, schedule, {
      passive: true,
      capture: true,
    });
  }

  document.addEventListener("visibilitychange", schedule);
  listeners.add(schedule);

  schedule();

  return () => {
    disposed = true;
    cancel();

    for (const event of events) {
      window.removeEventListener(event, schedule, true);
    }

    document.removeEventListener("visibilitychange", schedule);
    listeners.delete(schedule);
  };
}