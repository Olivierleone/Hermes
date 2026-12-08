import { describe, expect, it } from "vitest";
import {
  RequestLimiter,
  MAX_CONCURRENT_COVER_REQUESTS,
  COVER_REQUEST_TIMEOUT,
} from "./coverRequestLimiter";

/**
 * Creates a manually controlled promise for deterministic
 * concurrency testing without network requests.
 */
function deferred() {
  let resolve!: () => void;

  const promise = new Promise<void>(done => {
    resolve = done;
  });

  return { promise, resolve };
}

describe("Cover request limiter", () => {
  it("preserves conservative default limits", () => {
    expect(MAX_CONCURRENT_COVER_REQUESTS).toBe(4);
    expect(COVER_REQUEST_TIMEOUT).toBe(10000);
  });

  it("rejects invalid concurrency limits", () => {
    for (const limit of [0, -1, 1.5, NaN]) {
      expect(() => new RequestLimiter(limit)).toThrow();
    }
  });

  it("limits simultaneous requests", async () => {
    const limiter = new RequestLimiter(4);
    const gate = deferred();

    let active = 0;
    let peak = 0;

    const requests = Array.from({ length: 20 }, () =>
      limiter.run(async () => {
        active++;
        peak = Math.max(peak, active);

        await gate.promise;

        active--;
      })
    );

    await Promise.resolve();

    expect(active).toBe(4);

    gate.resolve();
    await Promise.all(requests);

    expect(peak).toBe(4);
    expect(active).toBe(0);
  });

  it("processes waiting requests in FIFO order", async () => {
    const limiter = new RequestLimiter(1);
    const gate = deferred();
    const order: number[] = [];

    const first = limiter.run(() => gate.promise);

    const second = limiter.run(async () => {
      order.push(2);
    });

    const third = limiter.run(async () => {
      order.push(3);
    });

    gate.resolve();

    await Promise.all([first, second, third]);

    expect(order).toEqual([2, 3]);
  });

  it("removes cancelled waiting requests", async () => {
    const limiter = new RequestLimiter(1);
    const gate = deferred();
    const controller = new AbortController();

    let started = false;

    const first = limiter.run(() => gate.promise);

    const waiting = limiter.run(async () => {
      started = true;
    }, controller.signal);

    const rejection = expect(waiting).rejects.toMatchObject({
      name: "AbortError",
    });

    controller.abort();
    await rejection;

    gate.resolve();
    await first;

    expect(started).toBe(false);
  });

  it("rejects requests cancelled before scheduling", async () => {
    const limiter = new RequestLimiter(1);
    const controller = new AbortController();

    controller.abort();

    await expect(
      limiter.run(async () => "unexpected", controller.signal)
    ).rejects.toMatchObject({
      name: "AbortError",
    });
  });

  it("releases concurrency slots after failures", async () => {
    const limiter = new RequestLimiter(1);

    const failed = limiter.run(async () => {
      throw new Error("Network failure");
    });

    const next = limiter.run(async () => "success");

    await expect(failed).rejects.toThrow("Network failure");
    await expect(next).resolves.toBe("success");
  });
});
