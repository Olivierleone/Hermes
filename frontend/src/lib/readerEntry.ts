import type { Book, ReaderEntry } from "./api";
import type { ChronologyIssueLocation } from "./universeApi";

/** Creates a reader entry from current collected issue evidence. */
export function createIssueReaderEntry(
  book: Book,
  location: ChronologyIssueLocation | null,
): ReaderEntry | null {
  if (
    !location ||
    location.status !== "located" ||
    !location.collectedEdition ||
    location.bookId !== book.id ||
    location.sourceModified !== book.modified ||
    location.sourceSize !== book.size ||
    typeof location.pageStart !== "number" ||
    !Number.isSafeInteger(location.pageStart) ||
    location.pageStart < 1 ||
    location.pageStart > book.pageCount
  ) {
    return null;
  }

  return {
    page: location.pageStart,
    sourceModified: book.modified,
    sourceSize: book.size,
  };
}

/**
 * Resolves an explicit issue entry or the existing resume page.
 *
 * Replaced archives cannot reuse an outdated issue offset.
 * Normal completed-book and resume behavior is preserved.
 */
export function resolveReaderEntry(
  book: Book,
  progress: {
    completed: boolean;
    currentPage: number;
  },
  entry?: ReaderEntry,
): number {
  if (entry) {
    if (
      entry.sourceModified !== book.modified ||
      entry.sourceSize !== book.size ||
      !Number.isSafeInteger(entry.page) ||
      entry.page < 1 ||
      entry.page > book.pageCount
    ) {
      throw new Error(
        "The issue location has changed. Return to the timeline and try again.",
      );
    }

    return entry.page;
  }

  return progress.completed
    ? 1
    : Math.max(
        1,
        Math.min(book.pageCount, progress.currentPage),
      );
}