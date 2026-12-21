import {
  readUniversePreference,
  writeUniversePreference,
} from "./universePreferences";

import {
  currentAccount,
  sessionEpoch,
} from "./authSession";

/** Account-scoped multiverse navigation preferences. */
export type AtlasPreferences = {
  search: string;
  page: number;
  selectedId: number | null;
  list: boolean;
  zoom: number;
  pan: {
    x: number;
    y: number;
  };
};

export function defaultAtlasPreferences(): AtlasPreferences {
  return {
    search: "",
    page: 0,
    selectedId: null,
    list: false,
    zoom: 1,
    pan: { x: 0, y: 0 },
  };
}

function supportedFranchise(franchise: string): boolean {
  return franchise === "marvel" || franchise === "dc";
}

function boundedNumber(
  value: unknown,
  fallback: number,
  min: number,
  max: number,
): number {
  return typeof value === "number" && Number.isFinite(value)
    ? Math.max(min, Math.min(max, value))
    : fallback;
}

/** Rejects malformed or unsafe saved navigation values. */
export function normalizeAtlasPreferences(
  input: unknown,
): AtlasPreferences {
  const fallback = defaultAtlasPreferences();

  if (!input || typeof input !== "object" || Array.isArray(input)) {
    return fallback;
  }

  const value = input as Partial<AtlasPreferences>;

  return {
    search: typeof value.search === "string"
      ? Array.from(value.search.trim()).slice(0, 200).join("")
      : "",
    page: typeof value.page === "number" &&
      Number.isSafeInteger(value.page) &&
      value.page >= 0 &&
      value.page <= 100000
        ? value.page
        : 0,
    selectedId: typeof value.selectedId === "number" &&
      Number.isSafeInteger(value.selectedId) &&
      value.selectedId > 0
        ? value.selectedId
        : null,
    list: value.list === true,
    zoom: boundedNumber(value.zoom, 1, 0.5, 2.5),
    pan: {
      x: boundedNumber(value.pan?.x, 0, -3400, 3400),
      y: boundedNumber(value.pan?.y, 0, -2400, 2400),
    },
  };
}

/** Restores the current account's franchise-specific Atlas state. */
export function readAtlasPreferences(
  franchise: string,
): AtlasPreferences {
  if (!currentAccount() || !supportedFranchise(franchise)) {
    return defaultAtlasPreferences();
  }

  try {
    return normalizeAtlasPreferences(
      JSON.parse(
        readUniversePreference(`atlas.v1.${franchise}`, "{}"),
      ),
    );
  } catch {
    return defaultAtlasPreferences();
  }
}

/** Updates navigation without overwriting unrelated Atlas state. */
export function updateAtlasPreferences(
  franchise: string,
  patch: Partial<AtlasPreferences>,
  expectedEpoch: number,
): void {
  if (
    !currentAccount() ||
    !supportedFranchise(franchise) ||
    expectedEpoch !== sessionEpoch()
  ) {
    return;
  }

  const previous = readAtlasPreferences(franchise);

  const next = normalizeAtlasPreferences({
    ...previous,
    ...patch,
  });

  const serialized = JSON.stringify(next);

  if (serialized === JSON.stringify(previous)) return;

  writeUniversePreference(
    `atlas.v1.${franchise}`,
    serialized,
  );
}
