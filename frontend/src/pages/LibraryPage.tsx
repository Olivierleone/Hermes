import React, { useEffect, useState } from "react";
import BookCard from "../components/BookCard";
import { Book, getBooks } from "../lib/api";

type Props = {
  onOpen: (book: Book) => void;
};

const PAGE_SIZE = 48;

export default function LibraryPage({ onOpen }: Props) {
  const [books, setBooks] = useState<Book[]>([]);
  const [total, setTotal] = useState(0);
  const [search, setSearch] = useState("");
  const [format, setFormat] = useState("");
  const [page, setPage] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    const controller = new AbortController();

    setLoading(true);
    setError("");

    const timer = window.setTimeout(async () => {
      try {
        const result = await getBooks(
          search,
          format,
          PAGE_SIZE,
          page * PAGE_SIZE,
          controller.signal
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
  }, [search, format, page]);

  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE));

  return (
    <div className="library-shell">
      <aside className="sidebar">
        <div className="library-brand">
          <span>&#9889;</span> HERMES
        </div>

        <div className="sidebar-label">LIBRARY</div>

        <button className="sidebar-active">All books</button>

        <div className="sidebar-bottom">
          Hermes v0.2.0
        </div>
      </aside>

      <main className="library-main">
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
      </main>
    </div>
  );
}

