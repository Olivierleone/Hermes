/** A point in unscaled chronology canvas coordinates. */
export type RoutePoint = {
  x: number;
  y: number;
};

/** A measured obstacle or comic card. */
export type RouteRect = {
  left: number;
  right: number;
  top: number;
  bottom: number;
};

/** Available attachment directions for a comic card. */
type Port = {
  edge: RoutePoint;
  outside: RoutePoint;
};

const CLEARANCE = 4;
const PORT_GAP = 8;
const MAX_CORRIDORS = 24;

/** Returns four possible attachment points around a card. */
function ports(rect: RouteRect): Port[] {
  const x = (rect.left + rect.right) / 2;
  const y = (rect.top + rect.bottom) / 2;

  return [
    {
      edge: { x: rect.left, y },
      outside: { x: rect.left - PORT_GAP, y },
    },
    {
      edge: { x: rect.right, y },
      outside: { x: rect.right + PORT_GAP, y },
    },
    {
      edge: { x, y: rect.top },
      outside: { x, y: rect.top - PORT_GAP },
    },
    {
      edge: { x, y: rect.bottom },
      outside: { x, y: rect.bottom + PORT_GAP },
    },
  ];
}

/** Expands an obstacle to keep connectors away from its edges. */
function padded(rect: RouteRect): RouteRect {
  return {
    left: rect.left - CLEARANCE,
    right: rect.right + CLEARANCE,
    top: rect.top - CLEARANCE,
    bottom: rect.bottom + CLEARANCE,
  };
}

/** Tests an orthogonal segment against an obstacle interior. */
export function segmentHitsRect(
  a: RoutePoint,
  b: RoutePoint,
  rect: RouteRect,
): boolean {
  if (a.x === b.x) {
    return (
      a.x > rect.left &&
      a.x < rect.right &&
      Math.max(a.y, b.y) > rect.top &&
      Math.min(a.y, b.y) < rect.bottom
    );
  }

  if (a.y === b.y) {
    return (
      a.y > rect.top &&
      a.y < rect.bottom &&
      Math.max(a.x, b.x) > rect.left &&
      Math.min(a.x, b.x) < rect.right
    );
  }

  return true;
}

/** Removes duplicate points and redundant straight-line vertices. */
function simplify(points: RoutePoint[]): RoutePoint[] {
  const result: RoutePoint[] = [];

  for (const point of points) {
    const last = result[result.length - 1];

    if (last && last.x === point.x && last.y === point.y) {
      continue;
    }

    const previous = result[result.length - 2];

    if (
      previous && last &&
      (
        (
          previous.x === last.x &&
          last.x === point.x &&
          (last.y - previous.y) *
            (point.y - last.y) >= 0
        ) ||
        (
          previous.y === last.y &&
          last.y === point.y &&
          (last.x - previous.x) *
            (point.x - last.x) >= 0
        )
      )
    ) {
      result.pop();
    }

    result.push(point);
  }

  return result;
}

/** Measures path length with a penalty for excessive turns. */
function cost(points: RoutePoint[]): number {
  let length = 0;

  for (let i = 1; i < points.length; i++) {
    length +=
      Math.abs(points[i].x - points[i - 1].x) +
      Math.abs(points[i].y - points[i - 1].y);
  }

  return length + Math.max(0, points.length - 2) * 18;
}

/** Limits candidate corridors to nearby obstacle boundaries. */
function corridors(
  values: number[],
  center: number,
): number[] {
  return [...new Set(values)]
    .sort((a, b) =>
      Math.abs(a - center) - Math.abs(b - center),
    )
    .slice(0, MAX_CORRIDORS);
}

/**
 * Finds a short orthogonal connection between two measured cards.
 *
 * Candidate routes are bounded. A blocked connection is omitted
 * rather than drawn through an unrelated card or heading.
 */
export function routeChronologyConnection(
  from: RouteRect,
  to: RouteRect,
  obstacles: readonly RouteRect[],
  width: number,
  height: number,
): RoutePoint[] | null {
  if (from === to || width <= 0 || height <= 0) {
    return null;
  }

  const blockers = obstacles
    .filter(rect => rect !== from && rect !== to)
    .map(padded);

  const fromBlock = padded(from);
  const toBlock = padded(to);
  const all = [...blockers, fromBlock, toBlock];

  let best: RoutePoint[] | null = null;
  let bestCost = Infinity;

  for (const start of ports(from)) {
    for (const end of ports(to)) {
      const a = start.outside;
      const b = end.outside;

      if (
        [...blockers, toBlock].some(rect =>
          segmentHitsRect(start.edge, a, rect),
        ) ||
        [...blockers, fromBlock].some(rect =>
          segmentHitsRect(b, end.edge, rect),
        )
      ) continue;

      const centerX = (a.x + b.x) / 2;
      const centerY = (a.y + b.y) / 2;

      const lowerBound =
        Math.abs(a.x - b.x) +
        Math.abs(a.y - b.y) +
        PORT_GAP * 2;

      if (lowerBound >= bestCost) continue;

      /** Accepts a candidate only when every segment is clear. */
      function consider(middle: RoutePoint[]) {
        const points = [
          start.edge,
          ...middle,
          end.edge,
        ];

        if (points.some(point =>
          point.x < 0 || point.x > width ||
          point.y < 0 || point.y > height
        )) return;

        const simplified = simplify(points);
        const score = cost(simplified);

        if (score >= bestCost) return;

        for (let i = 1; i < middle.length; i++) {
          if (all.some(rect =>
            segmentHitsRect(
              middle[i - 1],
              middle[i],
              rect,
            ),
          )) return;
        }

        best = simplified;
        bestCost = score;
      }

      // Direct and single-turn paths.

      if (a.x === b.x || a.y === b.y) {
        consider([a, b]);
      }

      consider([a, { x: b.x, y: a.y }, b]);
      consider([a, { x: a.x, y: b.y }, b]);

      // Two-turn paths using nearby clear corridors.

      const xs = corridors([
        centerX,
        8,
        width - 8,
        ...all.flatMap(rect => [
          rect.left - 1,
          rect.right + 1,
        ]),
      ], centerX);

      const ys = corridors([
        centerY,
        8,
        height - 8,
        ...all.flatMap(rect => [
          rect.top - 1,
          rect.bottom + 1,
        ]),
      ], centerY);

      for (const x of xs) {
        consider([
          a,
          { x, y: a.y },
          { x, y: b.y },
          b,
        ]);
      }

      for (const y of ys) {
        consider([
          a,
          { x: a.x, y },
          { x: b.x, y },
          b,
        ]);
      }
    }
  }

  return best;
}

/** Converts verified orthogonal vertices into an SVG path. */
export function chronologyRoutePath(
  points: readonly RoutePoint[],
): string {
  return points.map((point, index) =>
    `${index === 0 ? "M" : "L"} ${point.x} ${point.y}`,
  ).join(" ");
}