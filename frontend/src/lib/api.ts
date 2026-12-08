/**
 * Book metadata received from the server; pageCount zero is unknown and currentPage zero means no saved progress.
 */
export type Book = {
  id: string;
  title: string;
  relativePath: string;
  format: string;
  size: number;
  modified: number;
  pageCount: number;
  currentPage: number;
  completed: boolean;
};

/**
 * Paginated book list with total matching count, limit and offset.
 */
export type LibraryResult = {
  books: Book[];
  total: number;
  limit: number;
  offset: number;
};

/**
 * Fetches and parses a JSON response.
 * @param url - API endpoint.
 * @param signal - Optional cancellation signal.
 * @returns Parsed response typed as T.
 * @throws On HTTP failure or fetch/JSON errors.
 */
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

/**
 * Retrieves a filtered library page.
 * @param search - Title substring.
 * @param format - Optional format.
 * @param limit - Page size.
 * @param offset - Result offset.
 * @param signal - Cancellation signal.
 * @param status - Reading status filter.
 * @returns Library result promise.
 */
export function getBooks(
  search = "",
  format = "",
  limit = 48,
  offset = 0,
  signal?: AbortSignal,
  status = ""
) {
  const params = new URLSearchParams({
    search,
    format,
    status,
    limit: String(limit),
    offset: String(offset),
  });

  return request<LibraryResult>(
    `/api/books?${params}`,
    signal
  );
}

/**
 * Retrieves book metadata by ID.
 * @param id - Book identifier.
 * @param signal - Optional cancellation signal.
 * @returns Book promise.
 */
export function getBook(id: string, signal?: AbortSignal) {
  return request<Book>(
    `/api/books/${encodeURIComponent(id)}`,
    signal
  );
}

/**
 * Builds a cover URL with a version token derived from modification time and size.
 * @param id - Book identifier.
 * @param modified - File modification timestamp.
 * @param size - File size in bytes.
 * @returns Relative cover URL.
 */
export function coverUrl(id: string, modified: number, size: number) {
  return `/api/books/${encodeURIComponent(id)}/cover?v=${modified}-${size}-1`;
}

/**
 * Builds the image endpoint for a page.
 * @param id - Book identifier.
 * @param page - One-based page number.
 * @returns Relative image URL.
 */
export function pageUrl(id: string, page: number) {
  return `/api/books/${encodeURIComponent(id)}/page/${page}`;
}

/**
 * Formats bytes using binary divisors with the existing MB/GB display labels.
 * @param bytes - File size.
 * @returns Formatted size string.
 */
export function formatSize(bytes: number): string {
  if (bytes >= 1073741824) {
    return `${(bytes / 1073741824).toFixed(2)} GB`;
  }

  return `${(bytes / 1048576).toFixed(1)} MB`;
}


/**
 * Saved one-based page, completion state, book ID and update timestamp.
 */
export type ReadingProgress = {
  bookId: string;
  currentPage: number;
  completed: boolean;
  updatedAt: number;
};

/**
 * Retrieves saved or default progress.
 * @param id - Book identifier.
 * @param signal - Optional cancellation signal.
 * @returns Progress promise.
 */
export function getProgress(id: string, signal?: AbortSignal) {
  return request<ReadingProgress>(
    `/api/books/${encodeURIComponent(id)}/progress`,
    signal
  );
}

/**
 * Sends progress via PUT with fetch keepalive enabled.
 * @param id - Book identifier.
 * @param currentPage - One-based page.
 * @param completed - Completion flag.
 * @returns Updated progress.
 * @throws On failed request.
 */
export async function saveProgress(
  id: string,
  currentPage: number,
  completed = false
): Promise<ReadingProgress> {
  const response = await fetch(
    `/api/books/${encodeURIComponent(id)}/progress`,
    {
      method: "PUT",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ currentPage, completed }),
      keepalive: true,
    }
  );

  if (!response.ok) {
    throw new Error(`Progress save failed: ${response.status}`);
  }

  return response.json();
}

/**
 * Extends book metadata with reading position and last-read timestamp.
 */
export type ContinueReadingBook = Book & {
  currentPage: number;
  completed: boolean;
  lastRead: number;
};

/**
 * Retrieves incomplete reading history.
 * @param limit - Maximum requested books.
 * @param signal - Optional cancellation signal.
 * @returns Reading history promise.
 */
export function getContinueReading(
  limit = 12,
  signal?: AbortSignal
) {
  return request<ContinueReadingBook[]>(
    `/api/continue-reading?limit=${limit}`,
    signal
  );
}


/**
 * Marks a book completed through POST.
 * @param id - Book identifier.
 * @returns Updated progress.
 * @throws On failed request.
 */
export async function markAsRead(id: string): Promise<ReadingProgress> {
  const response = await fetch(
    `/api/books/${encodeURIComponent(id)}/complete`,
    { method: "POST" }
  );

  if (!response.ok) {
    throw new Error(`Mark as read failed: ${response.status}`);
  }

  return response.json();
}

/**
 * Deletes saved progress through DELETE.
 * @param id - Book identifier.
 * @returns Default progress.
 * @throws On failed request.
 */
export async function markAsUnread(id: string): Promise<ReadingProgress> {
  const response = await fetch(
    `/api/books/${encodeURIComponent(id)}/progress`,
    { method: "DELETE" }
  );

  if (!response.ok) {
    throw new Error(`Mark as unread failed: ${response.status}`);
  }

  return response.json();
}


/**
 * Retrieves recently added books.
 * @param limit - Maximum requested books.
 * @param signal - Optional cancellation signal.
 * @returns Book array promise.
 */
export function getRecentlyAdded(
  limit = 12,
  signal?: AbortSignal
) {
  return request<Book[]>(
    `/api/recently-added?limit=${limit}`,
    signal
  );
}
