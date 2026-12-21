import {
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import {
  startSession,
  clearSession,
} from "./authSession";

import {
  loadShowcaseImage,
} from "./showcaseImageLoader";

const path = "/api/books/fixture/showcase/spine/image";

beforeEach(() => {
  startSession(
    {
      id: "fixture",
      username: "fixture",
      role: "reader",
    },
    "fixture-csrf",
    {}
  );
});

afterEach(() => {
  clearSession();
  vi.unstubAllGlobals();
});

function mockImage(
  data = "fixture-image",
  type = "image/jpeg",
  status = 200,
  length?: number
) {
  const headers = new Headers({
    "Content-Type": type,
  });

  if (length !== undefined) {
    headers.set("Content-Length", String(length));
  }

  const fetchMock = vi.fn().mockResolvedValue(
    new Response(data, { status, headers })
  );

  vi.stubGlobal("fetch", fetchMock);

  return fetchMock;
}

function signal() {
  return new AbortController().signal;
}

describe("Authenticated showcase images", () => {
  it("loads authenticated artwork without caching", async () => {
    const fetchMock = mockImage();

    const blob = await loadShowcaseImage(path, signal());

    expect(blob.type).toBe("image/jpeg");
    expect(await blob.text()).toBe("fixture-image");

    expect(fetchMock).toHaveBeenCalledWith(
      path,
      expect.objectContaining({ cache: "no-store" })
    );

    expect(new Headers(fetchMock.mock.calls[0][1].headers)
      .get("X-Hermes-Account")).toBe("fixture");
  });

  it("supports original PNG previews", async () => {
    mockImage("original", "image/png");

    const blob = await loadShowcaseImage(path, signal());

    expect(blob.type).toBe("image/png");
    expect(await blob.text()).toBe("original");
  });

  it("rejects missing artwork", async () => {
    mockImage("", "image/jpeg", 404);

    await expect(loadShowcaseImage(path, signal()))
      .rejects.toThrow("404");
  });

  it("rejects HTML responses", async () => {
    mockImage("<html></html>", "text/html");

    await expect(loadShowcaseImage(path, signal()))
      .rejects.toThrow("Unsupported");
  });

  it("rejects SVG responses", async () => {
    mockImage("<svg/>", "image/svg+xml");

    await expect(loadShowcaseImage(path, signal()))
      .rejects.toThrow("Unsupported");
  });

  it("rejects oversized declared content", async () => {
    mockImage("small", "image/jpeg", 200, 100);

    await expect(loadShowcaseImage(path, signal(), 10))
      .rejects.toThrow("size limit");
  });

  it("enforces the actual streamed byte limit", async () => {
    mockImage("oversized-image", "image/jpeg", 200, 1);

    await expect(loadShowcaseImage(path, signal(), 5))
      .rejects.toThrow("size limit");
  });

  it("rejects empty images", async () => {
    mockImage("");

    await expect(loadShowcaseImage(path, signal()))
      .rejects.toThrow("empty");
  });

  it("rejects external image paths", async () => {
    const fetchMock = mockImage();

    await expect(loadShowcaseImage(
      "https://example.com/image.jpg", signal()
    )).rejects.toThrow("Invalid");

    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("honours cancellation before fetching", async () => {
    const fetchMock = mockImage();
    const controller = new AbortController();

    controller.abort();

    await expect(loadShowcaseImage(
      path, controller.signal
    )).rejects.toMatchObject({ name: "AbortError" });

    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("rejects images after account changes", async () => {
    vi.stubGlobal("fetch", vi.fn().mockImplementation(
      async () => {
        clearSession();

        return new Response("old-account-image", {
          headers: { "Content-Type": "image/jpeg" },
        });
      }
    ));

    await expect(loadShowcaseImage(path, signal()))
      .rejects.toMatchObject({ name: "AbortError" });
  });
});