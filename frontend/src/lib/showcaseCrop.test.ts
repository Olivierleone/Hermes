import { describe, expect, it } from "vitest";
import {
  suggestWraparound,
  suggestSurfaceCrop,
} from "./showcaseCrop";

describe("showcase wraparound crops", () => {
  it("suggests three independent jacket regions", () => {
    const result = suggestWraparound(1400, 900)!;

    expect(result).not.toBeNull();
    expect(result.back.width).toBeCloseTo(600 / 1400);
    expect(result.spine.width).toBeCloseTo(200 / 1400);
    expect(result.front.x).toBeCloseTo(800 / 1400);
  });

  it("preserves a narrow spine", () => {
    const result = suggestWraparound(1230, 900)!;

    expect(result.spine.width * 1230).toBeCloseTo(30);
    expect(result.spine.height).toBe(1);
  });

  it("supports reversed jacket layouts", () => {
    const result = suggestWraparound(
      1400, 900, 2 / 3, "front-spine-back"
    )!;

    expect(result.front.x).toBe(0);
    expect(result.back.x).toBeCloseTo(800 / 1400);
  });

  it("supports different cover proportions", () => {
    const result = suggestWraparound(1700, 1000, 0.75)!;

    expect(result.front.width * 1700).toBeCloseTo(750);
    expect(result.spine.width * 1700).toBeCloseTo(200);
  });

  it("keeps every crop inside the original image", () => {
    const result = suggestWraparound(1400, 900)!;

    for (const crop of Object.values(result)) {
      expect(crop.x).toBeGreaterThanOrEqual(0);
      expect(crop.width).toBeGreaterThan(0);
      expect(crop.x + crop.width).toBeLessThanOrEqual(1);
      expect(crop.y + crop.height).toBeLessThanOrEqual(1);
    }
  });

  it("does not treat a portrait cover as a jacket", () => {
    expect(suggestWraparound(600, 900)).toBeNull();
  });

  it("does not invent a spine for a two-cover spread", () => {
    expect(suggestWraparound(1200, 900)).toBeNull();
  });

  it("rejects excessively wide images", () => {
    expect(suggestWraparound(4000, 900)).toBeNull();
  });

  it("rejects invalid image dimensions", () => {
    expect(suggestWraparound(0, 900)).toBeNull();
    expect(suggestWraparound(1400, -1)).toBeNull();
    expect(suggestWraparound(NaN, 900)).toBeNull();
    expect(suggestWraparound(1400, Infinity)).toBeNull();
  });

  it("rejects invalid cover proportions", () => {
    expect(suggestWraparound(1400, 900, NaN)).toBeNull();
    expect(suggestWraparound(1400, 900, 0)).toBeNull();
  });

  it("preserves standalone spine artwork", () => {
    expect(suggestSurfaceCrop("spine", 80, 900)).toEqual({
      x: 0, y: 0, width: 1, height: 1,
    });
  });

  it("preserves standalone back artwork", () => {
    expect(suggestSurfaceCrop("back", 600, 900)).toEqual({
      x: 0, y: 0, width: 1, height: 1,
    });
  });

  it("returns the requested jacket surface", () => {
    expect(suggestSurfaceCrop("spine", 1400, 900))
      .toEqual(suggestWraparound(1400, 900)!.spine);
  });
});