import { describe, expect, it } from "vitest";

import {
  currentIssueLocation,
  resolveIssuePreview,
} from "./issueLocation";

import type {
  ChronologyIssueLocation,
  ChronologyNode,
} from "./universeApi";

/** Synthetic original issue placement. */
const node: ChronologyNode = {
  id: "placement",
  title: "Original issue",
  seriesName: "Example",
  issueNumber: "141",
  publisher: "Marvel",
  eraId: null,
  fictionalStartYear: null,
  fictionalEndYear: null,
  dateLabel: "",
  relativeOrder: null,
  precision: "unknown",
  confidence: "supported",
  sourceId: "fixture",
  sourceName: "Fixture",
  sourceKind: "metadata",
  sourceVersion: "1",
  sourceReference: "",
  matchStatus: "matched",
  bookId: "omnibus",
  coverModified: "100",
  coverSize: 5000,
  collectedEdition: true,
  completed: false,
  currentPage: 0,
  notes: "",
};

/** Synthetic current location evidence. */
const location: ChronologyIssueLocation = {
  status: "located",
  bookId: "omnibus",
  pageStart: 8,
  coverPage: 9,
  evidence: "explicit_issue_folder",
  collectedEdition: true,
  sourceModified: "100",
  sourceSize: 5000,
};

describe("original issue preview", () => {
  it("uses identified original cover evidence", () => {
    expect(resolveIssuePreview(node, location)).toEqual({
      page: 9,
      kind: "original_cover",
    });
  });

  it("uses the issue start when no cover is identified", () => {
    expect(resolveIssuePreview(node, {
      ...location,
      coverPage: null,
    })).toEqual({
      page: 8,
      kind: "issue_start",
    });
  });

  it("rejects another archive", () => {
    expect(currentIssueLocation(node, {
      ...location,
      bookId: "other",
    })).toBeNull();
  });

  it("rejects a changed archive timestamp", () => {
    expect(resolveIssuePreview(node, {
      ...location,
      sourceModified: "101",
    })).toBeNull();
  });

  it("rejects a changed archive size", () => {
    expect(resolveIssuePreview(node, {
      ...location,
      sourceSize: 5001,
    })).toBeNull();
  });

  it("rejects conflicting ownership evidence", () => {
    expect(resolveIssuePreview(node, {
      ...location,
      collectedEdition: false,
    })).toBeNull();
  });

  it("does not guess missing omnibus offsets", () => {
    expect(resolveIssuePreview(node, null)).toBeNull();
  });

  it("rejects unresolved locations", () => {
    expect(resolveIssuePreview(node, {
      ...location,
      status: "unresolved",
    })).toBeNull();
  });

  it("rejects invalid issue page indexes", () => {
    for (const page of [0, -1, 1.5, NaN, 20001]) {
      expect(resolveIssuePreview(node, {
        ...location,
        pageStart: page,
      })).toBeNull();
    }
  });

  it("does not use a cover before the issue start", () => {
    expect(resolveIssuePreview(node, {
      ...location,
      coverPage: 7,
    })).toEqual({
      page: 8,
      kind: "issue_start",
    });
  });

  it("preserves standalone archive previews", () => {
    expect(resolveIssuePreview({
      ...node,
      collectedEdition: false,
    }, null)).toEqual({
      page: 1,
      kind: "archive_start",
    });
  });

  it("does not preview missing books", () => {
    expect(resolveIssuePreview({
      ...node,
      bookId: null,
    }, location)).toBeNull();
  });
});