import type { ChronologyResult } from "./universeApi";

/** Maximum number of cached chronology pages. */
export const MAX_CACHED_CHRONOLOGIES = 24;

const pages = new Map<string, ChronologyResult>();

/** Retrieves a cached page and marks it recently used. */
export function readChronologyCache(
  key: string,
): ChronologyResult | null {
  const value = pages.get(key);

  if (!value) return null;

  pages.delete(key);
  pages.set(key, value);

  return value;
}

/** Stores a bounded metadata snapshot using LRU eviction. */
export function writeChronologyCache(
  key: string,
  value: ChronologyResult,
): void {
  pages.delete(key);
  pages.set(key, value);

  while (pages.size > MAX_CACHED_CHRONOLOGIES) {
    const oldest = pages.keys().next();

    if (oldest.done) break;

    pages.delete(oldest.value);
  }
}

/** Clears cached snapshots when explicitly requested. */
export function clearChronologyCache(): void {
  pages.clear();
}