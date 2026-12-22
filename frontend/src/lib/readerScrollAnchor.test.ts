import { describe, expect, it } from "vitest";
import {
  relativePagePosition,
  restorePagePosition,
} from "./readerScrollAnchor";

describe("relative reader position", () => {
  it("captures the center of a page", () => {
    expect(relativePagePosition(1500, 1000, 1000)).toBe(0.5);
  });

  it("captures a quarter-page position", () => {
    expect(relativePagePosition(1250, 1000, 1000)).toBe(0.25);
  });

  it("clamps before the page", () => {
    expect(relativePagePosition(500, 1000, 1000)).toBe(0);
  });

  it("clamps beyond the page", () => {
    expect(relativePagePosition(2500, 1000, 1000)).toBe(1);
  });

  it.each([0, -1, NaN, Infinity])(
    "handles invalid dimensions %s",
    size => {
      expect(relativePagePosition(100, 0, size)).toBe(0.5);
    }
  );
});

describe("reader position restoration", () => {
  it("preserves a panel when doubling zoom", () => {
    expect(
      restorePagePosition(2000, 2000, 0.25, 600, 10000)
    ).toBe(2200);
  });

  it("preserves a panel when reducing zoom", () => {
    expect(
      restorePagePosition(1000, 1000, 0.25, 600, 5000)
    ).toBe(950);
  });

  it("clamps at the beginning", () => {
    expect(
      restorePagePosition(0, 1000, 0, 600, 5000)
    ).toBe(0);
  });

  it("clamps at the end", () => {
    expect(
      restorePagePosition(4000, 1000, 1, 600, 5000)
    ).toBe(4400);
  });

  it("handles a page narrower than the viewport", () => {
    expect(
      restorePagePosition(100, 300, 0.5, 500, 500)
    ).toBe(0);
  });

  it("restores horizontal viewing position", () => {
    expect(
      restorePagePosition(0, 2000, 0.75, 500, 2000)
    ).toBe(1250);
  });

  it("clamps invalid fractions", () => {
    expect(
      restorePagePosition(1000, 1000, 2, 600, 5000)
    ).toBe(1700);
  });

  it("rejects non-finite input", () => {
    expect(
      restorePagePosition(0, NaN, 0.5, 600, 5000)
    ).toBe(0);
  });
});
