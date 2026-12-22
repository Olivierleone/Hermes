import { describe, expect, it, vi } from "vitest";
import { ReaderProgressQueue } from "./readerProgressQueue";

function deferred() {
  let resolve!: () => void;
  const promise = new Promise<void>(done => {
    resolve = done;
  });
  return { promise, resolve };
}

const valid = () => true;

describe("ReaderProgressQueue", () => {
  it("serializes writes", async () => {
    const queue = new ReaderProgressQueue();
    const gate = deferred();
    const order: string[] = [];

    const first = queue.enqueue("1", async () => {
      order.push("first-start");
      await gate.promise;
      order.push("first-end");
    }, valid);

    const second = queue.enqueue("2", async () => {
      order.push("second");
    }, valid);

    await Promise.resolve();
    await Promise.resolve();

    expect(order).toEqual(["first-start"]);

    gate.resolve();
    await Promise.all([first, second]);

    expect(order).toEqual([
      "first-start", "first-end", "second"
    ]);
  });

  it("deduplicates pending identical writes", async () => {
    const queue = new ReaderProgressQueue();
    const write = vi.fn(async () => {});

    const first = queue.enqueue("1", write, valid);
    const second = queue.enqueue("1", write, valid);

    expect(first).toBe(second);

    await Promise.all([first, second]);

    expect(write).toHaveBeenCalledTimes(1);
  });

  it("deduplicates successfully saved positions", async () => {
    const queue = new ReaderProgressQueue();
    const write = vi.fn(async () => {});

    await queue.enqueue("1", write, valid);
    await queue.enqueue("1", write, valid);

    expect(write).toHaveBeenCalledTimes(1);
  });

  it("allows backward navigation", async () => {
    const queue = new ReaderProgressQueue();
    const write = vi.fn(async () => {});

    await queue.enqueue("10", write, valid);
    await queue.enqueue("20", write, valid);
    await queue.enqueue("10", write, valid);

    expect(write).toHaveBeenCalledTimes(3);
  });

  it("preserves A-B-A navigation order", async () => {
    const queue = new ReaderProgressQueue();
    const order: string[] = [];

    const tasks = ["A", "B", "A"].map(key =>
      queue.enqueue(key, async () => {
        order.push(key);
      }, valid)
    );

    await Promise.all(tasks);

    expect(order).toEqual(["A", "B", "A"]);
  });

  it("allows retry after a failed write", async () => {
    const queue = new ReaderProgressQueue();

    const write = vi.fn(async () => {});
    write.mockRejectedValueOnce(new Error("Offline"));

    await expect(
      queue.enqueue("1", write, valid)
    ).rejects.toThrow("Offline");

    await queue.enqueue("1", write, valid);

    expect(write).toHaveBeenCalledTimes(2);
  });

  it("continues after an earlier write fails", async () => {
    const queue = new ReaderProgressQueue();
    const write = vi.fn(async () => {});

    const first = queue.enqueue("1", async () => {
      throw new Error("Failed");
    }, valid);

    const second = queue.enqueue("2", write, valid);

    await expect(first).rejects.toThrow("Failed");
    await second;

    expect(write).toHaveBeenCalledTimes(1);
  });

  it("rejects an invalid session before writing", async () => {
    const queue = new ReaderProgressQueue();
    const write = vi.fn(async () => {});

    await expect(
      queue.enqueue("1", write, () => false)
    ).rejects.toMatchObject({ name: "AbortError" });

    expect(write).not.toHaveBeenCalled();
  });

  it("rejects a queued write after session changes", async () => {
    const queue = new ReaderProgressQueue();
    const gate = deferred();
    let active = true;

    const first = queue.enqueue(
      "1", () => gate.promise, () => active
    );

    const write = vi.fn(async () => {});

    const second = queue.enqueue(
      "2", write, () => active
    );

    const results = Promise.allSettled([first, second]);

    await Promise.resolve();
    await Promise.resolve();

    active = false;
    gate.resolve();

    expect((await results).map(r => r.status))
      .toEqual(["rejected", "rejected"]);

    expect(write).not.toHaveBeenCalled();
  });

  it("does not remember partially failed writes", async () => {
    const queue = new ReaderProgressQueue();
    const write = vi.fn(async () => {});

    await queue.enqueue("1", write, valid);

    await expect(queue.enqueue("2", async () => {
      throw new Error("Partial failure");
    }, valid)).rejects.toThrow("Partial failure");

    await queue.enqueue("1", write, valid);

    expect(write).toHaveBeenCalledTimes(2);
  });

  it("distinguishes completion changes", async () => {
    const queue = new ReaderProgressQueue();
    const write = vi.fn(async () => {});

    await queue.enqueue("[10,false]", write, valid);
    await queue.enqueue("[10,true]", write, valid);

    expect(write).toHaveBeenCalledTimes(2);
  });
});
