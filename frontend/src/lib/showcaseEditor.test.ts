import { describe, expect, it } from "vitest";

import {
  constrainShowcaseCrop,
  minimumCropDimension,
  moveShowcaseCrop,
  isShowcaseDraftDirty,
  type ShowcaseDraft,
} from "./showcaseEditor";

const full = {
  x: 0,
  y: 0,
  width: 1,
  height: 1,
};

const baseline: ShowcaseDraft = {
  source: "archive",
  sourcePage: 1,
  crop: full,
};

describe("Showcase editor precision", () => {
  it("preserves crops narrower than one percent", () => {
    const crop = {
      x: 0.49,
      y: 0,
      width: 0.005,
      height: 1,
    };

    expect(
      constrainShowcaseCrop(crop, 4000, 2000)
    ).toEqual(crop);
  });

  it("enforces a one pixel minimum width", () => {
    const crop = constrainShowcaseCrop(
      { ...full, width: 0 },
      4000, 2000
    );

    expect(crop.width).toBe(1 / 4000);
  });

  it("enforces a one pixel minimum height", () => {
    const crop = constrainShowcaseCrop(
      { ...full, height: 0 },
      4000, 2000
    );

    expect(crop.height).toBe(1 / 2000);
  });

  it("keeps the crop within image boundaries", () => {
    const crop = constrainShowcaseCrop({
      x: 0.9,
      y: -0.2,
      width: 0.3,
      height: 0.5,
    }, 4000, 2000);

    expect(crop.x).toBeCloseTo(0.7);
    expect(crop.y).toBe(0);
  });

  it("moves narrow crops without widening them", () => {
    const crop = moveShowcaseCrop({
      x: 0.4,
      y: 0,
      width: 0.005,
      height: 1,
    }, 0.1, 0, 4000, 2000);

    expect(crop.x).toBeCloseTo(0.5);
    expect(crop.width).toBe(0.005);
  });

  it("handles invalid image dimensions", () => {
    for (const pixels of [0, -1, NaN, Infinity]) {
      expect(minimumCropDimension(pixels)).toBe(0.01);
    }
  });

  it("handles nonfinite crop values", () => {
    const crop = constrainShowcaseCrop({
      x: NaN,
      y: Infinity,
      width: NaN,
      height: -Infinity,
    }, 4000, 2000);

    expect(crop).toEqual({
      x: 0,
      y: 0,
      width: 1 / 4000,
      height: 1 / 2000,
    });
  });
});

describe("Showcase editor dirty state", () => {
  it("recognizes an unchanged draft", () => {
    expect(
      isShowcaseDraftDirty(baseline, baseline)
    ).toBe(false);
  });

  it("detects archive page changes", () => {
    expect(isShowcaseDraftDirty({
      ...baseline,
      sourcePage: 2,
    }, baseline)).toBe(true);
  });

  it("detects source changes", () => {
    expect(isShowcaseDraftDirty({
      ...baseline,
      source: "upload",
    }, baseline)).toBe(true);
  });

  it("detects crop changes", () => {
    expect(isShowcaseDraftDirty({
      ...baseline,
      crop: { ...full, width: 0.999 },
    }, baseline)).toBe(true);
  });

  it("ignores insignificant floating point differences", () => {
    expect(isShowcaseDraftDirty({
      ...baseline,
      crop: { ...full, width: 1 - 1e-12 },
    }, baseline)).toBe(false);
  });

  it("ignores archive page state for uploaded images", () => {
    const upload: ShowcaseDraft = {
      ...baseline,
      source: "upload",
    };

    expect(isShowcaseDraftDirty({
      ...upload,
      sourcePage: 20,
    }, upload)).toBe(false);
  });

  it("recognizes restored crop values", () => {
    expect(isShowcaseDraftDirty({
      ...baseline,
      crop: { ...full },
    }, baseline)).toBe(false);
  });
});