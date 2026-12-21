import { useEffect, useRef, useState } from "react";
import BookCard from "../components/BookCard";
import CollectionIssueNavigator from "../components/CollectionIssueNavigator";
import {
  getBook,
  getCollections,
  CollectionBackendCompatibilityError,
  type Book,
  type CollectionFilter,
  type CollectionPublisher,
  type LibraryResult,
} from "../lib/api";
import { currentAccount } from "../lib/authSession";
import {
  readUniversePreference,
  writeUniversePreference,
} from "../lib/universePreferences";
import "./collections-page.css";

type Filter = Exclude<CollectionFilter, "">;
type Status = "" | "unread" | "reading" | "completed";

type Props = {
  onOpen: (book: Book) => void;
  onProgressChange: () => void;
  refreshKey: number;
};

const PAGE_SIZE = 48;
const PREF = "collections.workspace.";

function readFilter(): Filter {
  const value = readUniversePreference(PREF + "filter");
  return value === "omnibus" || value === "confirmed"
    ? value
    : "all";
}

function readStatus(): Status {
  const value = readUniversePreference(PREF + "status");
  return value === "unread" ||
    value === "reading" ||
    value === "completed"
    ? value
    : "";
}

function readPublisher(): string {
  const value = readUniversePreference(PREF + "publisher");

  return value === "unknown" ||
    (value.startsWith("publisher:") &&
      value.length > "publisher:".length)
    ? value
    : "";
}

function readPage(): number {
  const value = Number(
    readUniversePreference(PREF + "page", "0")
  );

  return Number.isSafeInteger(value) &&
    value >= 0 &&
    value <= Math.floor(Number.MAX_SAFE_INTEGER / PAGE_SIZE)
    ? value
    : 0;
}

const filters: { value: Filter; label: string }[] = [
  { value: "all", label: "All collections" },
  { value: "omnibus", label: "Omnibuses" },
  { value: "confirmed", label: "Confirmed editions" },
];

export default function CollectionsPage(props: Props) {
  const accountId = currentAccount()?.id ?? "";

  return <CollectionsWorkspace key={accountId} {...props} />;
}

function CollectionsWorkspace({
  onOpen,
  onProgressChange,
  refreshKey,
}: Props) {
  const [search, setSearch] = useState(
    () => readUniversePreference(PREF + "search")
  );
  const [query, setQuery] = useState(search.trim());
  const [filter, setFilter] = useState<Filter>(readFilter);
  const [status, setStatus] = useState<Status>(readStatus);
  const [publisher, setPublisher] = useState(readPublisher);
  const [publisherOptions, setPublisherOptions] =
    useState<CollectionPublisher[]>([]);
  const [publisherScope, setPublisherScope] =
    useState<Filter | null>(null);
  const [page, setPage] = useState(readPage);
  const [revision, setRevision] = useState(0);

  const [editionId, setEditionId] = useState(
    () => readUniversePreference(PREF + "edition")
  );
  const [edition, setEdition] = useState<Book | null>(null);
  const [editionError, setEditionError] = useState("");
  const [editionRetry, setEditionRetry] = useState(0);
  const editionRefresh = useRef<{
    id: string;
    refreshKey: number;
    retry: number;
  } | null>(null);

  const [result, setResult] = useState<LibraryResult | null>(null);
  const [loadedIdentity, setLoadedIdentity] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const cache = useRef(
    new Map<string, {
      result: LibraryResult;
      refreshKey: number;
      revision: number;
    }>()
  );

  const gridRef = useRef<HTMLDivElement>(null);
  const returnScroll = useRef<{
    identity: string;
    position: number;
  } | null>(null);
  const pendingReturn = useRef(false);

  const identity = JSON.stringify([
    query, filter, status, publisher, page,
  ]);

  const currentResult =
    loadedIdentity === identity ? result : null;

  const totalPages = currentResult
    ? Math.max(1, Math.ceil(currentResult.total / PAGE_SIZE))
    : 1;

  useEffect(() => {
    const timer = window.setTimeout(() => {
      const next = search.trim();

      if (next !== query) {
        setQuery(next);
        setPage(0);
      }
    }, 220);

    return () => window.clearTimeout(timer);
  }, [search, query]);

  useEffect(() => {
    writeUniversePreference(PREF + "search", query);
    writeUniversePreference(PREF + "filter", filter);
    writeUniversePreference(PREF + "status", status);
    writeUniversePreference(PREF + "publisher", publisher);
    writeUniversePreference(PREF + "page", String(page));
  }, [query, filter, status, publisher, page]);

  useEffect(() => {
    writeUniversePreference(PREF + "edition", editionId);
  }, [editionId]);

  useEffect(() => {
    if (!editionId) return;

    const previous = editionRefresh.current;

    if (
      edition?.id === editionId &&
      previous?.id === editionId &&
      previous.refreshKey === refreshKey &&
      previous.retry === editionRetry
    ) return;

    const controller = new AbortController();
    setEditionError("");

    getBook(editionId, controller.signal)
      .then(book => {
        if (controller.signal.aborted) return;

        if (book.id !== editionId) {
          throw new Error("Invalid edition response");
        }

        editionRefresh.current = {
          id: editionId,
          refreshKey,
          retry: editionRetry,
        };

        setEdition(book);
      })
      .catch(() => {
        if (!controller.signal.aborted) {
          setEditionError(
            "Unable to refresh this edition. Please retry."
          );
        }
      });

    return () => controller.abort();
  }, [editionId, edition?.id, editionRetry, refreshKey]);

  useEffect(() => {
    if (editionId) return;

    const controller = new AbortController();
    const cached = cache.current.get(identity);

    setError("");

    if (cached) {
      setResult(cached.result);
      setLoadedIdentity(identity);
      setPublisherOptions(cached.result.publishers ?? []);
      setPublisherScope(filter);

      if (
        cached.refreshKey === refreshKey &&
        cached.revision === revision
      ) {
        setLoading(false);
        return;
      }
    }

    setLoading(true);

    getCollections(
      query,
      filter,
      PAGE_SIZE,
      page * PAGE_SIZE,
      controller.signal,
      status,
      "",
      publisher
    )
      .then(data => {
        if (controller.signal.aborted) return;

        if (
          !Array.isArray(data.books) ||
          !Number.isSafeInteger(data.total) ||
          data.total < 0
        ) {
          throw new Error("Invalid collection response");
        }

        const options = data.publishers ?? [];

        setPublisherOptions(options);
        setPublisherScope(filter);

        if (
          publisher &&
          !options.some(option => option.value === publisher)
        ) {
          setPublisher("");
          setPage(0);
          return;
        }

        const lastPage = Math.max(
          0,
          Math.ceil(data.total / PAGE_SIZE) - 1
        );

        if (page > lastPage) {
          setPage(lastPage);
          return;
        }

        cache.current.delete(identity);
        cache.current.set(identity, {
          result: data,
          refreshKey,
          revision,
        });

        while (cache.current.size > 12) {
          const oldest = cache.current.keys().next().value;
          if (oldest === undefined) break;
          cache.current.delete(oldest);
        }

        setResult(data);
        setLoadedIdentity(identity);
      })
      .catch((cause: unknown) => {
        if (!controller.signal.aborted) {
          if (cause instanceof CollectionBackendCompatibilityError) {
            cache.current.clear();
            setPublisherOptions([]);
            setPublisherScope(null);
            setResult(null);
            setLoadedIdentity("");
            setError(
              "Collections require an updated Hermes backend. Update the server and retry."
            );
          } else {
            setError("Unable to load collections. Please retry.");
          }
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      });

    return () => controller.abort();
  }, [
    identity,
    query,
    filter,
    status,
    publisher,
    page,
    refreshKey,
    revision,
    editionId,
  ]);

  useEffect(() => {
    if (
      editionId ||
      !pendingReturn.current ||
      !currentResult ||
      !returnScroll.current
    ) return;

    const saved = returnScroll.current;

    if (saved.identity !== identity) {
      pendingReturn.current = false;
      returnScroll.current = null;
      return;
    }

    const frame = requestAnimationFrame(() => {
      if (!gridRef.current?.getClientRects().length) return;

      const maximum = Math.max(
        0,
        document.documentElement.scrollHeight -
          window.innerHeight
      );

      window.scrollTo(0, Math.min(saved.position, maximum));

      pendingReturn.current = false;
      returnScroll.current = null;
    });

    return () => cancelAnimationFrame(frame);
  }, [editionId, identity, currentResult]);

  function openEdition(book: Book) {
    returnScroll.current = {
      identity,
      position: window.scrollY,
    };

    pendingReturn.current = false;
    editionRefresh.current = {
      id: book.id,
      refreshKey,
      retry: editionRetry,
    };
    setEditionError("");
    setEdition(book);
    setEditionId(book.id);
    window.scrollTo(0, 0);
  }

  function closeEdition() {
    pendingReturn.current = Boolean(returnScroll.current);
    editionRefresh.current = null;
    setEditionId("");
    setEdition(null);
    setEditionError("");
  }

  function changeFilter(value: Filter) {
    if (value === filter) return;
    setFilter(value);
    setPublisher("");
    setPublisherOptions([]);
    setPublisherScope(null);
    setPage(0);
  }

  function changePublisher(value: string) {
    if (value === publisher) return;
    setPublisher(value);
    setPage(0);
  }

  function changeStatus(value: Status) {
    if (value === status) return;
    setStatus(value);
    setPage(0);
  }

  const searchPending = search.trim() !== query;

  function changePage(value: number) {
    if (
      loading ||
      searchPending ||
      !Number.isSafeInteger(value) ||
      value < 0 ||
      value >= totalPages ||
      value === page
    ) return;

    setPage(value);
    window.scrollTo(0, 0);
  }

  if (editionId) {
    return (
      <section className="collections-workspace">
        {edition?.id === editionId && editionError && (
          <div className="collections-error" role="alert">
            <span>{editionError}</span>
            <button
              type="button"
              onClick={() => setEditionRetry(v => v + 1)}
            >
              Retry
            </button>
          </div>
        )}

        {edition?.id === editionId ? (
          <CollectionIssueNavigator
            key={JSON.stringify([
              edition.id,
              edition.modified,
              edition.size,
            ])}
            book={edition}
            onOpen={onOpen}
            onClose={closeEdition}
          />
        ) : (
          <div
            className="library-message"
            role={editionError ? "alert" : "status"}
          >
            <p>{editionError || "Restoring edition..."}</p>
            {editionError && (
              <button onClick={() => setEditionRetry(v => v + 1)}>
                Retry
              </button>
            )}
            <button onClick={closeEdition}>
              Back to collections
            </button>
          </div>
        )}
      </section>
    );
  }

  return (
    <section className="collections-workspace">
      <header className="collections-heading">
        <div>
          <h1>Collections</h1>
          <p>Explore your collected editions and omnibuses.</p>
        </div>
        {currentResult && (
          <span className="collections-count">
            {currentResult.total.toLocaleString()} editions
          </span>
        )}
      </header>

      <div className="collections-toolbar">
        <input
          type="search"
          aria-label="Search collections"
          placeholder="Search collections..."
          value={search}
          onChange={event => setSearch(event.target.value)}
        />

        <select
          aria-label="Collection publisher"
          value={publisher}
          onChange={event => changePublisher(event.target.value)}
        >
          <option value="">All publishers</option>

          {publisher &&
            (
              publisherScope !== filter ||
              !publisherOptions.some(option => option.value === publisher)
            ) && (
              <option value={publisher}>
                Selected publisher
              </option>
            )}

          {publisherScope === filter &&
            publisherOptions.map(option => (
              <option key={option.value} value={option.value}>
                {option.label} ({option.count.toLocaleString()})
              </option>
            ))}
        </select>

        <select
          aria-label="Collection reading status"
          value={status}
          onChange={event =>
            changeStatus(event.target.value as Status)
          }
        >
          <option value="">All reading statuses</option>
          <option value="unread">Unread</option>
          <option value="reading">Reading</option>
          <option value="completed">Completed</option>
        </select>
      </div>

      <div
        className="collections-filters"
        role="group"
        aria-label="Collection type"
      >
        {filters.map(item => (
          <button
            key={item.value}
            type="button"
            aria-pressed={filter === item.value}
            onClick={() => changeFilter(item.value)}
          >
            {item.label}
          </button>
        ))}
      </div>

      {error && (
        <div className="collections-error" role="alert">
          <span>{error}</span>
          <button onClick={() => setRevision(v => v + 1)}>
            Retry
          </button>
        </div>
      )}

      {!currentResult && !error && (
        <div className="library-message" role="status">
          Loading collections...
        </div>
      )}

      {currentResult && (
        <>
          <div className="collections-result-summary">
            <span>
              {currentResult.total > 0
                ? `${page * PAGE_SIZE + 1}-${page * PAGE_SIZE + currentResult.books.length} of ${currentResult.total}`
                : "0 editions"}
            </span>
            {loading && <span role="status">Updating...</span>}
          </div>

          {currentResult.books.length === 0 ? (
            <div className="library-message">
              No matching collected editions found.
            </div>
          ) : (
            <div
              ref={gridRef}
              className="book-grid collections-grid"
              aria-busy={loading}
            >
              {currentResult.books.map(book => (
                <div className="collections-item" key={book.id}>
                  <BookCard
                    book={book}
                    onOpen={onOpen}
                    onProgressChange={onProgressChange}
                  />
                  <button
                    type="button"
                    className="collections-view-edition"
                    onClick={() => openEdition(book)}
                  >
                    View edition
                  </button>
                </div>
              ))}
            </div>
          )}

          {totalPages > 1 && (
            <nav
              className="pagination collections-pagination"
              aria-label="Collection pages"
            >
              <button
                disabled={loading || searchPending || page === 0}
                onClick={() => changePage(page - 1)}
              >
                Previous
              </button>
              <span>Page {page + 1} of {totalPages}</span>
              <button
                disabled={loading || searchPending || page + 1 >= totalPages}
                onClick={() => changePage(page + 1)}
              >
                Next
              </button>
            </nav>
          )}
        </>
      )}
    </section>
  );
}
