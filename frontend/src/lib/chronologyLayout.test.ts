import { describe, expect, it } from "vitest";
import type { ChronologyNode } from "./universeApi";

import {
  buildChronologyLayout,
  formatFictionalYear,
  formatPlacementDate,
} from "./chronologyLayout";

/** Constructs a synthetic chronology fixture for layout tests. */
function node(
  id: string,
  year: number | null,
): ChronologyNode {
  return {
    id,
    title: id,
    seriesName: "Example",
    issueNumber: "1",
    publisher: "",
    eraId: null,
    fictionalStartYear: year,
    fictionalEndYear: null,
    dateLabel: "",
    relativeOrder: null,
    precision: year === null ? "unknown" : "exact",
    confidence: "supported",
    sourceId: "fixture",
    sourceName: "Synthetic fixture",
    sourceKind: "curated",
    sourceVersion: "1",
    sourceReference: "",
    matchStatus: "missing",
    bookId: null,
    coverModified: "0",
    coverSize: 0,
    completed: false,
    currentPage: 0,
    notes: "",
  };
}

describe("fictional chronology layout", () => {
  it("orders BBY and ABY years correctly", () => {
    const result = buildChronologyLayout([
      node("future", 4),
      node("past", -32),
      node("middle", -19),
      node("epoch", 0),
    ]);

    expect(result.columns.map(column => column.year))
      .toEqual([-32, -19, 0, 4]);
  });

  it("groups stories occurring in the same fictional year", () => {
    const result = buildChronologyLayout([
      node("first", -19),
      node("second", -19),
    ]);

    expect(result.columns).toHaveLength(1);
    expect(result.columns[0].nodes).toHaveLength(2);
  });

  it("keeps unknown fictional dates outside the dated axis", () => {
    const result = buildChronologyLayout([
      node("unknown", null),
      node("dated", 4),
    ]);

    expect(result.columns).toHaveLength(1);
    expect(result.undated[0].id).toBe("unknown");
  });

  it("formats fictional calendars", () => {
    expect(formatFictionalYear(-19, "bby_aby")).toBe("19 BBY");
    expect(formatFictionalYear(4, "bby_aby")).toBe("4 ABY");
    expect(formatFictionalYear(0, "bby_aby")).toBe("0 BBY / ABY");
  });

  it("preserves source date labels", () => {
    const entry = node("example", null);
    entry.dateLabel = "During the Clone Wars";

    expect(formatPlacementDate(entry, "bby_aby"))
      .toBe("During the Clone Wars");
  });

  it("preserves documented date ranges", () => {
    const entry = node("range", -22);
    entry.fictionalEndYear = -19;
    entry.precision = "range";

    expect(formatPlacementDate(entry, "bby_aby"))
      .toBe("22 BBY - 19 BBY");
  });

  it("does not invent a date for undated stories", () => {
    expect(formatPlacementDate(node("unknown", null), "relative"))
      .toBe("Fictional date unknown");
  });

  it("labels approximate dates", () => {
    const entry = node("approximate", -10);
    entry.precision = "approximate";

    expect(formatPlacementDate(entry, "bby_aby"))
      .toBe("Approx. 10 BBY");
  });

  it("handles an empty chronology", () => {
    expect(buildChronologyLayout([]))
      .toEqual({ columns: [], undated: [] });
  });
});