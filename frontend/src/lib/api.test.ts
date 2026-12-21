import { beforeEach } from "vitest";
import { startSession, clearSession } from "./authSession";
beforeEach(() => startSession({ id: "fixture", username: "fixture", role: "admin" }, "fixture-csrf", {}));
import { afterEach, describe, expect, it, vi } from "vitest";

import {
  getBooks,
  getCollections,
  CollectionBackendCompatibilityError,
  getLibraries,
  getLibrary,
  createLibrary,
  configureLibrary,
  scanLibrary,
  type LibraryInput,
} from "./api";

const input: LibraryInput = {
  name: "Manga",
  rootPath: "/test/manga",
  type: "manga",
};

/**
 * Installs a mocked fetch response for an API test.
 */
function mockResponse(body: unknown, status = 200) {
  const fetchMock = vi.fn().mockResolvedValue(
    new Response(JSON.stringify(body), {
      status,
      headers: {
        "Content-Type": "application/json",
      },
    })
  );

  vi.stubGlobal("fetch", fetchMock);

  return fetchMock;
}

afterEach(() => { clearSession();
  vi.unstubAllGlobals();
});

describe("Library API", () => {
  it("retrieves registered libraries", async () => {
    const fetchMock = mockResponse([]);

    expect(await getLibraries()).toEqual([]);

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/libraries",
      expect.objectContaining({
        cache: "no-store",
      })
    );
  });

  it("retrieves a library by encoded ID", async () => {
    const fetchMock = mockResponse({ id: "a/b" });

    await getLibrary("a/b");

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/libraries/a%2Fb",
      expect.any(Object)
    );
  });

  it("creates a library using POST", async () => {
    const fetchMock = mockResponse({ id: "manga" }, 201);

    await createLibrary(input);

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/libraries",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify(input),
      })
    );
  });

  it("configures a library using PUT", async () => {
    const fetchMock = mockResponse({ id: "default" });

    await configureLibrary("default", input);

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/libraries/default",
      expect.objectContaining({
        method: "PUT",
        body: JSON.stringify(input),
      })
    );
  });

  it("scans an individual library using POST", async () => {
    const result = {
      libraryId: "manga",
      added: 10,
      total: 10,
    };

    const fetchMock = mockResponse(result);

    expect(await scanLibrary("manga")).toEqual(result);

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/libraries/manga/scan",
      expect.objectContaining({
        method: "POST",
      })
    );
  });

  it("includes library filters in book requests", async () => {
    const fetchMock = mockResponse({
      books: [],
      total: 0,
    });

    await getBooks(
      "Batman", "cbz", 48, 96,
      undefined, "unread", "comics"
    );

    const url = new URL(
      fetchMock.mock.calls[0][0],
      "http://localhost"
    );

    expect(url.searchParams.get("libraryId")).toBe("comics");
    expect(url.searchParams.get("search")).toBe("Batman");
    expect(url.searchParams.get("format")).toBe("cbz");
    expect(url.searchParams.get("status")).toBe("unread");
    expect(url.searchParams.get("limit")).toBe("48");
    expect(url.searchParams.get("offset")).toBe("96");
  });

  it("preserves global browsing without a library filter", async () => {
    const fetchMock = mockResponse({
      books: [],
      total: 0,
    });

    await getBooks();

    const url = new URL(
      fetchMock.mock.calls[0][0],
      "http://localhost"
    );

    expect(url.searchParams.has("libraryId")).toBe(false);
  });

  it("preserves JSON server error messages", async () => {
    mockResponse({
      error: "Directory overlaps another library",
    }, 400);

    await expect(createLibrary(input)).rejects.toThrow(
      "Directory overlaps another library"
    );
  });

  it("preserves plain-text server error messages", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        new Response("Library root not allowed", {
          status: 403,
        })
      )
    );

    await expect(scanLibrary("manga")).rejects.toThrow(
      "Library root not allowed"
    );
  });

  it("forwards cancellation signals", async () => {
    const fetchMock = mockResponse([]);
    const controller = new AbortController();

    await getLibraries(controller.signal);

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/libraries",
      expect.objectContaining({
        signal: expect.any(AbortSignal),
      })
    );
    controller.abort();
    expect(fetchMock.mock.calls[0][1].signal.aborted).toBe(true);
  });
});

describe("Collections API", () => {
  it("requests all collected editions by default", async () => {
    const fetchMock = mockResponse({
      collection: "all",
      publishers: [],
      books: [],
      total: 0,
      limit: 48,
      offset: 0,
      formats: [],
    });

    await getCollections();

    const url = new URL(
      fetchMock.mock.calls[0][0],
      "http://localhost"
    );

    expect(url.pathname).toBe("/api/books");
    expect(url.searchParams.get("collection")).toBe("all");
    expect(url.searchParams.get("limit")).toBe("48");
    expect(url.searchParams.get("offset")).toBe("0");
  });

  it.each(["all", "omnibus", "confirmed"] as const)(
    "forwards the %s collection filter",
    async filter => {
      const fetchMock = mockResponse({
        collection: filter,
        publishers: [],
        books: [],
        total: 0,
      });

      await getCollections("", filter);

      const url = new URL(
        fetchMock.mock.calls[0][0],
        "http://localhost"
      );

      expect(url.searchParams.get("collection")).toBe(filter);
    }
  );

  it("combines collection filters with search and pagination", async () => {
    const fetchMock = mockResponse({
      collection: "confirmed",
      publishers: [],
      books: [],
      total: 0,
    });

    await getCollections(
      "Spider-Man",
      "confirmed",
      48,
      96,
      undefined,
      "completed",
      "comics"
    );

    const url = new URL(
      fetchMock.mock.calls[0][0],
      "http://localhost"
    );

    expect(url.searchParams.get("search")).toBe("Spider-Man");
    expect(url.searchParams.get("collection")).toBe("confirmed");
    expect(url.searchParams.get("status")).toBe("completed");
    expect(url.searchParams.get("libraryId")).toBe("comics");
    expect(url.searchParams.get("limit")).toBe("48");
    expect(url.searchParams.get("offset")).toBe("96");
  });

  it("does not change ordinary library requests", async () => {
    const fetchMock = mockResponse({
      books: [],
      total: 0,
    });

    await getBooks();

    const url = new URL(
      fetchMock.mock.calls[0][0],
      "http://localhost"
    );

    expect(url.searchParams.has("collection")).toBe(false);
  });

  it("forwards cancellation signals", async () => {
    const fetchMock = mockResponse({
      collection: "all",
      publishers: [],
      books: [],
      total: 0,
    });

    const controller = new AbortController();

    await getCollections(
      "", "all", 48, 0, controller.signal
    );

    expect(fetchMock.mock.calls[0][1].signal)
      .toBeInstanceOf(AbortSignal);

    controller.abort();

    expect(fetchMock.mock.calls[0][1].signal.aborted)
      .toBe(true);
  });

  it("rejects unsuccessful collection requests", async () => {
    mockResponse({ error: "Unavailable" }, 503);

    await expect(getCollections()).rejects.toThrow(
      "Request failed: 503"
    );
  });
});

describe("Collection backend compatibility", () => {
  it("rejects older backends without filter acknowledgement", async () => {
    mockResponse({
      books: [{ id: "regular-comic" }],
      total: 1,
      limit: 48,
      offset: 0,
      formats: ["cbz"],
    });

    await expect(getCollections()).rejects.toBeInstanceOf(
      CollectionBackendCompatibilityError
    );
  });

  it("rejects an incorrect filter acknowledgement", async () => {
    mockResponse({
      collection: "omnibus",
      publishers: [],
      books: [],
      total: 0,
    });

    await expect(
      getCollections("", "confirmed")
    ).rejects.toBeInstanceOf(
      CollectionBackendCompatibilityError
    );
  });

  it("accepts acknowledged empty collections", async () => {
    const result = {
      collection: "confirmed",
      publishers: [],
      books: [],
      total: 0,
      limit: 48,
      offset: 0,
      formats: [],
    };

    mockResponse(result);

    expect(
      await getCollections("", "confirmed")
    ).toEqual(result);
  });
});


describe("Collection publisher API", () => {
  it("forwards publisher with combined collection filters", async () => {
    const result = {
      collection: "all",
      publisher: "publisher:marvel",
      publishers: [
        {
          value: "publisher:marvel",
          label: "Marvel",
          count: 120,
        },
      ],
      books: [],
      total: 60,
    };

    const fetchMock = mockResponse(result);

    expect(await getCollections(
      "Spider-Man", "all", 48, 48,
      undefined, "unread", "", "publisher:marvel"
    )).toEqual(result);

    const url = new URL(
      fetchMock.mock.calls[0][0],
      "http://localhost"
    );

    expect(url.searchParams.get("publisher"))
      .toBe("publisher:marvel");
    expect(url.searchParams.get("collection")).toBe("all");
    expect(url.searchParams.get("search")).toBe("Spider-Man");
    expect(url.searchParams.get("status")).toBe("unread");
    expect(url.searchParams.get("offset")).toBe("48");
  });

  it("supports unknown publishers", async () => {
    const fetchMock = mockResponse({
      collection: "all",
      publisher: "unknown",
      publishers: [
        {
          value: "unknown",
          label: "Unknown publisher",
          count: 12,
        },
      ],
      books: [],
      total: 12,
    });

    await getCollections(
      "", "all", 48, 0,
      undefined, "", "", "unknown"
    );

    const url = new URL(
      fetchMock.mock.calls[0][0],
      "http://localhost"
    );

    expect(url.searchParams.get("publisher")).toBe("unknown");
  });

  it("omits publisher for all-publisher browsing", async () => {
    const fetchMock = mockResponse({
      collection: "all",
      publishers: [],
      books: [],
      total: 0,
    });

    await getCollections();

    const url = new URL(
      fetchMock.mock.calls[0][0],
      "http://localhost"
    );

    expect(url.searchParams.has("publisher")).toBe(false);
  });

  it("rejects backends without publisher options", async () => {
    mockResponse({
      collection: "all",
      books: [],
      total: 0,
    });

    await expect(getCollections()).rejects.toBeInstanceOf(
      CollectionBackendCompatibilityError
    );
  });

  it("rejects ignored publisher filters", async () => {
    mockResponse({
      collection: "all",
      publishers: [],
      books: [],
      total: 0,
    });

    await expect(getCollections(
      "", "all", 48, 0,
      undefined, "", "", "publisher:marvel"
    )).rejects.toBeInstanceOf(
      CollectionBackendCompatibilityError
    );
  });

  it("rejects incorrect publisher acknowledgements", async () => {
    mockResponse({
      collection: "all",
      publisher: "publisher:dc",
      publishers: [],
      books: [],
      total: 0,
    });

    await expect(getCollections(
      "", "all", 48, 0,
      undefined, "", "", "publisher:marvel"
    )).rejects.toBeInstanceOf(
      CollectionBackendCompatibilityError
    );
  });

  it("preserves ordinary library requests", async () => {
    const fetchMock = mockResponse({
      books: [],
      total: 0,
    });

    await getBooks(
      "", "", 48, 0,
      undefined, "", "", "", "publisher:marvel"
    );

    const url = new URL(
      fetchMock.mock.calls[0][0],
      "http://localhost"
    );

    expect(url.searchParams.has("publisher")).toBe(false);
    expect(url.searchParams.has("collection")).toBe(false);
  });
});