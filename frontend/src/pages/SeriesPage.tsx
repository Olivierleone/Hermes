import { useEffect, useRef, useState } from "react";
import SeriesCard from "../components/SeriesCard";
import { currentAccount, sessionEpoch } from "../lib/authSession";
import {
  getSeries,
  type Library,
  type SeriesSummary,
  type SeriesListResult,
} from "../lib/api";

/**
 * Registered libraries, refresh trigger and series navigation.
 */
type Props = {
  libraries: Library[];
  refreshKey: number;
  onOpen: (series: SeriesSummary) => void;
};

/** Number of series displayed per page. */
const PAGE_SIZE = 48;

/** Maximum number of cached series queries. */
const MAX_CACHED_QUERIES = 24;

/** Session cache retained across navigation. */
const seriesCache = new Map<string, SeriesListResult>();



/** Creates a stable key for a paginated series query. */
function seriesCacheKey(
  libraryId: string,
  search: string,
  page: number
): string {
  return JSON.stringify([
    currentAccount()?.id ?? "",
    sessionEpoch(),
    libraryId,
    search,
    page,
  ]);
}

/**
 * Displays searchable, paginated series using cached
 * responses and cancellable background refreshes.
 */
export default function SeriesPage({
  libraries,
  refreshKey,
  onOpen,
}: Props) {
  const [libraryId, setLibraryId] = useState("");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(0);
  const initialCache = seriesCache.get(seriesCacheKey("", "", 0));

  const [series, setSeries] = useState<SeriesSummary[]>(
    () => initialCache?.series ?? []
  );
  const [total, setTotal] = useState(
    () => initialCache?.total ?? 0
  );
  const [loading, setLoading] = useState(
    () => !initialCache
  );
  const [error, setError] = useState("");
  const [retryKey, setRetryKey] = useState(0);



  const previousSearch = useRef("");

  // Keep cached series visible while updated progress
  // is retrieved from the server.

  // Reset filters if a registered library disappears.
  useEffect(() => {
    if (
      libraryId &&
      !libraries.some(item => item.id === libraryId)
    ) {
      applyCachedQuery("", search, 0);
      setLibraryId("");
      setPage(0);
    }
  }, [libraries, libraryId]);

  // Load cached results immediately and refresh from SQLite.
  useEffect(() => {
    const controller = new AbortController();
    const key = seriesCacheKey(libraryId, search, page);
    const cached = seriesCache.get(key);

    const searchChanged = previousSearch.current !== search;
    previousSearch.current = search;

    setError("");

    if (cached) {
      setSeries(cached.series);
      setTotal(cached.total);
      setLoading(false);
    } else {
      setSeries([]);
      setTotal(0);
      setLoading(true);
    }

    const timer = window.setTimeout(async () => {
      try {
        const result = await getSeries(
          libraryId,
          search,
          PAGE_SIZE,
          page * PAGE_SIZE,
          controller.signal
        );

        if (controller.signal.aborted) return;

        const lastPage = Math.max(
          0,
          Math.ceil(result.total / PAGE_SIZE) - 1
        );

        if (page > lastPage) {
          applyCachedQuery(libraryId, search, lastPage);
          setPage(lastPage);
          return;
        }

        seriesCache.delete(key);
        seriesCache.set(key, result);

        if (seriesCache.size > MAX_CACHED_QUERIES) {
          const oldest = seriesCache.keys().next().value;

          if (oldest !== undefined) {
            seriesCache.delete(oldest);
          }
        }

        setSeries(result.series);
        setTotal(result.total);
        setLoading(false);
      } catch (err) {
        if (!controller.signal.aborted) {
          setError(String(err));
          setLoading(false);
        }
      }
    }, searchChanged && search ? 200 : 0);

    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [libraryId, search, page, refreshKey, retryKey]);

  const totalPages = Math.max(
    1,
    Math.ceil(total / PAGE_SIZE)
  );

  /**
   * Changes the selected library and resets pagination.
   */
  function applyCachedQuery(
    nextLibrary: string,
    nextSearch: string,
    nextPage: number
  ) {
    const cached = seriesCache.get(
      seriesCacheKey(nextLibrary, nextSearch, nextPage)
    );

    setError("");
    setSeries(cached?.series ?? []);
    setTotal(cached?.total ?? 0);
    setLoading(!cached);
  }

  function selectLibrary(id: string) {
    if (libraryId === id) return;

    applyCachedQuery(id, search, 0);
    setLibraryId(id);
    setPage(0);
  }

  /**
   * Navigates between series pages.
   */
  function changePage(nextPage: number) {
    if (
      loading ||
      nextPage < 0 ||
      nextPage >= totalPages ||
      nextPage === page
    ) return;

    applyCachedQuery(libraryId, search, nextPage);
    setPage(nextPage);
    window.scrollTo(0, 0);
  }

  return (
    <>
      <div className="library-heading">
        <div>
          <h1>Series</h1>
          <p>{total.toLocaleString()} series</p>
        </div>
      </div>

      <div className="library-toolbar series-toolbar">
        <div className="series-search-row">
        <input
          className="search-input"
          aria-label="Search series"
          placeholder="Search series..."
          value={search}
          onChange={event => {
            const nextSearch = event.target.value;
            if (nextSearch === search) return;

            applyCachedQuery(libraryId, nextSearch, 0);
            setSearch(nextSearch);
            setPage(0);
          }}
        />

          <button
            type="button"
            className="browse-library series-refresh"
            onClick={() => setRetryKey(value => value + 1)}
          >
            Refresh
          </button>
        </div>

        <div className="format-filters">
          <button
            className={!libraryId ? "filter-active" : ""}
            onClick={() => selectLibrary("")}
          >
            All libraries
          </button>

          {libraries.map(library => (
            <button
              key={library.id}
              className={
                libraryId === library.id
                  ? "filter-active"
                  : ""
              }
              onClick={() => selectLibrary(library.id)}
            >
              {library.name}
            </button>
          ))}
        </div>
      </div>

      {error && seriesCache.has(seriesCacheKey(libraryId, search, page)) && (
        <div className="series-refresh-error" role="status">
          Unable to refresh series. Showing cached results.
          {" "}
          <button
            type="button"
            className="browse-library"
            onClick={() => setRetryKey(value => value + 1)}
          >
            Retry
          </button>
        </div>
      )}

      {error && !seriesCache.has(seriesCacheKey(libraryId, search, page)) ? (
        <div className="library-message" role="alert">
          <p>{error}</p>
          <button
            className="browse-library"
            onClick={() => setRetryKey(value => value + 1)}
          >
            Retry
          </button>
        </div>
      ) : loading ? (
        <div className="library-message">
          Loading series...
        </div>
      ) : series.length === 0 ? (
        <div className="library-message">
          {search
            ? "No matching series found."
            : "No series found. Metadata extraction may still be running."}
        </div>
      ) : (
        <div className="book-grid">
          {series.map(item => (
            <SeriesCard
              key={item.id}
              series={item}
              onOpen={onOpen}
            />
          ))}
        </div>
      )}

      <div className="pagination">
        <button
          disabled={page === 0 || loading}
          onClick={() => changePage(page - 1)}
        >
          Previous
        </button>

        <span>Page {page + 1} of {totalPages}</span>

        <button
          disabled={page + 1 >= totalPages || loading}
          onClick={() => changePage(page + 1)}
        >
          Next
        </button>
      </div>
    </>
  );
}
