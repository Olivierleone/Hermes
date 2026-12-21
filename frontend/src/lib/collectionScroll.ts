export type CollectionScrollScope = {
  accountId: string;
  bookId: string;
  modified: string | number;
  size: number;
  tab: "overview" | "issues" | "characters" | "intelligence";
  offset: number;
};

type ScrollStorage = Pick<Storage, "getItem" | "setItem">;

export function collectionScrollKey(
  scope: CollectionScrollScope,
): string {
  return "hermes.collection.scroll." + JSON.stringify([
    scope.accountId,
    scope.bookId,
    String(scope.modified),
    scope.size,
    scope.tab,
    scope.tab === "issues" ? scope.offset : 0,
  ]);
}

export function normalizeCollectionScroll(
  value: number,
): number {
  return Number.isFinite(value) && value >= 0
    ? Math.round(value)
    : 0;
}

export function readCollectionScroll(
  storage: ScrollStorage,
  scope: CollectionScrollScope,
): number | null {
  try {
    const raw = storage.getItem(collectionScrollKey(scope));

    if (raw === null || !/^\d+$/.test(raw)) return null;

    const value = Number(raw);

    return Number.isSafeInteger(value) && value >= 0
      ? value
      : null;
  } catch {
    return null;
  }
}

export function writeCollectionScroll(
  storage: ScrollStorage,
  scope: CollectionScrollScope,
  value: number,
): void {
  if (!scope.accountId ||
      !Number.isFinite(value) ||
      value < 0 ||
      value > Number.MAX_SAFE_INTEGER) return;

  try {
    storage.setItem(
      collectionScrollKey(scope),
      String(normalizeCollectionScroll(value)),
    );
  } catch {
    // Navigation remains functional when storage is unavailable.
  }
}

export function clampCollectionScroll(
  position: number,
  documentHeight: number,
  viewportHeight: number,
): number {
  const maximum = Math.max(
    0,
    normalizeCollectionScroll(documentHeight) -
      normalizeCollectionScroll(viewportHeight),
  );

  return Math.min(
    normalizeCollectionScroll(position),
    maximum,
  );
}