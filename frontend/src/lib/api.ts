export type Book = {
  id: string;
  title: string;
  relativePath: string;
  format: string;
  size: number;
  modified: number;
  pageCount: number;
};

export type LibraryResult = {
  books: Book[];
  total: number;
  limit: number;
  offset: number;
};

async function request<T>(
  url: string,
  signal?: AbortSignal
): Promise<T> {
  const response = await fetch(url, { signal });

  if (!response.ok) {
    throw new Error(`Request failed: ${response.status}`);
  }

  return response.json() as Promise<T>;
}

export function getBooks(
  search = "",
  format = "",
  limit = 48,
  offset = 0,
  signal?: AbortSignal
) {
  const params = new URLSearchParams({
    search,
    format,
    limit: String(limit),
    offset: String(offset),
  });

  return request<LibraryResult>(
    `/api/books?${params}`,
    signal
  );
}

export function getBook(id: string, signal?: AbortSignal) {
  return request<Book>(
    `/api/books/${encodeURIComponent(id)}`,
    signal
  );
}

export function coverUrl(id: string, modified: number, size: number) {
  return `/api/books/${encodeURIComponent(id)}/cover?v=${modified}-${size}-1`;
}

export function pageUrl(id: string, page: number) {
  return `/api/books/${encodeURIComponent(id)}/page/${page}`;
}

export function formatSize(bytes: number): string {
  if (bytes >= 1073741824) {
    return `${(bytes / 1073741824).toFixed(2)} GB`;
  }

  return `${(bytes / 1048576).toFixed(1)} MB`;
}

