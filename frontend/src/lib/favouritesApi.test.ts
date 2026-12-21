import {
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import {
  getBooks,
  getFavourites,
  saveFavourite,
} from "./api";

import {
  startSession,
  clearSession,
} from "./authSession";

beforeEach(() => {
  startSession(
    { id: "fixture", username: "fixture", role: "reader" },
    "fixture-csrf",
    {}
  );
});

afterEach(() => {
  clearSession();
  vi.unstubAllGlobals();
});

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

describe("Favourites API", () => {
  it("retrieves account favourites without caching", async () => {
    const fetchMock = mockResponse({
      bookIds: ["book-a", "book-b"],
    });

    expect(await getFavourites()).toEqual({
      bookIds: ["book-a", "book-b"],
    });

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/favourites",
      expect.objectContaining({
        cache: "no-store",
      })
    );

    const headers = new Headers(
      fetchMock.mock.calls[0][1].headers
    );

    expect(headers.get("X-Hermes-Account")).toBe("fixture");
  });

  it("supports an empty favourites collection", async () => {
    mockResponse({ bookIds: [] });

    expect(await getFavourites()).toEqual({
      bookIds: [],
    });
  });

  it("adds favourites using authenticated PUT", async () => {
    const fetchMock = mockResponse({
      bookId: "book/a",
      favourite: true,
    });

    expect(await saveFavourite("book/a", true)).toEqual({
      bookId: "book/a",
      favourite: true,
    });

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/books/book%2Fa/favourite",
      expect.objectContaining({
        method: "PUT",
        body: JSON.stringify({ favourite: true }),
      })
    );

    const headers = new Headers(
      fetchMock.mock.calls[0][1].headers
    );

    expect(headers.get("X-Hermes-CSRF")).toBe("fixture-csrf");
    expect(headers.get("X-Hermes-Account")).toBe("fixture");
    expect(headers.get("Content-Type")).toBe("application/json");
  });

  it("removes favourites explicitly", async () => {
    const fetchMock = mockResponse({
      bookId: "book-a",
      favourite: false,
    });

    await saveFavourite("book-a", false);

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/books/book-a/favourite",
      expect.objectContaining({
        method: "PUT",
        body: JSON.stringify({ favourite: false }),
      })
    );
  });

  it("preserves save errors", async () => {
    mockResponse({ error: "Book not found" }, 404);

    await expect(
      saveFavourite("missing", true)
    ).rejects.toThrow("Book not found");
  });

  it("supports cancellation when loading favourites", async () => {
    const fetchMock = mockResponse({ bookIds: [] });
    const controller = new AbortController();

    await getFavourites(controller.signal);
    controller.abort();

    expect(
      fetchMock.mock.calls[0][1].signal.aborted
    ).toBe(true);
  });

  it("supports paginated global favourite searches", async () => {
    const fetchMock = mockResponse({
      books: [],
      total: 0,
    });

    await getBooks(
      "Batman",
      "cbz",
      48,
      48,
      undefined,
      "favourites",
      ""
    );

    const url = new URL(
      fetchMock.mock.calls[0][0],
      "http://localhost"
    );

    expect(url.searchParams.get("status")).toBe("favourites");
    expect(url.searchParams.get("search")).toBe("Batman");
    expect(url.searchParams.get("format")).toBe("cbz");
    expect(url.searchParams.get("limit")).toBe("48");
    expect(url.searchParams.get("offset")).toBe("48");
    expect(url.searchParams.has("libraryId")).toBe(false);
  });
});
