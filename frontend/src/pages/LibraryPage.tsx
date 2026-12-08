import React, { useEffect, useState } from "react";
import BookCard from "../components/BookCard";
import ContinueReading from "../components/ContinueReading";
import RecentlyAdded from "../components/RecentlyAdded";
import { Book, getBooks } from "../lib/api";

/**
 * Callbacks for opening books and changing progress, plus a refresh key.
 */
type Props = {
  onOpen: (book: Book) => void;
  refreshKey: number;
  onProgressChange: () => void;
};

/**
 * Number of books requested per library page.
 */
const PAGE_SIZE = 48;

/**
 * Coordinates home, full library and reading-history views, persisted navigation, debounced search, filters and pagination.
 * @param props - Parent callbacks and refresh trigger.
 */
export default function LibraryPage({ onOpen, refreshKey, onProgressChange }: Props) {
  const [books, setBooks] = useState<Book[]>([]);
  const [total, setTotal] = useState(0);
  const [search, setSearch] = useState(() => sessionStorage.getItem("hermes.library.search") || "");
  const [format, setFormat] = useState(() => sessionStorage.getItem("hermes.library.format") || "");
  const [status, setStatus] = useState(() => sessionStorage.getItem("hermes.library.status") || "");
  const [view, setView] = useState<"home" | "library" | "reading">(() => {
    const saved = sessionStorage.getItem("hermes.library.view");

    return saved === "library" || saved === "reading"
      ? saved
      : "home";
  });
  const [page, setPage] = useState(() => Math.max(0, parseInt(sessionStorage.getItem("hermes.library.page") || "0", 10) || 0));
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    const controller = new AbortController();

    setError("");

    if (books.length === 0) {
      setLoading(true);
    }

    const timer = window.setTimeout(async () => {
      try {
        const result = await getBooks(
          search,
          format,
          PAGE_SIZE,
          page * PAGE_SIZE,
          controller.signal,
          status
        );

        if (controller.signal.aborted) return;

        setBooks(result.books);
        setTotal(result.total);
      } catch (e) {
        if (!controller.signal.aborted) {
          setError(String(e));
        }
      } finally {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      }
    }, 200);

    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [search, format, page, refreshKey, status]);

  useEffect(() => {
    sessionStorage.setItem("hermes.library.view", view);
    sessionStorage.setItem("hermes.library.search", search);
    sessionStorage.setItem("hermes.library.format", format);
    sessionStorage.setItem("hermes.library.status", status);
    sessionStorage.setItem("hermes.library.page", String(page));
  }, [view, search, format, status, page]);

  /**
   * Returns to the home dashboard and resets library navigation filters.
   */
  function goHome() {
    setView("home");
    setSearch("");
    setFormat("");
    setStatus("");
    setPage(0);
    window.scrollTo(0, 0);
  }

  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE));

  return (
    <div className="library-shell">
      <aside className="sidebar">
        <button
          type="button"
          className="library-brand"
          onClick={goHome}
          title="Go to home"
          aria-label="Hermes home"
        >
          <span>&#9889;</span> HERMES
        </button>

        <div className="sidebar-label">LIBRARY</div>

        <button
          className={view === "home" ? "sidebar-active" : "sidebar-link"}
          onClick={goHome}
        >
          Home
        </button>

        <button
          className={view === "library" ? "sidebar-active" : "sidebar-link"}
          onClick={() => {
            setView("library");
            window.scrollTo(0, 0);
          }}
        >
          All books
        </button>

        <button
          className={view === "reading" ? "sidebar-active" : "sidebar-link"}
          onClick={() => {
            setView("reading");
            window.scrollTo(0, 0);
          }}
        >
          Continue reading
        </button>

        <div className="sidebar-bottom">
          Hermes v0.3.0
        </div>
      </aside>

      <main className="library-main">
        {view === "home" && (
          <>
            <div className="library-heading">
              <div>
                <h1>Home</h1>
                <p>Welcome to Hermes</p>
              </div>
            </div>

            <ContinueReading
              onOpen={onOpen}
              refreshKey={refreshKey}
              showEmpty
            />

            <RecentlyAdded
              onOpen={onOpen}
              onProgressChange={onProgressChange}
              refreshKey={refreshKey}
            />

            <button
              className="browse-library"
              onClick={() => setView("library")}
            >
              Browse your library
            </button>
          </>
        )}

        {view === "reading" && (
          <ContinueReading
            onOpen={onOpen}
            refreshKey={refreshKey}
            limit={100}
            showEmpty
            expanded
          />
        )}

        {view === "library" && (
          <>

        <div className="library-heading">
          <div>
            <h1>Your library</h1>
            <p>{total.toLocaleString()} books</p>
          </div>
        </div>

        <div className="library-toolbar">
          <input
            className="search-input"
            placeholder="Search your collection..."
            value={search}
            onChange={e => {
              setSearch(e.target.value);
              setPage(0);
            }}
          />

          <div className="format-filters">
            {["", "cbz", "cbr", "pdf"].map(item => (
              <button
                key={item}
                className={format === item ? "filter-active" : ""}
                onClick={() => {
                  setFormat(item);
                  setPage(0);
                }}
              >
                {item ? item.toUpperCase() : "All formats"}
              </button>
            ))}
          </div>
        </div>

        <div className="reading-status-filters format-filters">
          {[
            ["", "All statuses"],
            ["unread", "Unread"],
            ["reading", "In progress"],
            ["completed", "Completed"],
          ].map(([value, label]) => (
            <button
              key={value}
              className={status === value ? "filter-active" : ""}
              onClick={() => {
                setStatus(value);
                setPage(0);
              }}
            >
              {label}
            </button>
          ))}
        </div>

        {error ? (
          <div className="library-message">{error}</div>
        ) : loading ? (
          <div className="library-message">Loading library...</div>
        ) : books.length === 0 ? (
          <div className="library-message">No books found.</div>
        ) : (
          <div className="book-grid">
            {books.map(book => (
              <BookCard
                key={book.id}
                book={book}
                onProgressChange={onProgressChange}
                onOpen={onOpen}
              />
            ))}
          </div>
        )}

        <div className="pagination">
          <button
            disabled={page === 0 || loading}
            onClick={() => {
              setPage(p => p - 1);
              window.scrollTo(0, 0);
            }}
          >
            Previous
          </button>

          <span>Page {page + 1} of {totalPages}</span>

          <button
            disabled={page + 1 >= totalPages || loading}
            onClick={() => {
              setPage(p => p + 1);
              window.scrollTo(0, 0);
            }}
          >
            Next
          </button>
        </div>
                </>
        )}
      </main>
    </div>
  );
}
