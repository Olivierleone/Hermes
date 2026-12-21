import { describe, expect, it } from "vitest";
import {
  collectionScrollKey,
  normalizeCollectionScroll,
  readCollectionScroll,
  writeCollectionScroll,
  clampCollectionScroll,
  type CollectionScrollScope,
} from "./collectionScroll";

const scope: CollectionScrollScope = {
  accountId: "account-a",
  bookId: "book-a",
  modified: "123456789",
  size: 5000,
  tab: "issues",
  offset: 48,
};

function memoryStorage() {
  const values = new Map<string,string>();

  return {
    getItem: (key: string) => values.get(key) ?? null,
    setItem: (key: string, value: string) => {
      values.set(key,value);
    },
  };
}

describe("collection scroll storage", () => {
  it("restores a saved position", () => {
    const storage = memoryStorage();
    writeCollectionScroll(storage,scope,1250);
    expect(readCollectionScroll(storage,scope)).toBe(1250);
  });

  it("distinguishes zero from missing", () => {
    const storage = memoryStorage();
    expect(readCollectionScroll(storage,scope)).toBeNull();
    writeCollectionScroll(storage,scope,0);
    expect(readCollectionScroll(storage,scope)).toBe(0);
  });

  it.each([
    {accountId:"account-b"},
    {bookId:"book-b"},
    {modified:"123456790"},
    {size:5001},
    {tab:"overview" as const},
    {offset:96},
  ])("isolates scope %j", change => {
    const storage = memoryStorage();
    writeCollectionScroll(storage,scope,1500);

    expect(
      readCollectionScroll(storage,{...scope,...change}),
    ).toBeNull();
  });

  it("ignores issue offset on non-issue tabs", () => {
    expect(collectionScrollKey({
      ...scope,tab:"overview",offset:0,
    })).toBe(collectionScrollKey({
      ...scope,tab:"overview",offset:96,
    }));
  });

  it.each([
    "", "-1", "NaN", "Infinity",
    "12.5", "abc", "9007199254740992",
  ])("rejects invalid stored value %s", value => {
    const storage = memoryStorage();
    storage.setItem(collectionScrollKey(scope),value);
    expect(readCollectionScroll(storage,scope)).toBeNull();
  });

  it.each([
    -1, NaN, Infinity, -Infinity,
    Number.MAX_SAFE_INTEGER+1,
  ])("rejects invalid writes %s", value => {
    const storage = memoryStorage();
    writeCollectionScroll(storage,scope,500);
    writeCollectionScroll(storage,scope,value);
    expect(readCollectionScroll(storage,scope)).toBe(500);
  });

  it("does not write anonymous positions", () => {
    const storage = memoryStorage();
    const anonymous = {...scope,accountId:""};
    writeCollectionScroll(storage,anonymous,500);
    expect(readCollectionScroll(storage,anonymous)).toBeNull();
  });

  it("tolerates unavailable storage", () => {
    const storage = {
      getItem: () => { throw new Error("blocked"); },
      setItem: () => { throw new Error("blocked"); },
    };

    expect(readCollectionScroll(storage,scope)).toBeNull();

    expect(() =>
      writeCollectionScroll(storage,scope,100),
    ).not.toThrow();
  });
});

describe("collection scroll geometry", () => {
  it.each([
    [100.4,100],
    [100.6,101],
    [0,0],
    [-10,0],
    [NaN,0],
    [Infinity,0],
  ])("normalizes %s to %s", (value,expected) => {
    expect(normalizeCollectionScroll(value)).toBe(expected);
  });

  it.each([
    [500,2000,800,500],
    [1800,2000,800,1200],
    [500,600,800,0],
    [-20,2000,800,0],
    [0,2000,800,0],
    [NaN,2000,800,0],
  ])("clamps %s within available height", (
    position,height,viewport,expected,
  ) => {
    expect(clampCollectionScroll(
      position,height,viewport,
    )).toBe(expected);
  });
});