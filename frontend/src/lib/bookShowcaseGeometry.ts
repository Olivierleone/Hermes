export type BookBinding = "hardcover" | "paperback";

export type BookGeometry = {
  width: number;
  height: number;
  depth: number;
  pageDepth: number;
  boardThickness: number;
  overhang: number;
  estimated: boolean;
};

export function clamp(
  value: number,
  minimum: number,
  maximum: number
): number {
  return Math.min(maximum, Math.max(minimum, value));
}

/**
 * Presentation dimensions, not measured physical dimensions.
 * Archive page count is used as an approximate thickness proxy.
 */
export function getBookGeometry(
  pageCount: number,
  binding: BookBinding = "hardcover",
  aspectRatio = 2 / 3,
  spineAspectRatio?: number
): BookGeometry {
  const validCount =
    Number.isSafeInteger(pageCount) && pageCount > 0;

  const pages = validCount ? pageCount : 120;

  const ratio = Number.isFinite(aspectRatio) &&
    aspectRatio > 0
      ? clamp(aspectRatio, 0.45, 1.5)
      : 2 / 3;

  const height = 300;
  const width = Math.round(height * ratio);

  const boardThickness =
    binding === "hardcover" ? 3 : 0.8;

  const overhang =
    binding === "hardcover" ? 3 : 0.5;

  const validSpine =
    typeof spineAspectRatio === "number" &&
    Number.isFinite(spineAspectRatio) &&
    spineAspectRatio >= 0.005 &&
    spineAspectRatio <= 0.6;

  const pageDepth = validSpine
    ? clamp(
        height * spineAspectRatio - boardThickness * 2,
        1.5,
        180
      )
    : clamp(pages * 0.065, 1.5, 86);

  return {
    width,
    height,
    depth: pageDepth + boardThickness * 2,
    pageDepth,
    boardThickness,
    overhang,
    estimated: true,
  };
}

export const DEFAULT_SHOWCASE_VIEW = {
  x: -8,
  y: -28,
  zoom: 1,
};

export function normalizeRotation(value: number): number {
  if (!Number.isFinite(value)) return 0;
  return ((value % 360) + 540) % 360 - 180;
}

export function limitTilt(value: number): number {
  return Number.isFinite(value)
    ? normalizeRotation(value)
    : DEFAULT_SHOWCASE_VIEW.x;
}

export function limitZoom(value: number): number {
  return Number.isFinite(value)
    ? clamp(value, 0.55, 1.65)
    : DEFAULT_SHOWCASE_VIEW.zoom;
}

/**
 * Conservative camera framing based on the book's bounding sphere.
 * Keeps every rotation inside the stage at the default zoom.
 */
export function getShowcaseFit(
  geometry: Pick<BookGeometry, "width" | "height" | "depth">,
  stageWidth: number,
  stageHeight: number
): number {
  const dimensions = [
    geometry.width,
    geometry.height,
    geometry.depth,
    stageWidth,
    stageHeight,
  ];

  if (dimensions.some(value =>
    !Number.isFinite(value) || value <= 0
  )) {
    return 1;
  }

  const diameter = Math.hypot(
    geometry.width,
    geometry.height,
    geometry.depth
  );

  const available = Math.min(stageWidth, stageHeight) * 0.78;

  return Math.min(1.25, available / diameter);
}

export function nearestRotation(
  current: number,
  target: number
): number {
  if (!Number.isFinite(current)) {
    return normalizeRotation(target);
  }

  if (!Number.isFinite(target)) return current;

  return current + normalizeRotation(target - current);
}

export function matchesShowcasePreset(
  view: { x: number; y: number },
  x: number,
  y: number
): boolean {
  return Math.abs(normalizeRotation(view.x - x)) < 0.5 &&
    Math.abs(normalizeRotation(view.y - y)) < 0.5;
}

export function getPinchZoom(
  initialZoom: number,
  initialDistance: number,
  currentDistance: number
): number {
  if (
    !Number.isFinite(initialDistance) ||
    !Number.isFinite(currentDistance) ||
    initialDistance < 1 ||
    currentDistance <= 0
  ) {
    return limitZoom(initialZoom);
  }

  return limitZoom(
    initialZoom * currentDistance / initialDistance
  );
}