import {
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import {
  clearSession,
  startSession,
} from "./authSession";

import {
  getRealityStatistics,
  validateRealityStatistics,
  type RealityStatistics,
} from "./universeApi";

const fixture: RealityStatistics = {
  realityId: 1,
  total: 10,
  owned: 6,
  standalone: 4,
  collected: 2,
  completed: 2,
  inProgress: 1,
  unread: 1,
  progressUnknown: 2,
  missing: 2,
  ambiguous: 1,
  uncertain: 1,
};

function jsonResponse(value: unknown) {
  return new Response(JSON.stringify(value), {
    status: 200,
    headers: {
      "Content-Type": "application/json",
    },
  });
}

beforeEach(() => {
  startSession(
    {
      id: "atlas-a",
      username: "alpha",
      role: "reader",
    },
    "fixture-csrf",
    {},
  );
});

afterEach(() => {
  clearSession();
  vi.unstubAllGlobals();
});

describe("reality statistics validation", () => {
  it("accepts consistent statistics", () => {
    expect(
      validateRealityStatistics(fixture, 1),
    ).toEqual(fixture);
  });

  it("accepts an empty reality", () => {
    const empty = Object.fromEntries(
      Object.keys(fixture).map((key) => [key, 0]),
    );

    empty.realityId = 2;

    expect(
      validateRealityStatistics(empty, 2),
    ).toEqual(empty);
  });

  it.each([
    null,
    undefined,
    [],
    "invalid",
    42,
    {},
  ])("rejects malformed responses: %j", (value) => {
    expect(() =>
      validateRealityStatistics(value, 1),
    ).toThrow();
  });

  it.each([
    -1,
    1.5,
    NaN,
    Infinity,
    100001,
    "10",
    null,
    undefined,
  ])("rejects invalid counts: %j", (total) => {
    expect(() =>
      validateRealityStatistics(
        { ...fixture, total },
        1,
      ),
    ).toThrow();
  });

  it.each(
    Object.keys(fixture).filter(
      (key) => key !== "realityId",
    ),
  )("requires the count %s", (key) => {
    const invalid: Record<string, unknown> = {
      ...fixture,
    };

    delete invalid[key];

    expect(() =>
      validateRealityStatistics(invalid, 1),
    ).toThrow();
  });

  it("rejects another reality's response", () => {
    expect(() =>
      validateRealityStatistics(fixture, 2),
    ).toThrow("Invalid reality statistics identity");
  });

  it.each([
    { total: 11 },
    { owned: 7, missing: 1 },
    { standalone: 5, collected: 1, progressUnknown: 1 },
    { progressUnknown: 1 },
    { completed: 3 },
    { unread: 2 },
  ])("rejects inconsistent totals: %j", (patch) => {
    expect(() =>
      validateRealityStatistics(
        { ...fixture, ...patch },
        1,
      ),
    ).toThrow("Inconsistent reality statistics");
  });
});

describe("authenticated reality statistics API", () => {
  it("requests only the selected reality", async () => {
    const fetchMock = vi.fn(async () =>
      jsonResponse(fixture),
    );

    vi.stubGlobal("fetch", fetchMock);

    expect(
      await getRealityStatistics(1),
    ).toEqual(fixture);

    expect(fetchMock).toHaveBeenCalledTimes(1);

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/realities/1/statistics",
      expect.objectContaining({
        cache: "no-store",
        credentials: "same-origin",
        headers: expect.any(Headers),
        signal: expect.any(AbortSignal),
      }),
    );

    const request = fetchMock.mock.calls[0] as unknown as [
      string,
      RequestInit,
    ];

    expect(
      new Headers(request[1].headers).get(
        "X-Hermes-Account",
      ),
    ).toBe("atlas-a");
  });

  it.each([
    0,
    -1,
    1.5,
    NaN,
    Infinity,
    Number.MAX_SAFE_INTEGER + 1,
  ])("rejects invalid reality ID %j", async (id) => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);

    await expect(
      getRealityStatistics(id),
    ).rejects.toThrow("Invalid reality statistics identity");

    expect(fetchMock).not.toHaveBeenCalled();
  });

  it.each([400, 404, 422, 500, 503, 504])(
    "preserves HTTP failure %i",
    async (status) => {
      vi.stubGlobal(
        "fetch",
        vi.fn(async () => new Response(null, { status })),
      );

      await expect(
        getRealityStatistics(1),
      ).rejects.toThrow(
        `Universe request failed: ${status}`,
      );
    },
  );

  it("rejects invalid server statistics", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        jsonResponse({ ...fixture, owned: 99 }),
      ),
    );

    await expect(
      getRealityStatistics(1),
    ).rejects.toThrow("Inconsistent reality statistics");
  });

  it("does not request statistics after cancellation", async () => {
    const controller = new AbortController();
    controller.abort();

    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);

    await expect(
      getRealityStatistics(1, controller.signal),
    ).rejects.toMatchObject({ name: "AbortError" });

    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("rejects a response after request cancellation", async () => {
    const controller = new AbortController();

    let resolve!: (response: Response) => void;

    vi.stubGlobal(
      "fetch",
      vi.fn(() =>
        new Promise<Response>((done) => {
          resolve = done;
        }),
      ),
    );

    const pending = getRealityStatistics(
      1,
      controller.signal,
    );

    controller.abort();
    resolve(jsonResponse(fixture));

    await expect(pending).rejects.toMatchObject({
      name: "AbortError",
    });
  });

  it("rejects responses from a previous account", async () => {
    let resolve!: (response: Response) => void;

    vi.stubGlobal(
      "fetch",
      vi.fn(() =>
        new Promise<Response>((done) => {
          resolve = done;
        }),
      ),
    );

    const pending = getRealityStatistics(1);

    startSession(
      {
        id: "atlas-b",
        username: "beta",
        role: "reader",
      },
      "fixture-csrf-b",
      {},
    );

    resolve(jsonResponse(fixture));

    await expect(pending).rejects.toMatchObject({
      name: "AbortError",
    });
  });

  it("rejects responses when the session changes during decoding", async () => {
    let resolve!: (value: unknown) => void;
    let decoding!: () => void;

    const started = new Promise<void>((done) => {
      decoding = done;
    });

    vi.stubGlobal(
      "fetch",
      vi.fn(async () => ({
        ok: true,
        status: 200,
        json: () =>
          new Promise<unknown>((done) => {
            resolve = done;
            decoding();
          }),
      })),
    );

    const pending = getRealityStatistics(1);

    await started;

    clearSession();
    resolve(fixture);

    await expect(pending).rejects.toMatchObject({
      name: "AbortError",
    });
  });

  it("does not request statistics without an account", async () => {
    clearSession();

    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);

    await expect(
      getRealityStatistics(1),
    ).rejects.toMatchObject({ name: "AbortError" });

    expect(fetchMock).not.toHaveBeenCalled();
  });
});
