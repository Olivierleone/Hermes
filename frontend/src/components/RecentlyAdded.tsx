import { useEffect, useState } from "react";
import { Book, getRecentlyAdded } from "../lib/api";
import BookCard from "./BookCard";

/**
 * Book opening and progress callbacks plus a refresh trigger.
 */
type Props = {
  onOpen: (book: Book) => void;
  onProgressChange: () => void;
  refreshKey: number;
};

/**
 * Fetches up to 12 recent books and renders shared book cards, loading, error or empty states. Cancels obsolete requests.
 * @param props - Parent callbacks and refresh key.
 */
export default function RecentlyAdded({
  onOpen,
  onProgressChange,
  refreshKey,
}: Props) {
  const [books, setBooks] = useState<Book[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [loaded, setLoaded] = useState(false);
  const [retryKey, setRetryKey] = useState(0);

  useEffect(() => {
    const controller = new AbortController();

    getRecentlyAdded(12, controller.signal)
      .then(result => {
        if (controller.signal.aborted) return;

        setBooks(result);
        setLoaded(true);
        setError("");
        setLoading(false);
      })
      .catch(e => {
        if (controller.signal.aborted) return;

        setError(String(e));
        setLoading(false);
      });

    return () => controller.abort();
  }, [refreshKey, retryKey]);

  return (
    <section className="recently-added">
      <div className="continue-heading">
        <h2>Recently added</h2>
        <span>{books.length} books</span>
      </div>

      {error && loaded && (
        <div className="library-message" role="status">
          Unable to refresh recently added books.{" "}
          <button
            type="button"
            className="browse-library"
            onClick={() => setRetryKey(value => value + 1)}
          >
            Retry
          </button>
        </div>
      )}

      {loading ? (
        <div className="library-message">Loading recently added...</div>
      ) : error && !loaded ? (
        <div className="library-message" role="alert">
          {error}{" "}
          <button
            type="button"
            className="browse-library"
            onClick={() => setRetryKey(value => value + 1)}
          >
            Retry
          </button>
        </div>
      ) : books.length === 0 ? (
        <div className="library-message">No books added yet.</div>
      ) : (
        <div className="book-grid">
          {books.map(book => (
            <BookCard
              key={book.id}
              book={book}
              onOpen={onOpen}
              onProgressChange={onProgressChange}
            />
          ))}
        </div>
      )}
    </section>
  );
}
