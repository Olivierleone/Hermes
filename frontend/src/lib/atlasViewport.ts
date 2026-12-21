export type AtlasPoint = {
  x: number;
  y: number;
};

export type AtlasViewport = {
  zoom: number;
  pan: AtlasPoint;
};

export const ATLAS_WIDTH = 1700;
export const ATLAS_HEIGHT = 1200;

export const ATLAS_CENTER: AtlasPoint = {
  x: ATLAS_WIDTH / 2,
  y: ATLAS_HEIGHT / 2,
};

export const ATLAS_MIN_ZOOM = 0.5;
export const ATLAS_MAX_ZOOM = 2.5;

function finite(value: number, fallback: number): number {
  return Number.isFinite(value) ? value : fallback;
}

function clamp(
  value: number,
  min: number,
  max: number,
): number {
  return Math.max(min, Math.min(max, value));
}

export function clampAtlasZoom(zoom: number): number {
  return clamp(
    finite(zoom, 1),
    ATLAS_MIN_ZOOM,
    ATLAS_MAX_ZOOM,
  );
}

/**
 * Keeps the dimensional nexus inside the visible map.
 * Zoomed-out maps remain centered.
 */
export function clampAtlasPan(
  pan: AtlasPoint,
  zoom: number,
): AtlasPoint {
  const scale = clampAtlasZoom(zoom);

  const maxX = Math.min(
    ATLAS_WIDTH * 0.4,
    ATLAS_CENTER.x * Math.max(0, scale - 1),
  );

  const maxY = Math.min(
    ATLAS_HEIGHT * 0.4,
    ATLAS_CENTER.y * Math.max(0, scale - 1),
  );

  return {
    x: clamp(finite(pan.x, 0), -maxX, maxX) || 0,
    y: clamp(finite(pan.y, 0), -maxY, maxY) || 0,
  };
}

export function normalizeAtlasViewport(
  viewport: AtlasViewport,
): AtlasViewport {
  const zoom = clampAtlasZoom(viewport.zoom);

  return {
    zoom,
    pan: clampAtlasPan(viewport.pan, zoom),
  };
}

/**
 * Converts browser coordinates into SVG viewBox coordinates.
 * Accounts for xMidYMid meet letterboxing.
 */
export function atlasClientPoint(
  client: AtlasPoint,
  bounds: {
    left: number;
    top: number;
    width: number;
    height: number;
  },
): AtlasPoint | null {
  if (
    !Number.isFinite(bounds.width) ||
    !Number.isFinite(bounds.height) ||
    !Number.isFinite(bounds.left) ||
    !Number.isFinite(bounds.top) ||
    !Number.isFinite(client.x) ||
    !Number.isFinite(client.y) ||
    bounds.width <= 0 ||
    bounds.height <= 0
  ) return null;

  const scale = Math.min(
    bounds.width / ATLAS_WIDTH,
    bounds.height / ATLAS_HEIGHT,
  );

  if (!Number.isFinite(scale) || scale <= 0) {
    return null;
  }

  const offsetX =
    (bounds.width - ATLAS_WIDTH * scale) / 2;

  const offsetY =
    (bounds.height - ATLAS_HEIGHT * scale) / 2;

  return {
    x: (client.x - bounds.left - offsetX) / scale,
    y: (client.y - bounds.top - offsetY) / scale,
  };
}

/** Preserves the world point under the zoom anchor when possible. */
export function zoomAtlasAt(
  viewport: AtlasViewport,
  requestedZoom: number,
  anchor: AtlasPoint = ATLAS_CENTER,
): AtlasViewport {
  const previous = normalizeAtlasViewport(viewport);
  const zoom = clampAtlasZoom(requestedZoom);
  const ratio = zoom / previous.zoom;

  const x = finite(anchor.x, ATLAS_CENTER.x);
  const y = finite(anchor.y, ATLAS_CENTER.y);

  return normalizeAtlasViewport({
    zoom,
    pan: {
      x: x - ATLAS_CENTER.x -
        (x - ATLAS_CENTER.x - previous.pan.x) * ratio,
      y: y - ATLAS_CENTER.y -
        (y - ATLAS_CENTER.y - previous.pan.y) * ratio,
    },
  });
}

export function moveAtlas(
  viewport: AtlasViewport,
  delta: AtlasPoint,
): AtlasViewport {
  const previous = normalizeAtlasViewport(viewport);

  return normalizeAtlasViewport({
    zoom: previous.zoom,
    pan: {
      x: previous.pan.x + finite(delta.x, 0),
      y: previous.pan.y + finite(delta.y, 0),
    },
  });
}

export function resetAtlasViewport(): AtlasViewport {
  return {
    zoom: 1,
    pan: { x: 0, y: 0 },
  };
}


/** Applies a two-pointer gesture around its moving midpoint. */
export function pinchAtlas(
  viewport: AtlasViewport,
  previous: readonly [AtlasPoint, AtlasPoint],
  current: readonly [AtlasPoint, AtlasPoint],
): AtlasViewport {
  const points = [...previous, ...current];

  if (points.some(point =>
    !Number.isFinite(point.x) ||
    !Number.isFinite(point.y)
  )) {
    return normalizeAtlasViewport(viewport);
  }

  const oldDistance = Math.hypot(
    previous[1].x - previous[0].x,
    previous[1].y - previous[0].y,
  );

  const newDistance = Math.hypot(
    current[1].x - current[0].x,
    current[1].y - current[0].y,
  );

  if (
    !Number.isFinite(oldDistance) ||
    !Number.isFinite(newDistance) ||
    oldDistance < 1 ||
    newDistance < 1
  ) {
    return normalizeAtlasViewport(viewport);
  }

  const oldCenter = {
    x: (previous[0].x + previous[1].x) / 2,
    y: (previous[0].y + previous[1].y) / 2,
  };

  const newCenter = {
    x: (current[0].x + current[1].x) / 2,
    y: (current[0].y + current[1].y) / 2,
  };

  const normalized = normalizeAtlasViewport(viewport);
  const zoom = clampAtlasZoom(
    normalized.zoom * newDistance / oldDistance,
  );

  const ratio = zoom / normalized.zoom;

  return normalizeAtlasViewport({
    zoom,
    pan: {
      x: newCenter.x - ATLAS_CENTER.x -
        (oldCenter.x - ATLAS_CENTER.x -
          normalized.pan.x) * ratio,
      y: newCenter.y - ATLAS_CENTER.y -
        (oldCenter.y - ATLAS_CENTER.y -
          normalized.pan.y) * ratio,
    },
  });
}