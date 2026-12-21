import type { Book } from "./api";
import { currentAccount } from "./authSession";
import {
  readUniversePreference,
  writeUniversePreference,
} from "./universePreferences";
import {
  COLLECTION_PAGE_SIZE,
  MAX_COLLECTION_ISSUES,
} from "./collectionPagination";

type EditionIdentity = Pick<Book,"id"|"modified"|"size">;

export function collectionNavigationKey(
  book: EditionIdentity,
): string {
  return JSON.stringify([
    book.id,
    book.modified,
    book.size,
  ]);
}

export function isValidCollectionOffset(
  offset: unknown,
): offset is number {
  return typeof offset === "number" &&
    Number.isSafeInteger(offset) &&
    offset >= 0 &&
    offset < MAX_COLLECTION_ISSUES &&
    offset % COLLECTION_PAGE_SIZE === 0;
}

export function decodeCollectionOffset(
  raw: string,
  book: EditionIdentity,
): number {
  try {
    const value = JSON.parse(raw);

    if (!value ||
        typeof value !== "object" ||
        value.version !== 1 ||
        value.fingerprint !== collectionNavigationKey(book) ||
        !isValidCollectionOffset(value.offset)) {
      return 0;
    }

    return value.offset;
  } catch {
    return 0;
  }
}

function preferenceKey(book: EditionIdentity): string {
  return `edition.issueOffset.${book.id}`;
}

export function readCollectionOffset(
  book: EditionIdentity,
): number {
  if (!currentAccount()) return 0;

  return decodeCollectionOffset(
    readUniversePreference(preferenceKey(book)),
    book,
  );
}

export function writeCollectionOffset(
  book: EditionIdentity,
  offset: number,
): void {
  if (!currentAccount() ||
      !isValidCollectionOffset(offset)) return;

  const key = preferenceKey(book);

  const value = JSON.stringify({
    version: 1,
    fingerprint: collectionNavigationKey(book),
    offset,
  });

  if (readUniversePreference(key) !== value) {
    writeUniversePreference(key,value);
  }
}