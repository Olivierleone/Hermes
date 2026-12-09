import { beforeEach, describe, expect, it } from "vitest";
import type { ChronologyResult } from "./universeApi";
import {
  MAX_CACHED_CHRONOLOGIES,
  readChronologyCache,
  writeChronologyCache,
  clearChronologyCache,
} from "./chronologyCache";

/** Constructs an opaque snapshot for cache behavior tests. */
function snapshot(): ChronologyResult {
  return {} as ChronologyResult;
}

describe("chronology page cache", () => {
  beforeEach(clearChronologyCache);

  it("returns null for an uncached page", () => {
    expect(readChronologyCache("missing")).toBeNull();
  });

  it("restores a previously visited page", () => {
    const value = snapshot();

    writeChronologyCache("marvel:chronology:0", value);

    expect(
      readChronologyCache("marvel:chronology:0"),
    ).toBe(value);
  });

  it("keeps browsing modes independent", () => {
    const chronology = snapshot();
    const collection = snapshot();

    writeChronologyCache("616:chronology:0", chronology);
    writeChronologyCache("616:collection:0", collection);

    expect(readChronologyCache("616:chronology:0"))
      .toBe(chronology);

    expect(readChronologyCache("616:collection:0"))
      .toBe(collection);
  });

  it("evicts the least recently used page", () => {
    for (let index = 0; index < MAX_CACHED_CHRONOLOGIES; index++) {
      writeChronologyCache(String(index), snapshot());
    }

    readChronologyCache("0");
    writeChronologyCache("new", snapshot());

    expect(readChronologyCache("0")).not.toBeNull();
    expect(readChronologyCache("1")).toBeNull();
    expect(readChronologyCache("new")).not.toBeNull();
  });

  it("replaces stale snapshots", () => {
    const latest = snapshot();

    writeChronologyCache("page", snapshot());
    writeChronologyCache("page", latest);

    expect(readChronologyCache("page")).toBe(latest);
  });

  it("clears cached pages", () => {
    writeChronologyCache("page", snapshot());
    clearChronologyCache();

    expect(readChronologyCache("page")).toBeNull();
  });
});