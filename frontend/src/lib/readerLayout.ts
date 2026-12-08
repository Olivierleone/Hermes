import type { ReaderPreferences } from "./readerPreferences";

/**
 * Computes a fixed spread, clamping the current page and optionally isolating the cover.
 * @param page - One-based current page.
 * @param total - Book length.
 * @param preferences - Layout options.
 * @returns Logical page order, or empty for an empty book.
 */
export function getSpread(
  page: number,
  total: number,
  preferences: ReaderPreferences
): number[] {
  if (total < 1) return [];

  const current = Math.max(1, Math.min(total, page));

  if (preferences.layout !== "double") {
    return [current];
  }

  if (preferences.coverFirst && current === 1) {
    return [1];
  }

  const offset = preferences.coverFirst ? 2 : 1;
  const start = offset + Math.floor((current - offset) / 2) * 2;
  const pages = [start];

  if (start + 1 <= total) {
    pages.push(start + 1);
  }

  return pages;
}

/**
 * Advances past the current fixed spread without exceeding the book length.
 * @param page - Current page.
 * @param total - Book length.
 * @param preferences - Layout options.
 * @returns Next one-based page.
 */
export function nextSpread(
  page: number,
  total: number,
  preferences: ReaderPreferences
): number {
  const pages = getSpread(page, total, preferences);

  if (!pages.length) return 1;

  return Math.min(total, pages[pages.length - 1] + 1);
}

/**
 * Finds the start of the preceding fixed spread, bounded at page one.
 * @param page - Current page.
 * @param total - Book length.
 * @param preferences - Layout options.
 * @returns Previous one-based page.
 */
export function previousSpread(
  page: number,
  total: number,
  preferences: ReaderPreferences
): number {
  const pages = getSpread(page, total, preferences);

  if (!pages.length || pages[0] <= 1) return 1;

  const previous = getSpread(
    pages[0] - 1,
    total,
    preferences
  );

  return previous[0] || 1;
}

/**
 * Copies the logical spread and reverses it for RTL display.
 * @param pages - Logical page numbers.
 * @param preferences - Reading direction.
 * @returns New array in visual order.
 */
export function visualOrder(
  pages: number[],
  preferences: ReaderPreferences
): number[] {
  return preferences.direction === "rtl"
    ? [...pages].reverse()
    : [...pages];
}
