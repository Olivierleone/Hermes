import { Activity, useEffect, useState } from "react";
import { setBackgroundReading } from "./lib/backgroundActivity";
import { createRoot } from "react-dom/client";
import LibraryPage from "./pages/LibraryPage";
import ReaderPage from "./pages/ReaderPage";
import AuthGate from "./components/AuthGate";
import FavouritesProvider from "./components/FavouritesProvider";
import type { Book } from "./lib/api";
import "./style.css";
import "./library.css";
import "./themes.css";

/**
 * Coordinates library and reader views while preserving mounted library state and refreshing progress after reading.
 */
function App() {
  const [selectedBook, setSelectedBook] = useState<Book | null>(null);
  const [scrollPosition, setScrollPosition] = useState(0);
  const [refreshKey, setRefreshKey] = useState(0);

  /**
   * Opens a supported CBZ or CBR and records library scroll position.
   * @param book - Selected book.
   */
  function openBook(book: Book) {
    if (book.format !== "cbz" && book.format !== "cbr") {
      alert("Support for this format is coming soon.");
      return;
    }

    setBackgroundReading(true);
    setScrollPosition(window.scrollY);
    setSelectedBook(book);
  }

  /**
   * Returns to the library and increments its refresh key.
   */
  function closeBook() {
    setRefreshKey(key => key + 1);
    setSelectedBook(null);
    setBackgroundReading(false);
  }

  useEffect(() => {
    if (!selectedBook) {
      window.scrollTo(0, scrollPosition);
    }
  }, [selectedBook, scrollPosition]);

  return (
    <>
      <Activity mode={selectedBook ? "hidden" : "visible"}>
        <LibraryPage
          onOpen={openBook}
          refreshKey={refreshKey}
          onProgressChange={() => setRefreshKey(key => key + 1)}
        />
      </Activity>

      {selectedBook && (
        <ReaderPage
          key={`${selectedBook.id}:${selectedBook.readerEntry?.journey?.stepId ?? ""}:${selectedBook.readerEntry?.page ?? ""}`}
          onOpen={book => setSelectedBook(book)}
          bookId={selectedBook.id}
          entry={selectedBook.readerEntry}
          onBack={closeBook}
        />
      )}
    </>
  );
}

createRoot(document.getElementById("root")!).render(<AuthGate><FavouritesProvider><App /></FavouritesProvider></AuthGate>);
