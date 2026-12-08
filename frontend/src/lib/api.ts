import {
  coverRequestLimiter,
  COVER_REQUEST_TIMEOUT,
} from "./coverRequestLimiter";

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
 * @param libraryId - Optional library identifier.
 * @returns Library result promise.
 */
export function getBooks(
  search = "",
  format = "",
  limit = 48,
  offset = 0,
  signal?: AbortSignal,
  status = "",
  libraryId = ""
) {
  const params = new URLSearchParams({
    search,
    format,
    status,
    limit: String(limit),
    offset: String(offset),
  });

  if (libraryId) {
    params.set("libraryId", libraryId);
  }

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


/**
 * Supported library collection categories.
 */
export type LibraryType = "comics" | "manga" | "books" | "mixed";

/**
 * Registered library metadata and available book count.
 */
export type Library = {
  id: string;
  name: string;
  rootPath: string;
  type: LibraryType;
  bookCount: number;
  createdAt: number;
  updatedAt: number;
};

/**
 * Editable library configuration.
 * Root paths refer to directories on the Hermes server.
 */
export type LibraryInput = {
  name: string;
  rootPath: string;
  type: LibraryType;
};

/**
 * Synchronization statistics returned by a completed library scan.
 */
export type LibraryScanResult = {
  libraryId: string;
  libraryName: string;
  total: number;
  added: number;
  updated: number;
  unchanged: number;
  missing: number;
  restored: number;
  discoveryMs: number;
  syncMs: number;
  durationMs: number;
};

/**
 * Sends a library management request and preserves server error messages.
 * @param url - API endpoint.
 * @param options - Fetch request options.
 * @returns Parsed response.
 * @throws On HTTP, network or JSON errors.
 */
async function libraryRequest<T>(
  url: string,
  options?: RequestInit
): Promise<T> {
  const response = await fetch(url, options);

  if (!response.ok) {
    const body = await response.text();
    let message = body.trim();

    try {
      const parsed = JSON.parse(body);

      if (typeof parsed.error === "string") {
        message = parsed.error;
      } else if (typeof parsed.message === "string") {
        message = parsed.message;
      }
    } catch {
      // Plain-text server errors are supported.
    }

    throw new Error(
      message || `Library request failed: ${response.status}`
    );
  }

  return response.json() as Promise<T>;
}

/**
 * Retrieves all registered libraries and their available book counts.
 * @param signal - Optional cancellation signal.
 * @returns Registered libraries.
 */
export function getLibraries(
  signal?: AbortSignal
): Promise<Library[]> {
  return libraryRequest<Library[]>("/api/libraries", {
    signal,
    cache: "no-store",
  });
}

/**
 * Retrieves a registered library by its stable identifier.
 * @param id - Library identifier.
 * @param signal - Optional cancellation signal.
 * @returns Library metadata.
 */
export function getLibrary(
  id: string,
  signal?: AbortSignal
): Promise<Library> {
  return libraryRequest<Library>(
    `/api/libraries/${encodeURIComponent(id)}`,
    {
      signal,
      cache: "no-store",
    }
  );
}

/**
 * Registers a new library without automatically scanning its files.
 * @param input - Library configuration.
 * @returns Newly registered library.
 */
export function createLibrary(
  input: LibraryInput
): Promise<Library> {
  return libraryRequest<Library>("/api/libraries", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(input),
  });
}

/**
 * Updates library settings or configures an unconfigured root.
 * @param id - Library identifier.
 * @param input - Updated library configuration.
 * @returns Updated library metadata.
 */
export function configureLibrary(
  id: string,
  input: LibraryInput
): Promise<Library> {
  return libraryRequest<Library>(
    `/api/libraries/${encodeURIComponent(id)}`,
    {
      method: "PUT",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify(input),
    }
  );
}

/**
 * Starts a registered library scan and waits for synchronization results.
 * @param id - Library identifier.
 * @returns Scan statistics and timing information.
 */
export function scanLibrary(
  id: string
): Promise<LibraryScanResult> {
  return libraryRequest<LibraryScanResult>(
    `/api/libraries/${encodeURIComponent(id)}/scan`,
    {
      method: "POST",
    }
  );
}

/**
 * Availability of artwork managed by the persistent cover queue.
 */
export type CoverStatus =
  | "ready"
  | "pending"
  | "running"
  | "failed";

/**
 * Current cover availability returned by the Hermes server.
 */
export type CoverStatusResult = {
  status: CoverStatus;
};

/**
 * Requests cover availability and promotes missing artwork
 * to visible-cover priority.
 * @param id - Book identifier.
 * @param signal - Optional cancellation signal.
 * @returns Current cover generation status.
 * @throws On HTTP or invalid response errors.
 */
async function fetchCoverStatus(
  id: string,
  signal?: AbortSignal
): Promise<CoverStatusResult> {
  const response = await fetch(
    `/api/books/${encodeURIComponent(id)}/cover/status`,
    {
      method: "POST",
      signal,
      cache: "no-store",
    }
  );

  if (!response.ok) {
    throw new Error(
      `Cover status request failed: ${response.status}`
    );
  }

  const result = await response.json();

  if (
    !result ||
    !["ready", "pending", "running", "failed"].includes(
      result.status
    )
  ) {
    throw new Error("Invalid cover status response");
  }

  return result as CoverStatusResult;
}

/**
 * Persistent cover queue statistics and live scheduling state.
 */
export type CoverGenerationStats = {
  total: number;
  pending: number;
  running: number;
  completed: number;
  failed: number;
  paused: boolean;
  readerBusy: boolean;
  activeReaders: number;
};

/**
 * Retrieves current background generation statistics.
 * @param signal - Optional cancellation signal.
 * @returns Current queue and reader activity state.
 */
export function getCoverGenerationStats(
  signal?: AbortSignal
): Promise<CoverGenerationStats> {
  return libraryRequest<CoverGenerationStats>(
    "/api/covers/status",
    { signal, cache: "no-store" }
  );
}

/**
 * Pauses background cover generation.
 * Active generation jobs are allowed to finish.
 */
export function pauseCoverGeneration() {
  return libraryRequest<CoverGenerationStats>(
    "/api/covers/pause",
    { method: "POST" }
  );
}

/**
 * Resumes background cover generation.
 */
export function resumeCoverGeneration() {
  return libraryRequest<CoverGenerationStats>(
    "/api/covers/resume",
    { method: "POST" }
  );
}

/**
 * Returns failed generation jobs to the pending queue.
 * @returns Number of jobs scheduled for another attempt.
 */
export function retryCoverGeneration() {
  return libraryRequest<{ retried: number }>(
    "/api/covers/retry",
    { method: "POST" }
  );
}


/**
 * Requests cover generation status through the shared
 * concurrency limiter.
 *
 * Network timeouts begin only after a request receives
 * a concurrency slot.
 *
 * @param id - Book identifier.
 * @param signal - Optional caller cancellation signal.
 * @returns Current cover generation status.
 */
export function requestCoverStatus(
  id: string,
  signal?: AbortSignal
): Promise<CoverStatusResult> {
  return coverRequestLimiter.run(async () => {
    const controller = new AbortController();

    /**
     * Propagates caller cancellation to the network request.
     */
    const abort = () => controller.abort();

    signal?.addEventListener("abort", abort, {
      once: true,
    });

    if (signal?.aborted) {
      controller.abort();
    }

    const timer = setTimeout(
      abort,
      COVER_REQUEST_TIMEOUT
    );

    try {
      return await fetchCoverStatus(
        id,
        controller.signal
      );
    } finally {
      clearTimeout(timer);
      signal?.removeEventListener("abort", abort);
    }
  }, signal);
}
