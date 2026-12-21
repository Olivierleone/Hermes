import { ReactiveCoverImage } from "./ReactiveCoverImage";
import { useEffect, useState } from "react";
import {
  Book,
  ContinueReadingBook,
  getContinueReading,
  } from "../lib/api";

/**
 * Controls resume callbacks, refresh triggers, result limit, empty state and expanded layout.
 */
type Props = {
  onOpen: (book: Book) => void;
  refreshKey: number;
  limit?: number;
  showEmpty?: boolean;
  expanded?: boolean;
};

/**
 * Fetches incomplete reading history and renders resumable books with progress indicators. Cancels the request on effect cleanup.
 * @param props - Display options and opening callback.
 */
export default function ContinueReading({
  onOpen,
  refreshKey,
  limit = 12,
  showEmpty = false,
  expanded = false,
}: Props) {
  const [books, setBooks] = useState<ContinueReadingBook[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState(false);
  const [retryKey, setRetryKey] = useState(0);

  useEffect(() => {
    const controller = new AbortController();

    getContinueReading(limit, controller.signal)
      .then(result => {
        if (controller.signal.aborted) return;

        setBooks(result);
        setLoaded(true);
        setError(false);
      })
      .catch(error => {
        if (!controller.signal.aborted) {
          setError(true);
          console.error("Continue reading:", error);
        }
      });

    return () => controller.abort();
  }, [refreshKey, limit, retryKey]);

  if (!loaded) {
    if (!showEmpty) return null;

    return (
      <section className="continue-reading">
        <div className="continue-heading">
          <h2>Continue reading</h2>
        </div>
        <div className="library-message" role="status">
          {error ? (
            <>
              Unable to load reading history.{" "}
              <button
                type="button"
                className="browse-library"
                onClick={() => {
                  setError(false);
                  setRetryKey(value => value + 1);
                }}
              >
                Retry
              </button>
            </>
          ) : "Loading reading history..."}
        </div>
      </section>
    );
  }

  if (books.length === 0) {
    if (!showEmpty) return null;

    return (
      <section className="continue-reading">
        <div className="continue-heading">
          <h2>Continue reading</h2>
        </div>
        <div className="library-message">
          No comics in progress. Open a comic to start reading.
        </div>
      </section>
    );
  }

  return (
    <section className="continue-reading">
      <div className="continue-heading">
        <h2>Continue reading</h2>
        <span>{books.length} in progress</span>
      </div>

      <div className={expanded ? "continue-grid continue-expanded" : "continue-grid"}>
        {books.map(book => {
          const percent = Math.min(
            100,
            Math.round(book.currentPage / book.pageCount * 100)
          );

          return (
            <button
              key={book.id}
              className="continue-card"
              onClick={() => onOpen(book)}
            >
              <ReactiveCoverImage
                bookId={book.id}
                modified={book.modified}
                size={book.size}
                alt={book.title}
                loading="lazy"
                decoding="async"
              />

              <div className="continue-info">
                <h3>{book.title}</h3>

                <div className="continue-progress">
                  <div style={{ width: `${percent}%` }} />
                </div>

                <div className="continue-details">
                  <span>
                    Page {book.currentPage} / {book.pageCount}
                  </span>
                  <strong>{percent}%</strong>
                </div>

                <span className="continue-resume">
                  Resume reading
                </span>
              </div>
            </button>
          );
        })}
      </div>
    </section>
  );
}
