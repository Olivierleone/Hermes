import { describe, expect, it } from "vitest";

import {
  ATLAS_CENTER,
  atlasClientPoint,
  clampAtlasZoom,
  clampAtlasPan,
  normalizeAtlasViewport,
  zoomAtlasAt,
  moveAtlas,
  resetAtlasViewport,
  pinchAtlas,
} from "./atlasViewport";

describe("Atlas viewport boundaries", () => {
  it.each([
    [-1, 0.5],
    [0.5, 0.5],
    [1, 1],
    [2.5, 2.5],
    [99, 2.5],
    [NaN, 1],
    [Infinity, 1],
  ])("normalizes zoom %s", (input, expected) => {
    expect(clampAtlasZoom(input)).toBe(expected);
  });

  it.each([0.5, 0.75, 1])(
    "centers a fitted map at zoom %s",
    zoom => {
      expect(clampAtlasPan({
        x: 5000,
        y: -5000,
      }, zoom)).toEqual({ x: 0, y: 0 });
    },
  );

  it("allows bounded movement when zoomed in", () => {
    expect(clampAtlasPan({
      x: 9999,
      y: -9999,
    }, 1.5)).toEqual({
      x: 425,
      y: -300,
    });
  });

  it("allows full map exploration at maximum zoom", () => {
    expect(clampAtlasPan({
      x: -9999,
      y: 9999,
    }, 2.5)).toEqual({
      x: -1275,
      y: 900,
    });
  });

  it("rejects invalid coordinates", () => {
    expect(clampAtlasPan({
      x: Infinity,
      y: NaN,
    }, 2)).toEqual({ x: 0, y: 0 });
  });

  it("repairs legacy offscreen saved positions", () => {
    expect(normalizeAtlasViewport({
      zoom: 2,
      pan: { x: 3400, y: -2400 },
    })).toEqual({
      zoom: 2,
      pan: { x: 850, y: -600 },
    });
  });
});

describe("Atlas coordinate conversion", () => {
  it("converts a proportionally scaled SVG", () => {
    expect(atlasClientPoint(
      { x: 435, y: 320 },
      { left: 10, top: 20, width: 850, height: 600 },
    )).toEqual(ATLAS_CENTER);
  });

  it("accounts for horizontal letterboxing", () => {
    expect(atlasClientPoint(
      { x: 75, y: 0 },
      { left: 0, top: 0, width: 1000, height: 600 },
    )).toEqual({ x: 0, y: 0 });
  });

  it("accounts for vertical letterboxing", () => {
    expect(atlasClientPoint(
      { x: 0, y: 100 },
      { left: 0, top: 0, width: 850, height: 800 },
    )).toEqual({ x: 0, y: 0 });
  });

  it("handles mobile viewport scaling", () => {
    expect(atlasClientPoint(
      { x: 170, y: 120 },
      { left: 0, top: 0, width: 340, height: 240 },
    )).toEqual(ATLAS_CENTER);
  });

  it.each([0, -1, NaN, Infinity])(
    "rejects invalid viewport width %s",
    width => {
      expect(atlasClientPoint(
        { x: 0, y: 0 },
        { left: 0, top: 0, width, height: 600 },
      )).toBeNull();
    },
  );
});

describe("Atlas zoom and movement", () => {
  it("preserves the world point beneath the cursor", () => {
    const anchor = { x: 1050, y: 700 };

    const result = zoomAtlasAt(
      resetAtlasViewport(),
      2,
      anchor,
    );

    expect(result).toEqual({
      zoom: 2,
      pan: { x: -200, y: -100 },
    });

    expect(
      ATLAS_CENTER.x + result.pan.x +
      (anchor.x - ATLAS_CENTER.x) * result.zoom,
    ).toBe(anchor.x);

    expect(
      ATLAS_CENTER.y + result.pan.y +
      (anchor.y - ATLAS_CENTER.y) * result.zoom,
    ).toBe(anchor.y);
  });

  it("preserves an existing translated anchor", () => {
    expect(zoomAtlasAt(
      { zoom: 1.5, pan: { x: 100, y: -50 } },
      2.25,
      { x: 950, y: 550 },
    )).toEqual({
      zoom: 2.25,
      pan: { x: 100, y: -50 },
    });
  });

  it("centers zoom when no anchor is supplied", () => {
    expect(zoomAtlasAt(
      resetAtlasViewport(), 2,
    )).toEqual({
      zoom: 2,
      pan: { x: 0, y: 0 },
    });
  });

  it("returns to a centered fitted map", () => {
    expect(zoomAtlasAt(
      { zoom: 2, pan: { x: 300, y: -200 } },
      1,
    )).toEqual(resetAtlasViewport());
  });

  it("does not move beyond the zoom limit", () => {
    const viewport = {
      zoom: 2.5,
      pan: { x: 100, y: -100 },
    };

    expect(zoomAtlasAt(
      viewport, 99, { x: 300, y: 400 },
    )).toEqual(viewport);
  });

  it("moves within safe boundaries", () => {
    expect(moveAtlas(
      { zoom: 2, pan: { x: 100, y: 100 } },
      { x: 50, y: -80 },
    )).toEqual({
      zoom: 2,
      pan: { x: 150, y: 20 },
    });
  });

  it("clamps excessive movement", () => {
    expect(moveAtlas(
      { zoom: 2, pan: { x: 0, y: 0 } },
      { x: 9999, y: -9999 },
    )).toEqual({
      zoom: 2,
      pan: { x: 850, y: -600 },
    });
  });

  it("ignores invalid movement", () => {
    expect(moveAtlas(
      { zoom: 2, pan: { x: 100, y: 50 } },
      { x: NaN, y: Infinity },
    )).toEqual({
      zoom: 2,
      pan: { x: 100, y: 50 },
    });
  });

  it("resets to the original viewport", () => {
    expect(resetAtlasViewport()).toEqual({
      zoom: 1,
      pan: { x: 0, y: 0 },
    });
  });
});


describe("Atlas pinch gestures", () => {
  it("zooms around a stationary midpoint", () => {
    expect(pinchAtlas(
      resetAtlasViewport(),
      [{ x: 750, y: 600 }, { x: 950, y: 600 }],
      [{ x: 650, y: 600 }, { x: 1050, y: 600 }],
    )).toEqual({
      zoom: 2,
      pan: { x: 0, y: 0 },
    });
  });

  it("preserves an off-center pinch anchor", () => {
    expect(pinchAtlas(
      resetAtlasViewport(),
      [{ x: 950, y: 700 }, { x: 1150, y: 700 }],
      [{ x: 850, y: 700 }, { x: 1250, y: 700 }],
    )).toEqual({
      zoom: 2,
      pan: { x: -200, y: -100 },
    });
  });

  it("supports simultaneous translation and zoom", () => {
    expect(pinchAtlas(
      resetAtlasViewport(),
      [{ x: 750, y: 600 }, { x: 950, y: 600 }],
      [{ x: 700, y: 650 }, { x: 1100, y: 650 }],
    )).toEqual({
      zoom: 2,
      pan: { x: 50, y: 50 },
    });
  });

  it("supports two-finger translation", () => {
    expect(pinchAtlas(
      { zoom: 2, pan: { x: 100, y: 50 } },
      [{ x: 750, y: 600 }, { x: 950, y: 600 }],
      [{ x: 800, y: 570 }, { x: 1000, y: 570 }],
    )).toEqual({
      zoom: 2,
      pan: { x: 150, y: 20 },
    });
  });

  it("supports pinching inward", () => {
    expect(pinchAtlas(
      { zoom: 2, pan: { x: 100, y: 50 } },
      [{ x: 650, y: 600 }, { x: 1050, y: 600 }],
      [{ x: 750, y: 600 }, { x: 950, y: 600 }],
    )).toEqual(resetAtlasViewport());
  });

  it("respects maximum zoom", () => {
    expect(pinchAtlas(
      resetAtlasViewport(),
      [{ x: 800, y: 600 }, { x: 900, y: 600 }],
      [{ x: 350, y: 600 }, { x: 1350, y: 600 }],
    ).zoom).toBe(2.5);
  });

  it("respects minimum zoom", () => {
    expect(pinchAtlas(
      resetAtlasViewport(),
      [{ x: 350, y: 600 }, { x: 1350, y: 600 }],
      [{ x: 800, y: 600 }, { x: 900, y: 600 }],
    ).zoom).toBe(0.5);
  });

  it("rejects coincident starting pointers", () => {
    expect(pinchAtlas(
      resetAtlasViewport(),
      [{ x: 850, y: 600 }, { x: 850, y: 600 }],
      [{ x: 750, y: 600 }, { x: 950, y: 600 }],
    )).toEqual(resetAtlasViewport());
  });

  it("rejects coincident ending pointers", () => {
    expect(pinchAtlas(
      resetAtlasViewport(),
      [{ x: 750, y: 600 }, { x: 950, y: 600 }],
      [{ x: 850, y: 600 }, { x: 850, y: 600 }],
    )).toEqual(resetAtlasViewport());
  });

  it("rejects invalid pointer coordinates", () => {
    expect(pinchAtlas(
      resetAtlasViewport(),
      [{ x: NaN, y: 600 }, { x: 950, y: 600 }],
      [{ x: 650, y: 600 }, { x: 1050, y: 600 }],
    )).toEqual(resetAtlasViewport());
  });

  it("keeps translated pinches within safe boundaries", () => {
    expect(pinchAtlas(
      { zoom: 2, pan: { x: 0, y: 0 } },
      [{ x: 750, y: 600 }, { x: 950, y: 600 }],
      [{ x: 9750, y: 9600 }, { x: 9950, y: 9600 }],
    )).toEqual({
      zoom: 2,
      pan: { x: 850, y: 600 },
    });
  });
});

describe("Full planetary map exploration", () => {
  it.each([
    { x: 0, y: 600 },
    { x: 1700, y: 600 },
    { x: 850, y: 0 },
    { x: 850, y: 1200 },
  ])("can reach map edge $x,$y", point => {
    const viewport = zoomAtlasAt(
      resetAtlasViewport(),
      2.5,
      point,
    );

    const screen = {
      x: ATLAS_CENTER.x + viewport.pan.x +
        (point.x - ATLAS_CENTER.x) * viewport.zoom,
      y: ATLAS_CENTER.y + viewport.pan.y +
        (point.y - ATLAS_CENTER.y) * viewport.zoom,
    };

    expect(screen.x).toBeCloseTo(point.x);
    expect(screen.y).toBeCloseTo(point.y);
  });

  it.each([
    { x: 140, y: 600 },
    { x: 1560, y: 600 },
    { x: 850, y: 170 },
    { x: 850, y: 1030 },
  ])("can bring outer planet $x,$y into view", point => {
    const viewport = moveAtlas(
      { zoom: 2.5, pan: { x: 0, y: 0 } },
      {
        x: (ATLAS_CENTER.x - point.x) * 2.5,
        y: (ATLAS_CENTER.y - point.y) * 2.5,
      },
    );

    const x = ATLAS_CENTER.x + viewport.pan.x +
      (point.x - ATLAS_CENTER.x) * viewport.zoom;

    const y = ATLAS_CENTER.y + viewport.pan.y +
      (point.y - ATLAS_CENTER.y) * viewport.zoom;

    expect(x).toBeGreaterThanOrEqual(94);
    expect(x).toBeLessThanOrEqual(1700 - 94);
    expect(y).toBeGreaterThanOrEqual(86);
    expect(y).toBeLessThanOrEqual(1200 - 114);
  });

  it("keeps the map bounds covering the viewport", () => {
    for (const zoom of [1, 1.5, 2, 2.5]) {
      for (const direction of [-1, 1]) {
        const pan = clampAtlasPan({
          x: direction * 99999,
          y: direction * 99999,
        }, zoom);

        const left = 850 + pan.x - 850 * zoom;
        const right = 850 + pan.x + 850 * zoom;
        const top = 600 + pan.y - 600 * zoom;
        const bottom = 600 + pan.y + 600 * zoom;

        expect(left).toBeLessThanOrEqual(0);
        expect(right).toBeGreaterThanOrEqual(1700);
        expect(top).toBeLessThanOrEqual(0);
        expect(bottom).toBeGreaterThanOrEqual(1200);
      }
    }
  });
});
