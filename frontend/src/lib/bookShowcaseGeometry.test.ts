import { describe, expect, it } from "vitest";

import {
  getBookGeometry,
  normalizeRotation,
  limitTilt,
  limitZoom,
} from "./bookShowcaseGeometry";

describe("Book showcase geometry", () => {
  it("increases thickness with page count", () => {
    const comic = getBookGeometry(32);
    const volume = getBookGeometry(200);
    const omnibus = getBookGeometry(900);

    expect(comic.depth).toBeLessThan(volume.depth);
    expect(volume.depth).toBeLessThan(omnibus.depth);
  });

  it("supports separate hardcover boards", () => {
    const book = getBookGeometry(900, "hardcover");

    expect(book.boardThickness).toBe(3);
    expect(book.overhang).toBe(3);

    expect(book.depth).toBe(
      book.pageDepth + book.boardThickness * 2
    );
  });

  it("supports thinner paperback covers", () => {
    const hardcover = getBookGeometry(200, "hardcover");
    const paperback = getBookGeometry(200, "paperback");

    expect(paperback.depth).toBeLessThan(hardcover.depth);
    expect(paperback.overhang).toBeLessThan(hardcover.overhang);
    expect(paperback.pageDepth).toBe(hardcover.pageDepth);
  });

  it("handles unknown and invalid page counts", () => {
    for (const pages of [0, -1, NaN, Infinity, 1.5]) {
      expect(getBookGeometry(pages)).toEqual(
        getBookGeometry(120)
      );
    }
  });

  it("bounds exceptionally large books", () => {
    expect(getBookGeometry(100000).pageDepth).toBe(86);
  });

  it("supports original cover proportions", () => {
    expect(getBookGeometry(100, "hardcover", 0.8).width)
      .toBe(240);
  });

  it("handles invalid cover proportions", () => {
    expect(getBookGeometry(100, "hardcover", NaN).width)
      .toBe(200);
  });

  it("marks dimensions as estimates", () => {
    expect(getBookGeometry(900).estimated).toBe(true);
  });

  it("normalizes full rotations", () => {
    expect(normalizeRotation(390)).toBe(30);
    expect(normalizeRotation(-390)).toBe(-30);
    expect(normalizeRotation(360)).toBe(0);
  });

  it("supports full vertical rotation", () => {
    expect(limitTilt(100)).toBe(100);
    expect(limitTilt(-100)).toBe(-100);
    expect(limitTilt(360)).toBe(0);
    expect(limitTilt(390)).toBe(30);
    expect(limitTilt(NaN)).toBe(-8);
  });

  it("uses authentic spine proportions", () => {
    const book = getBookGeometry(
      900, "hardcover", 2 / 3, 0.15
    );

    expect(book.depth).toBeCloseTo(45);
    expect(book.pageDepth).toBeCloseTo(39);
  });

  it("preserves authentic spine width across bindings", () => {
    const hardcover = getBookGeometry(
      900, "hardcover", 2 / 3, 0.2
    );

    const paperback = getBookGeometry(
      900, "paperback", 2 / 3, 0.2
    );

    expect(hardcover.depth).toBeCloseTo(60);
    expect(paperback.depth).toBeCloseTo(60);
  });

  it("rejects implausible spine proportions", () => {
    const fallback = getBookGeometry(900);

    for (const ratio of [0, -1, NaN, Infinity, 0.9]) {
      expect(
        getBookGeometry(900, "hardcover", 2 / 3, ratio)
      ).toEqual(fallback);
    }
  });

  it("preserves a minimum paper block", () => {
    const book = getBookGeometry(
      32, "hardcover", 2 / 3, 0.005
    );

    expect(book.pageDepth).toBe(1.5);
  });

  it("supports thick authentic omnibus spines", () => {
    const book = getBookGeometry(
      1500, "hardcover", 2 / 3, 0.5
    );

    expect(book.depth).toBeCloseTo(150);
    expect(book.estimated).toBe(true);
  });

  it("bounds zoom", () => {
    expect(limitZoom(10)).toBe(1.65);
    expect(limitZoom(0)).toBe(0.55);
    expect(limitZoom(NaN)).toBe(1);
  });
});