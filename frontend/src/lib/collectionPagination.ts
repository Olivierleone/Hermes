export const COLLECTION_PAGE_SIZE = 48;
export const MAX_COLLECTION_ISSUES = 2000;

export function parseCollectionTotal(
  header: string | null,
  offset: number,
  count: number,
): number | null {
  if (header === null || !/^\d+$/.test(header)) return null;

  const total = Number(header);

  if (!Number.isSafeInteger(total) ||
      total < 0 ||
      total > MAX_COLLECTION_ISSUES ||
      !Number.isSafeInteger(offset) ||
      offset < 0 ||
      !Number.isSafeInteger(count) ||
      count < 0 ||
      count > COLLECTION_PAGE_SIZE) return null;

  const expected = Math.min(
    COLLECTION_PAGE_SIZE,
    Math.max(0,total-offset),
  );

  return count === expected ? total : null;
}

export function collectionHasNext(
  total: number | null,
  offset: number,
  count: number,
): boolean {
  return total === null
    ? count === COLLECTION_PAGE_SIZE
    : offset+COLLECTION_PAGE_SIZE < total;
}

export function clampCollectionOffset(
  offset: number,
  total: number,
): number {
  if (total <= 0) return 0;

  const lastOffset =
    Math.floor((total-1)/COLLECTION_PAGE_SIZE) *
    COLLECTION_PAGE_SIZE;

  return Math.min(
    lastOffset,
    Math.max(0,Math.floor(offset/COLLECTION_PAGE_SIZE) *
      COLLECTION_PAGE_SIZE),
  );
}

export function collectionVisiblePages(
  totalPages: number | null,
  currentPage: number,
): number[] {
  if (totalPages === null ||
      !Number.isSafeInteger(totalPages) ||
      totalPages <= 0 ||
      totalPages > Math.ceil(MAX_COLLECTION_ISSUES/COLLECTION_PAGE_SIZE)) {
    return [];
  }

  return Array.from(
    {length:totalPages},(_,i)=>i+1,
  ).filter(page =>
    page === 1 ||
    page === totalPages ||
    Math.abs(page-currentPage)<=2,
  );
}