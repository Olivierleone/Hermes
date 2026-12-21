import { describe, expect, it } from "vitest";
import {
  nearestRotation,
  matchesShowcasePreset,
  getPinchZoom,
} from "./bookShowcaseGeometry";

describe("showcase camera interaction", () => {
  it("takes the shortest route across positive rotation", () => {
    expect(nearestRotation(170, -170)).toBe(190);
  });

  it("takes the shortest route across negative rotation", () => {
    expect(nearestRotation(-170, 170)).toBe(-190);
  });

  it("preserves accumulated rotations", () => {
    expect(nearestRotation(720, 90)).toBe(810);
  });

  it("handles invalid rotation values", () => {
    expect(nearestRotation(NaN, 90)).toBe(90);
    expect(nearestRotation(90, NaN)).toBe(90);
  });

  it("recognizes equivalent camera angles", () => {
    expect(matchesShowcasePreset(
      { x: 360, y: -180 }, 0, 180
    )).toBe(true);
  });

  it("rejects a different camera angle", () => {
    expect(matchesShowcasePreset(
      { x: 10, y: 90 }, 0, 90
    )).toBe(false);
  });

  it("supports small preset tolerances", () => {
    expect(matchesShowcasePreset(
      { x: 0.1, y: 90.1 }, 0, 90
    )).toBe(true);
  });

  it("zooms in when fingers move apart", () => {
    expect(getPinchZoom(1, 100, 150)).toBe(1.5);
  });

  it("zooms out when fingers move together", () => {
    expect(getPinchZoom(1, 100, 75)).toBe(0.75);
  });

  it("enforces zoom limits", () => {
    expect(getPinchZoom(1, 100, 500)).toBe(1.65);
    expect(getPinchZoom(1, 100, 10)).toBe(0.55);
  });

  it("handles invalid pinch distances", () => {
    expect(getPinchZoom(1, 0, 100)).toBe(1);
    expect(getPinchZoom(1, 100, NaN)).toBe(1);
    expect(getPinchZoom(1, 100, 0)).toBe(1);
  });

  it("supports incremental pinch movements", () => {
    const first = getPinchZoom(1, 100, 120);
    const second = getPinchZoom(first, 120, 150);

    expect(second).toBeCloseTo(1.5);
  });
});