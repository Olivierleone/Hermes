import { describe, expect, it } from "vitest";

import {
  createIssueReaderEntry,
  resolveReaderEntry,
} from "./readerEntry";

import type { Book } from "./api";
import type { ChronologyIssueLocation } from "./universeApi";

/** Synthetic collected archive. */
const book: Book = {
  id: "omnibus",
  title: "Example Omnibus",
  relativePath: "Example.cbz",
  format: "cbz",
  size: 5000,
  modified: "100",
  pageCount: 800,
  currentPage: 250,
  completed: false,
};

/** Synthetic current issue boundary. */
const location: ChronologyIssueLocation = {
  status: "located",
  bookId: "omnibus",
  pageStart: 141,
  coverPage: 142,
  collectedEdition: true,
  sourceModified: "100",
  sourceSize: 5000,
};

describe("direct issue reading", () => {
  it("opens the issue start rather than the cover", () => {
    expect(createIssueReaderEntry(book, location)).toEqual({
      page: 141,
      sourceModified: "100",
      sourceSize: 5000,
    });
  });

  it("rejects unresolved issue locations", () => {
    expect(createIssueReaderEntry(book, null)).toBeNull();

    expect(createIssueReaderEntry(book, {
      ...location,
      status: "unresolved",
    })).toBeNull();
  });

  it("rejects another archive", () => {
    expect(createIssueReaderEntry(book, {
      ...location,
      bookId: "another",
    })).toBeNull();
  });

  it("rejects changed source fingerprints", () => {
    expect(createIssueReaderEntry(book, {
      ...location,
      sourceModified: "101",
    })).toBeNull();

    expect(createIssueReaderEntry(book, {
      ...location,
      sourceSize: 5001,
    })).toBeNull();
  });

  it("rejects invalid page locations", () => {
    for (const page of [0, -1, 1.5, 801, NaN, null]) {
      expect(createIssueReaderEntry(book, {
        ...location,
        pageStart: page,
      })).toBeNull();
    }
  });

  it("rejects non-collected location evidence", () => {
    expect(createIssueReaderEntry(book, {
      ...location,
      collectedEdition: false,
    })).toBeNull();
  });

  it("overrides resume position only for explicit issue entry", () => {
    const entry = createIssueReaderEntry(book, location)!;

    expect(resolveReaderEntry(book, {
      completed: false,
      currentPage: 250,
    }, entry)).toBe(141);
  });

  it("preserves normal resume position", () => {
    expect(resolveReaderEntry(book, {
      completed: false,
      currentPage: 250,
    })).toBe(250);
  });

  it("preserves completed-book restart behavior", () => {
    expect(resolveReaderEntry(book, {
      completed: true,
      currentPage: 800,
    })).toBe(1);
  });

  it("permits explicit issue entry in a completed omnibus", () => {
    const entry = createIssueReaderEntry(book, location)!;

    expect(resolveReaderEntry(book, {
      completed: true,
      currentPage: 800,
    }, entry)).toBe(141);
  });

  it("rejects archive replacement before reader initialization", () => {
    const entry = createIssueReaderEntry(book, location)!;

    expect(() => resolveReaderEntry({
      ...book,
      modified: "101",
    }, {
      completed: false,
      currentPage: 250,
    }, entry)).toThrow();
  });

  it("preserves normal progress clamping", () => {
    expect(resolveReaderEntry(book, {
      completed: false,
      currentPage: 0,
    })).toBe(1);

    expect(resolveReaderEntry(book, {
      completed: false,
      currentPage: 900,
    })).toBe(800);
  });
});