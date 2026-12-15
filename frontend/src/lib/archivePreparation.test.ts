import { beforeEach } from "vitest";
import { startSession, clearSession } from "./authSession";
beforeEach(() => startSession({ id: "fixture", username: "fixture", role: "admin" }, "fixture-csrf", {}));
import {
  afterEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import { prepareArchive } from "./api";

afterEach(() => { clearSession();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("archive preparation API", () => {
  it("sends a POST request to the preparation endpoint", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(null, { status: 204 })
    );

    vi.stubGlobal("fetch", fetchMock);

    await prepareArchive("book-123");

    expect(fetchMock).toHaveBeenCalledTimes(1);

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/books/book-123/prepare",
      expect.objectContaining({
        method: "POST",
        cache: "no-store",
      })
    );
  });

  it("encodes book identifiers safely", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(null, { status: 204 })
    );

    vi.stubGlobal("fetch", fetchMock);

    await prepareArchive("book/a b");

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/books/book%2Fa%20b/prepare",
      expect.any(Object)
    );
  });

  it("accepts an empty HTTP 204 response", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        new Response(null, { status: 204 })
      )
    );

    await expect(
      prepareArchive("book")
    ).resolves.toBeUndefined();
  });

  it("rejects unsuccessful HTTP responses", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        new Response(null, { status: 503 })
      )
    );

    await expect(
      prepareArchive("book")
    ).rejects.toThrow("Archive preparation failed: 503");
  });

  it("propagates network errors", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockRejectedValue(
        new Error("Network unavailable")
      )
    );

    await expect(
      prepareArchive("book")
    ).rejects.toThrow("Network unavailable");
  });

  it("forwards the caller cancellation signal", async () => {
    const controller = new AbortController();

    const fetchMock = vi.fn().mockResolvedValue(
      new Response(null, { status: 204 })
    );

    vi.stubGlobal("fetch", fetchMock);

    await prepareArchive("book", controller.signal);

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/books/book/prepare",
      expect.objectContaining({
        signal: expect.any(AbortSignal),
      })
    );
    controller.abort();
    expect(fetchMock.mock.calls[0][1].signal.aborted).toBe(true);
  });
});
