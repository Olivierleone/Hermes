import { describe, expect, it } from "vitest";
import {
  getBookGeometry,
  getShowcaseFit,
} from "./bookShowcaseGeometry";

describe("showcase camera framing", () => {
  const standard = getBookGeometry(300);

  it("fits a standard desktop stage", () => {
    expect(getShowcaseFit(standard, 800, 570))
      .toBeGreaterThan(1);
  });

  it("reduces scale on narrow screens", () => {
    expect(getShowcaseFit(standard, 320, 380))
      .toBeLessThan(1);
  });

  it("fits wide editions", () => {
    const wide = getBookGeometry(300, "hardcover", 1.5);

    expect(getShowcaseFit(wide, 320, 380))
      .toBeLessThan(getShowcaseFit(standard, 320, 380));
  });

  it("accounts for thick spines", () => {
    const thick = getBookGeometry(
      1000, "hardcover", 2 / 3, 0.6
    );

    expect(getShowcaseFit(thick, 320, 380))
      .toBeLessThan(getShowcaseFit(standard, 320, 380));
  });

  it("caps enlargement in large fullscreen stages", () => {
    expect(getShowcaseFit(standard, 4000, 3000))
      .toBe(1.25);
  });

  it("handles an unmeasured stage", () => {
    expect(getShowcaseFit(standard, 0, 0)).toBe(1);
  });

  it("handles invalid dimensions", () => {
    expect(getShowcaseFit(standard, NaN, 380)).toBe(1);
    expect(getShowcaseFit(standard, -1, 380)).toBe(1);
  });

  it("keeps the bounding sphere within the stage", () => {
    const diameter = Math.hypot(
      standard.width,
      standard.height,
      standard.depth
    );

    const fit = getShowcaseFit(standard, 280, 380);

    expect(diameter * fit).toBeLessThanOrEqual(280);
  });
});