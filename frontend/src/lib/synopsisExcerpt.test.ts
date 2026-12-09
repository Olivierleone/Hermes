import { describe, expect, it } from "vitest";

import { synopsisExcerpt } from "./synopsisExcerpt";

describe("synopsisExcerpt", () => {
  it("preserves short descriptions", () => {
    expect(synopsisExcerpt("A short story.")).toBe(
      "A short story.",
    );
  });

  it("trims surrounding whitespace", () => {
    expect(synopsisExcerpt("  A story.  ")).toBe(
      "A story.",
    );
  });

  it("keeps long descriptions bounded", () => {
    const text = "A documented comic story. ".repeat(100);
    const result = synopsisExcerpt(text);

    expect(result.length).toBeLessThanOrEqual(600);
    expect(result.endsWith("\u2026")).toBe(true);
  });

  it("preserves a complete word at the exact boundary", () => {
    expect(
      synopsisExcerpt("One two three four five six", 19),
    ).toBe("One two three four\u2026");
  });

  it("avoids retaining incomplete words", () => {
    expect(
      synopsisExcerpt("One two three four five six", 17),
    ).toBe("One two three\u2026");
  });

  it("handles trailing whitespace at the boundary", () => {
    expect(
      synopsisExcerpt("One two three four five six", 20),
    ).toBe("One two three four\u2026");
  });

  it("handles empty descriptions", () => {
    expect(synopsisExcerpt("")).toBe("");
  });

  it("rejects invalid limits", () => {
    expect(synopsisExcerpt("Example", 0)).toBe("");
    expect(synopsisExcerpt("Example", NaN)).toBe("");
  });

  it("handles a one-character limit", () => {
    expect(synopsisExcerpt("Example", 1)).toBe("\u2026");
  });
});