import { describe, expect, it } from "vitest";

import {
  extractShowcasePalette,
  DEFAULT_SHOWCASE_PALETTE,
} from "./showcasePalette";

describe("Showcase cover palette", () => {
  it("extracts a red binding colour", () => {
    const palette = extractShowcasePalette([
      190, 20, 30, 255,
      190, 20, 30, 255,
    ]);

    expect(palette.primary).toBe("#be141e");
  });

  it("extracts a blue binding colour", () => {
    const palette = extractShowcasePalette([
      20, 60, 180, 255,
    ]);

    expect(palette.primary).toBe("#143cb4");
  });

  it("ignores transparent pixels", () => {
    expect(extractShowcasePalette([
      255, 0, 0, 0,
    ])).toEqual(DEFAULT_SHOWCASE_PALETTE);
  });

  it("ignores white background pixels", () => {
    expect(extractShowcasePalette([
      255, 255, 255, 255,
      255, 255, 255, 255,
      180, 20, 30, 255,
    ]).primary).toBe("#b4141e");
  });

  it("uses white text on dark colours", () => {
    expect(extractShowcasePalette([
      20, 30, 40, 255,
    ]).text).toBe("#ffffff");
  });

  it("uses black text on light colours", () => {
    expect(extractShowcasePalette([
      230, 210, 170, 255,
    ]).text).toBe("#000000");
  });

  it("handles empty image data", () => {
    expect(extractShowcasePalette([]))
      .toEqual(DEFAULT_SHOWCASE_PALETTE);
  });

  it("generates distinct shading colours", () => {
    const palette = extractShowcasePalette([
      190, 20, 30, 255,
    ]);

    expect(palette.dark).not.toBe(palette.primary);
    expect(palette.highlight).not.toBe(palette.primary);
  });
});