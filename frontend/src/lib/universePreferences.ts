import { preferenceStorage } from "./authSession";
const PREFIX = "hermes.universe.";

/** Reads a preference safely when browser storage is available. */
export function readUniversePreference(
  key: string,
  fallback = "",
): string {
  try {
    return preferenceStorage.getItem(PREFIX + key) ?? fallback;
  } catch {
    return fallback;
  }
}

/** Saves a preference without interrupting navigation. */
export function writeUniversePreference(
  key: string,
  value: string,
): void {
  try {
    preferenceStorage.setItem(PREFIX + key, value);
  } catch {
    // Navigation remains functional without persistent storage.
  }
}

/** Restores a validated orientation shared by all realities. */
export function readTimelineOrientation(): "horizontal" | "vertical" {
  return readUniversePreference("orientation") === "vertical"
    ? "vertical"
    : "horizontal";
}

/** Restores the last selected timeline browsing mode. */
export function readChronologyMode():
  "chronology" | "sequence" | "collection" {
  const value = readUniversePreference("mode");

  if (value === "sequence" || value === "collection") {
    return value;
  }

  return "chronology";
}

/** Restorable viewport coordinates for a fictional continuity. */
export type TimelineViewport = {
  zoom: number;
  left: number;
  top: number;
};

/** Restores bounded viewport preferences from local storage. */
export function readTimelineViewport(
  continuityId: string,
  orientation: string,
): TimelineViewport {
  const fallback = { zoom: 100, left: 0, top: 0 };

  try {
    const value = JSON.parse(
      readUniversePreference(
        `viewport.${continuityId}.${orientation}`,
        "{}",
      ),
    );

    if (!value || typeof value !== "object") {
      return fallback;
    }

    return {
      zoom: Number.isFinite(value.zoom)
        ? Math.max(25, Math.min(200, value.zoom))
        : 100,
      left: Number.isFinite(value.left)
        ? Math.max(0, value.left)
        : 0,
      top: Number.isFinite(value.top)
        ? Math.max(0, value.top)
        : 0,
    };
  } catch {
    return fallback;
  }
}

/** Saves the latest graph viewport without storing comic data. */
export function writeTimelineViewport(
  continuityId: string,
  orientation: string,
  value: TimelineViewport,
): void {
  writeUniversePreference(
    `viewport.${continuityId}.${orientation}`,
    JSON.stringify(value),
  );
}