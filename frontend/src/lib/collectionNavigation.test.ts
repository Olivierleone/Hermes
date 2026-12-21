import {
  afterEach, describe, expect, it,
} from "vitest";

import {
  collectionNavigationKey,
  isValidCollectionOffset,
  decodeCollectionOffset,
  readCollectionOffset,
  writeCollectionOffset,
} from "./collectionNavigation";

import {
  startSession,
  clearSession,
  preferenceStorage,
} from "./authSession";

import type { Book } from "./api";

type Identity = Pick<Book,"id"|"modified"|"size">;

const book: Identity = {
  id: "omnibus-a",
  modified: "100" as Book["modified"],
  size: 5000,
};

const otherBook = {
  ...book,
  id: "omnibus-b",
};

const replacedBook = {
  ...book,
  modified: "101" as Book["modified"],
};

const accountA = {
  id: "reader-a",
  username: "reader-a",
  role: "reader" as const,
};

const accountB = {
  id: "reader-b",
  username: "reader-b",
  role: "reader" as const,
};

function encode(
  offset: unknown,
  identity: Identity = book,
  version = 1,
): string {
  return JSON.stringify({
    version,
    fingerprint: collectionNavigationKey(identity),
    offset,
  });
}

afterEach(() => clearSession());

describe("collection navigation offsets", () => {
  it.each([
    0,48,96,144,1968,
  ])("accepts aligned offset %s", offset => {
    expect(isValidCollectionOffset(offset)).toBe(true);
  });

  it.each([
    -48,-1,1,47,49,2000,2016,
    Infinity,NaN,null,undefined,"48",true,48.5,
  ])("rejects invalid offset %s", offset => {
    expect(isValidCollectionOffset(offset)).toBe(false);
  });
});

describe("collection navigation serialization", () => {
  it("restores a valid saved page", () => {
    expect(decodeCollectionOffset(
      encode(96),book,
    )).toBe(96);
  });

  it("rejects a different edition", () => {
    expect(decodeCollectionOffset(
      encode(96),otherBook,
    )).toBe(0);
  });

  it("rejects a changed archive timestamp", () => {
    expect(decodeCollectionOffset(
      encode(96),replacedBook,
    )).toBe(0);
  });

  it("rejects a changed archive size", () => {
    expect(decodeCollectionOffset(
      encode(96),{...book,size:6000},
    )).toBe(0);
  });

  it("rejects an unsupported preference version", () => {
    expect(decodeCollectionOffset(
      encode(96,book,2),book,
    )).toBe(0);
  });

  it.each([
    "", "invalid", "null", "[]", "{}",
    "48", "true", '{"offset":96}',
  ])("handles malformed preference %s", raw => {
    expect(decodeCollectionOffset(raw,book)).toBe(0);
  });

  it("rejects a serialized invalid offset", () => {
    expect(decodeCollectionOffset(
      encode(49),book,
    )).toBe(0);
  });
});

describe("account-scoped collection navigation", () => {
  it("starts at the first page", () => {
    startSession(accountA,"fixture",{});
    expect(readCollectionOffset(book)).toBe(0);
  });

  it("restores a saved offset", () => {
    startSession(accountA,"fixture",{});
    writeCollectionOffset(book,96);
    expect(readCollectionOffset(book)).toBe(96);
  });

  it("isolates different collections", () => {
    startSession(accountA,"fixture",{});

    writeCollectionOffset(book,96);
    writeCollectionOffset(otherBook,48);

    expect(readCollectionOffset(book)).toBe(96);
    expect(readCollectionOffset(otherBook)).toBe(48);
  });

  it("preserves the previous valid offset", () => {
    startSession(accountA,"fixture",{});

    writeCollectionOffset(book,96);
    writeCollectionOffset(book,49);

    expect(readCollectionOffset(book)).toBe(96);
  });

  it("invalidates replaced archives", () => {
    startSession(accountA,"fixture",{});

    writeCollectionOffset(book,96);

    expect(readCollectionOffset(replacedBook)).toBe(0);
  });

  it("restores the replacement archive independently", () => {
    startSession(accountA,"fixture",{});

    writeCollectionOffset(book,96);
    writeCollectionOffset(replacedBook,48);

    expect(readCollectionOffset(replacedBook)).toBe(48);
    expect(readCollectionOffset(book)).toBe(0);
  });

  it("isolates accounts and restores their preferences", () => {
    const preferencesA: Record<string,string> = {};
    const preferencesB: Record<string,string> = {};

    startSession(accountA,"fixture-a",preferencesA);
    writeCollectionOffset(book,96);

    startSession(accountB,"fixture-b",preferencesB);
    expect(readCollectionOffset(book)).toBe(0);

    writeCollectionOffset(book,48);

    startSession(accountA,"fixture-a",preferencesA);
    expect(readCollectionOffset(book)).toBe(96);

    startSession(accountB,"fixture-b",preferencesB);
    expect(readCollectionOffset(book)).toBe(48);
  });

  it("restores server-provided preferences", () => {
    startSession(accountA,"fixture",{
      "hermes.universe.edition.issueOffset.omnibus-a":
        encode(144),
    });

    expect(readCollectionOffset(book)).toBe(144);
  });

  it("stores only one preference per edition", () => {
    const preferences: Record<string,string> = {};

    startSession(accountA,"fixture",preferences);

    writeCollectionOffset(book,96);
    writeCollectionOffset(replacedBook,48);

    expect(Object.keys(preferences)).toHaveLength(1);

    expect(preferenceStorage.getItem(
      "hermes.universe.edition.issueOffset.omnibus-a",
    )).toBe(encode(48,replacedBook));
  });

  it("does not restore account preferences after logout", () => {
    startSession(accountA,"fixture",{});
    writeCollectionOffset(book,96);

    clearSession();

    expect(readCollectionOffset(book)).toBe(0);
  });

  it("does not require browser storage when signed out", () => {
    clearSession();

    expect(() => writeCollectionOffset(book,96))
      .not.toThrow();

    expect(readCollectionOffset(book)).toBe(0);
  });
});