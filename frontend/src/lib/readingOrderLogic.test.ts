import { describe, expect, it } from "vitest";

import type { AutomaticReadingOrder } from "./universeApi";

import {
  readingOrderState,
  readingOrderProgress,
  rankReadingOrders,
} from "./readingOrderLogic";

/** Creates a synthetic local reading-order fixture. */
function fixture(
  changes: Partial<AutomaticReadingOrder> = {},
): AutomaticReadingOrder {
  return {
    id: "example",
    name: "Example series",
    publisher: "",
    kind: "series",
    provenance: "series_numbering",
    status: "suggested",
    startYear: null,
    endYear: null,
    dateBasis: "publication",
    universeIds: ["marvel"],
    expectedCount: null,
    completedCount: 0,
    missingCount: 0,
    nextBookId: "book-1",
    nextPosition: "1",
    nextMissing: false,
    entries: [{
      bookId: "book-1",
      title: "Example comic",
      position: "1",
      completed: false,
      missing: false,
      publicationYear: 2020,
    }],
    ...changes,
  };
}

describe("automatic reading orders", () => {
  it("allows a known unread next issue", () => {
    expect(readingOrderState(fixture()))
      .toBe("available");
  });

  it("blocks recommendations with conflicting evidence", () => {
    expect(readingOrderState(fixture({
      status: "conflicting",
    }))).toBe("conflicting");
  });

  it("does not skip required missing positions", () => {
    expect(readingOrderState(fixture({
      nextMissing: true,
    }))).toBe("blocked");
  });

  it("rejects an unknown next book identity", () => {
    expect(readingOrderState(fixture({
      nextBookId: "unknown",
    }))).toBe("unavailable");
  });

  it("rejects a completed next book", () => {
    const order = fixture();
    order.entries[0].completed = true;

    expect(readingOrderState(order))
      .toBe("unavailable");
  });

  it("does not claim canonical completion", () => {
    const order = fixture({
      nextBookId: "",
      completedCount: 1,
    });

    order.entries[0].completed = true;

    expect(readingOrderState(order))
      .toBe("known-completed");
  });

  it("uses explicitly expected reading positions", () => {
    expect(readingOrderProgress(fixture({
      expectedCount: 10,
      completedCount: 1,
    }))).toEqual({
      total: 10,
      completed: 1,
      percent: 10,
    });
  });

  it("prioritizes available plans over conflicting ones", () => {
    const conflict = fixture({
      id: "conflict",
      status: "conflicting",
    });

    const available = fixture({
      id: "available",
    });

    expect(rankReadingOrders([conflict, available])
      .map(order => order.id))
      .toEqual(["available", "conflict"]);
  });

  it("does not recommend an unknown plan status", () => {
    expect(readingOrderState(fixture({
      status: "unknown",
    }))).toBe("unavailable");
  });
});