import { preferenceStorage } from "./authSession";
/**
 * Supported single-page, double-page and continuous vertical layouts.
 */
export type ReadingLayout =
  | "single"
  | "double"
  | "vertical";

/**
 * Supported left-to-right and right-to-left display directions.
 */
export type ReadingDirection =
  | "ltr"
  | "rtl";

/**
 * Persistent reader layout, direction, fitting, zoom and spread settings.
 */
export type ReaderPreferences = {
  layout: ReadingLayout;
  direction: ReadingDirection;
  fit: "height" | "width";
  zoom: number;
  coverFirst: boolean;
  landscapeDetection: boolean;
};

/**
 * Versioned localStorage key for reader preferences.
 */
const STORAGE_KEY = "hermes.reader.preferences.v1";

/**
 * Initial reader settings used for missing storage and manual reset.
 */
export const defaultPreferences: ReaderPreferences = {
  layout: "single",
  direction: "ltr",
  fit: "height",
  zoom: 100,
  coverFirst: true,
  landscapeDetection: true,
};

/**
 * Reads and validates stored settings, clamps finite zoom values to 50–300 and falls back to defaults on storage or parsing failure.
 * @returns Validated preferences.
 */
export function loadReaderPreferences(): ReaderPreferences {
  try {
    const raw = preferenceStorage.getItem(STORAGE_KEY);

    if (!raw) return { ...defaultPreferences };

    const saved = JSON.parse(raw);

    return {
      layout: ["single", "double", "vertical"].includes(saved.layout)
        ? saved.layout
        : defaultPreferences.layout,

      direction: saved.direction === "rtl" ? "rtl" : "ltr",

      fit: saved.fit === "width" ? "width" : "height",

      zoom: typeof saved.zoom === "number" && Number.isFinite(saved.zoom)
        ? Math.max(50, Math.min(300, saved.zoom))
        : 100,

      coverFirst: typeof saved.coverFirst === "boolean"
        ? saved.coverFirst
        : true,

      landscapeDetection: typeof saved.landscapeDetection === "boolean"
        ? saved.landscapeDetection
        : true,
    };
  } catch {
    return { ...defaultPreferences };
  }
}

/**
 * Serializes preferences to localStorage; logs storage failures without throwing.
 * @param preferences - Current settings.
 */
export function saveReaderPreferences(
  preferences: ReaderPreferences
) {
  try {
    preferenceStorage.setItem(
      STORAGE_KEY,
      JSON.stringify(preferences)
    );
  } catch (error) {
    console.warn("Unable to save reader preferences", error);
  }
}
