import { describe, expect, it } from "vitest";
import { loginMosaicLayout } from "./loginMosaic";

describe("login mosaic viewport coverage", () => {
  it.each([[390, 844], [844, 390], [1440, 900], [1920, 1080], [3440, 1440], [5120, 1440], [768, 1366]])(
    "overscans every corner throughout animation at %i × %i", (width, height) => {
      const wall = loginMosaicLayout(width, height);
      const angle = 22 * Math.PI / 180;
      for (const x of [-width / 2, width / 2]) {
        for (const y of [-height / 2, height / 2]) {
          const localX = x * Math.cos(angle) - y * Math.sin(angle);
          const localY = x * Math.sin(angle) + y * Math.cos(angle);
          expect(Math.abs(localX) + wall.coverWidth + 14).toBeLessThanOrEqual(wall.width / 2);
          expect(Math.abs(localY) + wall.coverWidth * 22 / 15 + 14).toBeLessThanOrEqual(wall.height / 2);
          // Two identical cycles move by exactly one cycle, in either direction.
          for (const phase of [0, .25, .5, .75, 1]) {
            for (const progress of [phase, 1 - phase]) {
              const top = -wall.height / 2 - progress * wall.height;
              const bottom = top + 2 * wall.height;
              expect(localY).toBeGreaterThan(top);
              expect(localY).toBeLessThan(bottom);
            }
          }
        }
      }
    },
  );
  it("preserves compact responsive cover sizes", () => {
    expect(loginMosaicLayout(390, 844).coverWidth).toBe(100);
    expect(loginMosaicLayout(1440, 900).coverWidth).toBeCloseTo(158.4);
    expect(loginMosaicLayout(3440, 1440).coverWidth).toBe(180);
  });
});
