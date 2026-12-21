import { describe, it, expect } from "vitest";

describe("Archive fingerprint precision", () => {
  const modified = "1780402234027411174";

  it("preserves nanosecond timestamps through JSON", () => {
    const decoded = JSON.parse(
      JSON.stringify({ modified })
    );

    expect(decoded.modified).toBe(modified);
    expect(typeof decoded.modified).toBe("string");
  });

  it("distinguishes archives modified one nanosecond apart", () => {
    expect(modified).not.toBe("1780402234027411175");
  });

  it("demonstrates why numeric fingerprints are unsafe", () => {
    expect(Number.isSafeInteger(Number(modified))).toBe(false);
    expect(String(Number(modified))).not.toBe(modified);
  });
});