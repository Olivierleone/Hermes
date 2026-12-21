import {
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import {
  getShowcaseArtwork,
  getShowcaseCandidates,
  saveShowcaseArtwork,
  uploadShowcaseArtwork,
  resetShowcaseArtwork,
  showcaseFingerprint,
  showcaseImageUrl,
  showcaseUploadPreviewUrl,
  MAX_ARTWORK_UPLOAD_BYTES,
  type ShowcaseArtwork,
} from "./api";

import {
  startSession,
  clearSession,
} from "./authSession";

const fingerprint = {
  sourceModified: "1780402234027411174",
  sourceSize: 1765000000,
};

const crop = {
  x: 0.4,
  y: 0,
  width: 0.2,
  height: 1,
};

const artwork: ShowcaseArtwork = {
  ...fingerprint,
  ...crop,
  bookId: "book/a",
  surface: "spine",
  source: "archive",
  sourcePage: 2,
  artworkKey: "a".repeat(64),
  revision: 3,
  updatedAt: 1797880000,
};

beforeEach(() => {
  startSession(
    {
      id: "fixture",
      username: "fixture",
      role: "admin",
    },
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

describe("Showcase API", () => {
  it("preserves exact archive fingerprint precision", () => {
    expect(showcaseFingerprint({
      modified: fingerprint.sourceModified,
      size: fingerprint.sourceSize,
    })).toEqual(fingerprint);
  });

  it("retrieves persistent surface assignments", async () => {
    const fetchMock = mockResponse([artwork]);

    expect(await getShowcaseArtwork("book/a"))
      .toEqual([artwork]);

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/books/book%2Fa/showcase",
      expect.objectContaining({
        cache: "no-store",
      })
    );

    const headers = new Headers(
      fetchMock.mock.calls[0][1].headers
    );

    expect(headers.get("X-Hermes-Account"))
      .toBe("fixture");
  });

  it("supports empty artwork assignments", async () => {
    mockResponse([]);
    expect(await getShowcaseArtwork("book/a"))
      .toEqual([]);
  });

  it("retrieves reviewable artwork candidates", async () => {
    const result = {
      ...fingerprint,
      pageCount: 300,
      comicInfoStatus: "verified",
      candidates: [{
        surface: "spine",
        sourcePage: 2,
        filename: "002_spine.png",
        evidence: "filename",
        reviewRequired: true,
      }],
    };

    const fetchMock = mockResponse(result);

    expect(await getShowcaseCandidates("book/a"))
      .toEqual(result);

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/books/book%2Fa/showcase/candidates",
      expect.objectContaining({
        cache: "no-store",
      })
    );
  });

  it("saves archive crops with exact fingerprints", async () => {
    const fetchMock = mockResponse([artwork]);

    const input = {
      ...fingerprint,
      source: "archive" as const,
      sourcePage: 2,
      crop,
    };

    expect(await saveShowcaseArtwork(
      "book/a", "spine", input
    )).toEqual([artwork]);

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/books/book%2Fa/showcase/spine",
      expect.objectContaining({
        method: "PUT",
        body: JSON.stringify(input),
        cache: "no-store",
      })
    );

    const headers = new Headers(
      fetchMock.mock.calls[0][1].headers
    );

    expect(headers.get("X-Hermes-CSRF"))
      .toBe("fixture-csrf");

    expect(headers.get("X-Hermes-Account"))
      .toBe("fixture");

    expect(headers.get("Content-Type"))
      .toBe("application/json");
  });

  it("supports recropping an uploaded original", async () => {
    const fetchMock = mockResponse([
      { ...artwork, source: "upload", sourcePage: 1 },
    ]);

    await saveShowcaseArtwork("book/a", "spine", {
      ...fingerprint,
      source: "upload",
      sourcePage: 1,
      crop,
    });

    const body = JSON.parse(
      fetchMock.mock.calls[0][1].body
    );

    expect(body.source).toBe("upload");
    expect(body.sourcePage).toBe(1);
    expect(body.crop).toEqual(crop);
  });

  it("uploads original artwork as binary data", async () => {
    const fetchMock = mockResponse([artwork]);

    const file = new File(
      ["fixture-image"],
      "spine.png",
      { type: "image/png" }
    );

    await uploadShowcaseArtwork(
      "book/a", "spine", fingerprint, file
    );

    const [path, options] = fetchMock.mock.calls[0];

    const url = new URL(path, "http://localhost");

    expect(url.pathname)
      .toBe("/api/books/book%2Fa/showcase/spine/upload");

    expect(url.searchParams.get("sourceModified"))
      .toBe(fingerprint.sourceModified);

    expect(url.searchParams.get("sourceSize"))
      .toBe(String(fingerprint.sourceSize));

    expect(options.method).toBe("POST");
    expect(options.body).toBe(file);

    const headers = new Headers(options.headers);

    expect(headers.get("Content-Type"))
      .toBe("application/octet-stream");

    expect(headers.get("X-Hermes-CSRF"))
      .toBe("fixture-csrf");
  });

  it("rejects empty uploads before network access", async () => {
    const fetchMock = mockResponse([]);
    const file = new File([], "empty.png");

    await expect(uploadShowcaseArtwork(
      "book/a", "spine", fingerprint, file
    )).rejects.toThrow("empty");

    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("rejects oversized uploads before network access", async () => {
    const fetchMock = mockResponse([]);

    const file = {
      size: MAX_ARTWORK_UPLOAD_BYTES + 1,
    } as File;

    await expect(uploadShowcaseArtwork(
      "book/a", "spine", fingerprint, file
    )).rejects.toThrow("64 MiB");

    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("resets only the requested surface", async () => {
    const fetchMock = mockResponse([]);

    await resetShowcaseArtwork(
      "book/a", "spine", fingerprint
    );

    const [path, options] = fetchMock.mock.calls[0];
    const url = new URL(path, "http://localhost");

    expect(url.pathname)
      .toBe("/api/books/book%2Fa/showcase/spine");

    expect(url.searchParams.get("sourceModified"))
      .toBe(fingerprint.sourceModified);

    expect(url.searchParams.get("sourceSize"))
      .toBe(String(fingerprint.sourceSize));

    expect(options.method).toBe("DELETE");

    expect(new Headers(options.headers)
      .get("X-Hermes-CSRF")).toBe("fixture-csrf");
  });

  it("changes texture URLs when revisions change", () => {
    const first = showcaseImageUrl("book/a", artwork);

    const second = showcaseImageUrl("book/a", {
      ...artwork,
      revision: artwork.revision + 1,
    });

    expect(first).not.toBe(second);

    expect(first).toContain(
      "/api/books/book%2Fa/showcase/spine/image?"
    );
  });

  it("builds original upload preview URLs", () => {
    const url = new URL(
      showcaseUploadPreviewUrl(
        "book/a", "spine", fingerprint, "3"
      ),
      "http://localhost"
    );

    expect(url.pathname)
      .toBe("/api/books/book%2Fa/showcase/spine/preview");

    expect(url.searchParams.get("sourceModified"))
      .toBe(fingerprint.sourceModified);

    expect(url.searchParams.get("sourceSize"))
      .toBe(String(fingerprint.sourceSize));

    expect(url.searchParams.get("v")).toBe("3");
  });

  it("preserves stale archive errors", async () => {
    mockResponse({
      error: "Archive changed; reopen artwork editor",
    }, 409);

    await expect(saveShowcaseArtwork(
      "book/a", "spine", {
        ...fingerprint,
        source: "archive",
        sourcePage: 2,
        crop,
      }
    )).rejects.toThrow(
      "Archive changed; reopen artwork editor"
    );
  });

  it("supports cancellation", async () => {
    const fetchMock = mockResponse([]);
    const controller = new AbortController();

    await getShowcaseArtwork(
      "book/a", controller.signal
    );

    controller.abort();

    expect(
      fetchMock.mock.calls[0][1].signal.aborted
    ).toBe(true);
  });

  it("rejects requests after the session ends", async () => {
    const fetchMock = mockResponse([]);
    clearSession();

    await expect(getShowcaseArtwork("book/a"))
      .rejects.toMatchObject({
        name: "AbortError",
      });

    expect(fetchMock).not.toHaveBeenCalled();
  });
});