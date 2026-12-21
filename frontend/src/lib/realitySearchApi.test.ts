import {
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import {
  searchRealities,
  getRealities,
  type RealitySummary,
} from "./universeApi";

import {
  startSession,
  clearSession,
} from "./authSession";

beforeEach(() => {
  startSession(
    { id: "fixture", username: "fixture", role: "reader" },
    "fixture-csrf",
    {},
  );
});

afterEach(() => {
  clearSession();
  vi.unstubAllGlobals();
});

function reality(
  id = 616,
  franchise = "marvel",
): RealitySummary {
  return {
    id,
    franchise,
    name: "Prime Reality",
    designation: `Earth-${id}`,
    publicationYear: null,
    publicationYearUncertain: false,
    issueCount: 100,
  };
}

function mockResponse(body: unknown, status = 200) {
  const fetchMock = vi.fn().mockResolvedValue(
    new Response(JSON.stringify(body), {
      status,
      headers: {
        "Content-Type": "application/json",
      },
    }),
  );

  vi.stubGlobal("fetch", fetchMock);

  return fetchMock;
}

describe("Global reality discovery", () => {
  it("searches the complete franchise catalog", async () => {
    const result = {
      realities: [reality()],
      total: 1,
      limit: 48,
      offset: 0,
    };

    const fetchMock = mockResponse(result);

    expect(
      await searchRealities("marvel", " Earth-616 "),
    ).toEqual(result);

    const url = new URL(
      fetchMock.mock.calls[0][0],
      "http://localhost",
    );

    expect(url.pathname).toBe("/api/realities/search");
    expect(url.searchParams.get("franchise")).toBe("marvel");
    expect(url.searchParams.get("search")).toBe("Earth-616");
    expect(url.searchParams.get("limit")).toBe("48");
    expect(url.searchParams.get("offset")).toBe("0");

    const options = fetchMock.mock.calls[0][1];

    expect(options.cache).toBe("no-store");

    expect(
      new Headers(options.headers).get("X-Hermes-Account"),
    ).toBe("fixture");
  });

  it("supports discovery without a search term", async () => {
    const fetchMock = mockResponse({
      realities: [reality()],
      total: 1,
      limit: 48,
      offset: 0,
    });

    await searchRealities("marvel");

    const url = new URL(
      fetchMock.mock.calls[0][0],
      "http://localhost",
    );

    expect(url.searchParams.get("search")).toBe("");
  });

  it("supports exact server pagination", async () => {
    const result = {
      realities: [reality(1610)],
      total: 97,
      limit: 48,
      offset: 96,
    };

    const fetchMock = mockResponse(result);

    expect(
      await searchRealities("marvel", "", 48, 96),
    ).toEqual(result);

    const url = new URL(
      fetchMock.mock.calls[0][0],
      "http://localhost",
    );

    expect(url.searchParams.get("offset")).toBe("96");
  });

  it("preserves literal search characters", async () => {
    const search = "Earth_% & alternate";

    const fetchMock = mockResponse({
      realities: [],
      total: 0,
      limit: 48,
      offset: 0,
    });

    await searchRealities("marvel", search);

    const url = new URL(
      fetchMock.mock.calls[0][0],
      "http://localhost",
    );

    expect(url.searchParams.get("search")).toBe(search);
  });

  it("supports DC independently", async () => {
    const result = {
      realities: [reality(1, "dc")],
      total: 1,
      limit: 48,
      offset: 0,
    };

    mockResponse(result);

    expect(await searchRealities("dc")).toEqual(result);
  });

  it("supports empty search results", async () => {
    const result = {
      realities: [],
      total: 0,
      limit: 48,
      offset: 0,
    };

    mockResponse(result);

    expect(
      await searchRealities("marvel", "unknown"),
    ).toEqual(result);
  });

  it("supports offsets beyond the final page", async () => {
    const result = {
      realities: [],
      total: 10,
      limit: 48,
      offset: 96,
    };

    mockResponse(result);

    expect(
      await searchRealities("marvel", "", 48, 96),
    ).toEqual(result);
  });

  it.each([
    404,
    503,
    500,
  ])("preserves HTTP error %s", async status => {
    mockResponse({ error: "Unavailable" }, status);

    await expect(
      searchRealities("marvel"),
    ).rejects.toThrow(`Universe request failed: ${status}`);
  });

  it("supports request cancellation", async () => {
    const controller = new AbortController();

    const fetchMock = vi.fn(
      (_url: string, options: RequestInit) =>
        new Promise<Response>((_resolve, reject) => {
          options.signal?.addEventListener(
            "abort",
            () => reject(
              new DOMException("Aborted", "AbortError"),
            ),
            { once: true },
          );
        }),
    );

    vi.stubGlobal("fetch", fetchMock);

    const pending = searchRealities(
      "marvel", "Earth", 48, 0, controller.signal,
    );

    const assertion = expect(pending).rejects.toThrow();

    controller.abort();

    await assertion;

    expect(
      fetchMock.mock.calls[0][1].signal?.aborted,
    ).toBe(true);
  });

  it("rejects responses delivered after an account switch", async () => {
    let resolve!: (response: Response) => void;

    vi.stubGlobal(
      "fetch",
      vi.fn(() => new Promise<Response>(r => {
        resolve = r;
      })),
    );

    const pending = searchRealities("marvel");
    const assertion = expect(pending).rejects.toThrow();

    clearSession();

    startSession(
      { id: "other", username: "other", role: "reader" },
      "other-csrf",
      {},
    );

    resolve(new Response(JSON.stringify({
      realities: [reality()],
      total: 1,
      limit: 48,
      offset: 0,
    })));

    await assertion;
  });

  it("preserves the legacy discovery endpoint", async () => {
    const result = [reality()];
    const fetchMock = mockResponse(result);

    expect(await getRealities("marvel")).toEqual(result);

    const url = new URL(
      fetchMock.mock.calls[0][0],
      "http://localhost",
    );

    expect(url.pathname).toBe("/api/realities");
  });
});

describe("Reality search response validation", () => {
  const valid = {
    realities: [reality()],
    total: 1,
    limit: 48,
    offset: 0,
  };

  it.each([
    ["null response", null],
    ["legacy array", [reality()]],
    ["missing realities", { ...valid, realities: null }],
    ["negative total", { ...valid, total: -1 }],
    ["fractional total", { ...valid, total: 1.5 }],
    ["wrong limit", { ...valid, limit: 16 }],
    ["wrong offset", { ...valid, offset: 48 }],
    ["inconsistent count", { ...valid, total: 2 }],
    ["unexpected result", { ...valid, total: 0 }],
  ])("rejects %s", async (_name, body) => {
    mockResponse(body);

    await expect(
      searchRealities("marvel"),
    ).rejects.toThrow("Invalid reality search response");
  });

  it.each([
    ["wrong franchise", reality(1, "dc")],
    ["invalid ID", { ...reality(), id: 0 }],
    ["fractional ID", { ...reality(), id: 1.5 }],
    ["negative count", { ...reality(), issueCount: -1 }],
    ["fractional count", { ...reality(), issueCount: 0.5 }],
    ["invalid name", { ...reality(), name: null }],
    ["invalid designation", { ...reality(), designation: null }],
    ["null identity", null],
  ])("rejects %s", async (_name, item) => {
    mockResponse({
      ...valid,
      realities: [item],
    });

    await expect(
      searchRealities("marvel"),
    ).rejects.toThrow("Invalid reality search identity");
  });

  it("rejects duplicate reality identities", async () => {
    mockResponse({
      ...valid,
      realities: [reality(), reality()],
      total: 2,
    });

    await expect(
      searchRealities("marvel"),
    ).rejects.toThrow("Invalid reality search identity");
  });
});
