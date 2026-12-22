import { describe, expect, it } from "vitest";
import {
  portraitRequestLimiter,
  MAX_CONCURRENT_PORTRAIT_REQUESTS,
  PORTRAIT_REQUEST_TIMEOUT,
} from "./portraitRequestLimiter";
import { coverRequestLimiter } from "./coverRequestLimiter";

function deferred() {
  let resolve!: () => void;
  const promise = new Promise<void>(done => {
    resolve = done;
  });
  return { promise, resolve };
}

describe("Portrait request limiter", () => {
  it("uses conservative portrait defaults", () => {
    expect(MAX_CONCURRENT_PORTRAIT_REQUESTS).toBe(3);
    expect(PORTRAIT_REQUEST_TIMEOUT).toBe(15000);
  });

  it("limits simultaneous portrait requests", async () => {
    const gate = deferred();
    let active = 0;
    let peak = 0;

    const requests = Array.from({ length: 24 }, () =>
      portraitRequestLimiter.run(async () => {
        active++;
        peak = Math.max(peak, active);
        await gate.promise;
        active--;
      })
    );

    await Promise.resolve();
    const initialActive = active;

    gate.resolve();
    await Promise.all(requests);

    expect(initialActive).toBe(3);
    expect(peak).toBe(3);
    expect(active).toBe(0);
  });

  it("cancels queued portrait requests", async () => {
    const gate = deferred();
    const controller = new AbortController();
    let started = false;

    const active = Array.from({ length: 3 }, () =>
      portraitRequestLimiter.run(() => gate.promise)
    );

    const waiting = portraitRequestLimiter.run(async () => {
      started = true;
    }, controller.signal);

    const rejection = expect(waiting).rejects.toMatchObject({
      name: "AbortError",
    });

    controller.abort();
    gate.resolve();

    await Promise.all(active);
    await rejection;

    expect(started).toBe(false);
  });

  it("releases slots after failures", async () => {
    await expect(
      portraitRequestLimiter.run(async () => {
        throw new Error("Portrait unavailable");
      })
    ).rejects.toThrow("Portrait unavailable");

    await expect(
      portraitRequestLimiter.run(async () => "ready")
    ).resolves.toBe("ready");
  });

  it("keeps cover requests independent", async () => {
    const gate = deferred();

    const portraits = Array.from({ length: 3 }, () =>
      portraitRequestLimiter.run(() => gate.promise)
    );

    let coverStarted = false;

    const cover = coverRequestLimiter.run(async () => {
      coverStarted = true;
    });

    await Promise.resolve();
    const independent = coverStarted;

    gate.resolve();
    await Promise.all([...portraits, cover]);

    expect(independent).toBe(true);
  });
});