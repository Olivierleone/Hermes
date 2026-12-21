import {
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import {
  backgroundNeedsRefresh,
  rememberBackground,
} from "./loginBackground";

import {
  BACKGROUND_IDLE_DELAY,
  scheduleLoginBackground,
  setBackgroundReading,
} from "./backgroundActivity";

vi.mock("./loginBackground", () => ({
  backgroundNeedsRefresh: vi.fn(),
  rememberBackground: vi.fn(),
}));

describe("automatic login background scheduling", () => {
  let browser: EventTarget;
  let documentTarget: EventTarget & { hidden: boolean };
  let dispose: (() => void) | undefined;

  const refresh = vi.mocked(backgroundNeedsRefresh);
  const remember = vi.mocked(rememberBackground);

  beforeEach(() => {
    vi.useFakeTimers();
    vi.resetAllMocks();

    browser = new EventTarget();
    documentTarget = Object.assign(new EventTarget(), {
      hidden: false,
    });

    vi.stubGlobal("window", browser);
    vi.stubGlobal("document", documentTarget);

    refresh.mockReturnValue(true);
    remember.mockResolvedValue(undefined);

    setBackgroundReading(false);
  });

  afterEach(async () => {
    dispose?.();
    dispose = undefined;

    setBackgroundReading(false);
    await Promise.resolve();

    vi.clearAllTimers();
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  it("does not download artwork immediately after login", async () => {
    dispose = scheduleLoginBackground();

    await vi.advanceTimersByTimeAsync(
      BACKGROUND_IDLE_DELAY - 1
    );

    expect(remember).not.toHaveBeenCalled();

    await vi.advanceTimersByTimeAsync(1);

    expect(remember).toHaveBeenCalledTimes(1);
  });

  it("restarts the inactivity timer after interaction", async () => {
    dispose = scheduleLoginBackground();

    await vi.advanceTimersByTimeAsync(20_000);

    browser.dispatchEvent(new Event("pointerdown"));

    await vi.advanceTimersByTimeAsync(20_000);

    expect(remember).not.toHaveBeenCalled();

    await vi.advanceTimersByTimeAsync(10_000);

    expect(remember).toHaveBeenCalledTimes(1);
  });

  it("skips sampling when existing artwork is current", async () => {
    refresh.mockReturnValue(false);

    dispose = scheduleLoginBackground();

    await vi.advanceTimersByTimeAsync(120_000);

    expect(remember).not.toHaveBeenCalled();
  });

  it("suspends sampling throughout a reading session", async () => {
    dispose = scheduleLoginBackground();

    setBackgroundReading(true);

    await vi.advanceTimersByTimeAsync(120_000);

    expect(remember).not.toHaveBeenCalled();

    setBackgroundReading(false);

    await vi.advanceTimersByTimeAsync(
      BACKGROUND_IDLE_DELAY
    );

    expect(remember).toHaveBeenCalledTimes(1);
  });

  it("does not sample artwork in a hidden browser tab", async () => {
    dispose = scheduleLoginBackground();

    documentTarget.hidden = true;
    documentTarget.dispatchEvent(
      new Event("visibilitychange")
    );

    await vi.advanceTimersByTimeAsync(120_000);

    expect(remember).not.toHaveBeenCalled();

    documentTarget.hidden = false;
    documentTarget.dispatchEvent(
      new Event("visibilitychange")
    );

    await vi.advanceTimersByTimeAsync(
      BACKGROUND_IDLE_DELAY
    );

    expect(remember).toHaveBeenCalledTimes(1);
  });

  it.each([
    "interaction",
    "reader",
    "visibility",
    "cleanup",
  ])("aborts active sampling on %s", async reason => {
    let signal: AbortSignal | undefined;

    remember.mockImplementation(value => {
      signal = value;

      return new Promise<void>((_, reject) => {
        value?.addEventListener("abort", () => {
          reject(new Error("Cancelled"));
        }, { once: true });
      });
    });

    dispose = scheduleLoginBackground();

    await vi.advanceTimersByTimeAsync(
      BACKGROUND_IDLE_DELAY
    );

    expect(signal?.aborted).toBe(false);

    if (reason === "interaction") {
      browser.dispatchEvent(new Event("pointerdown"));
    } else if (reason === "reader") {
      setBackgroundReading(true);
    } else if (reason === "visibility") {
      documentTarget.hidden = true;
      documentTarget.dispatchEvent(
        new Event("visibilitychange")
      );
    } else {
      dispose();
      dispose = undefined;
    }

    expect(signal?.aborted).toBe(true);
  });

  it("recovers when cancelled sampling settles after the next idle deadline", async () => {
    let finish: (() => void) | undefined;

    remember.mockImplementationOnce(() =>
      new Promise<void>(resolve => {
        finish = resolve;
      })
    );

    dispose = scheduleLoginBackground();

    await vi.advanceTimersByTimeAsync(
      BACKGROUND_IDLE_DELAY
    );

    expect(remember).toHaveBeenCalledTimes(1);

    browser.dispatchEvent(new Event("pointerdown"));

    await vi.advanceTimersByTimeAsync(
      BACKGROUND_IDLE_DELAY
    );

    expect(remember).toHaveBeenCalledTimes(1);

    finish?.();
    await Promise.resolve();

    await vi.advanceTimersByTimeAsync(
      BACKGROUND_IDLE_DELAY
    );

    expect(remember).toHaveBeenCalledTimes(2);
  });

  it("does not start new work after scheduler disposal", async () => {
    dispose = scheduleLoginBackground();

    dispose();
    dispose = undefined;

    browser.dispatchEvent(new Event("pointerdown"));

    await vi.advanceTimersByTimeAsync(120_000);

    expect(remember).not.toHaveBeenCalled();
  });
});