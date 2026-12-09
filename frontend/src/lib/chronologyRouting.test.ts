import { describe, expect, it } from "vitest";

import {
  chronologyRoutePath,
  routeChronologyConnection,
  segmentHitsRect,
  type RouteRect,
  type RoutePoint,
} from "./chronologyRouting";

/** Creates a synthetic card rectangle. */
function rect(
  x: number,
  y: number,
  width = 80,
  height = 80,
): RouteRect {
  return {
    left: x,
    right: x + width,
    top: y,
    bottom: y + height,
  };
}

/** Checks every route segment against an unrelated obstacle. */
function avoids(
  points: RoutePoint[],
  obstacle: RouteRect,
): boolean {
  return points.slice(1).every((point, index) =>
    !segmentHitsRect(points[index], point, obstacle),
  );
}

describe("obstacle-aware chronology routing", () => {
  it("connects horizontal cards directly", () => {
    const a = rect(20, 100);
    const b = rect(240, 100);

    expect(
      routeChronologyConnection(a, b, [a, b], 500, 500),
    ).toEqual([
      { x: 100, y: 140 },
      { x: 240, y: 140 },
    ]);
  });

  it("connects vertical cards directly", () => {
    const a = rect(100, 20);
    const b = rect(100, 240);

    expect(
      routeChronologyConnection(a, b, [a, b], 500, 500),
    ).toEqual([
      { x: 140, y: 100 },
      { x: 140, y: 240 },
    ]);
  });

  it("routes around an intervening comic", () => {
    const a = rect(20, 100);
    const b = rect(340, 100);
    const blocker = rect(170, 75, 90, 130);

    const route = routeChronologyConnection(
      a, b, [a, b, blocker], 500, 500,
    );

    expect(route).not.toBeNull();
    expect(avoids(route!, blocker)).toBe(true);
  });

  it("routes around a wide reality heading", () => {
    const a = rect(180, 20);
    const b = rect(180, 320);
    const heading = rect(80, 160, 300, 50);

    const route = routeChronologyConnection(
      a, b, [a, b, heading], 500, 500,
    );

    expect(route).not.toBeNull();
    expect(avoids(route!, heading)).toBe(true);
  });

  it("supports connections in either direction", () => {
    const a = rect(340, 100);
    const b = rect(20, 100);

    expect(
      routeChronologyConnection(a, b, [a, b], 500, 500),
    ).toEqual([
      { x: 340, y: 140 },
      { x: 100, y: 140 },
    ]);
  });

  it("does not route through a completely blocked canvas", () => {
    const a = rect(20, 100);
    const b = rect(340, 100);
    const wall = rect(180, 0, 80, 500);

    expect(
      routeChronologyConnection(
        a, b, [a, b, wall], 500, 500,
      ),
    ).toBeNull();
  });

  it("rejects self connections", () => {
    const a = rect(20, 100);

    expect(
      routeChronologyConnection(a, a, [a], 500, 500),
    ).toBeNull();
  });

  it("serializes orthogonal vertices without curves", () => {
    expect(chronologyRoutePath([
      { x: 10, y: 20 },
      { x: 30, y: 20 },
      { x: 30, y: 40 },
    ])).toBe("M 10 20 L 30 20 L 30 40");
  });

  it("produces deterministic paths", () => {
    const a = rect(20, 100);
    const b = rect(340, 100);
    const blocker = rect(170, 100);

    const args = [a, b, blocker];

    expect(
      routeChronologyConnection(a, b, args, 500, 500),
    ).toEqual(
      routeChronologyConnection(a, b, args, 500, 500),
    );
  });
});