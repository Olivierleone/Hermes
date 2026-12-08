import React, { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import LibraryPage from "./pages/LibraryPage";
import ReaderPage from "./pages/ReaderPage";
import type { Book } from "./lib/api";
import "./style.css";
import "./library.css";

function App() {
  const [selectedBook, setSelectedBook] = useState<Book | null>(null);
  const [scrollPosition, setScrollPosition] = useState(0);

  function openBook(book: Book) {
    if (book.format !== "cbz" && book.format !== "cbr") {
      alert("Support for this format is coming soon.");
      return;
    }

    setScrollPosition(window.scrollY);
    setSelectedBook(book);
  }

  function closeBook() {
    setSelectedBook(null);
  }

  useEffect(() => {
    if (!selectedBook) {
      window.scrollTo(0, scrollPosition);
    }
  }, [selectedBook, scrollPosition]);

  return (
    <>
      <div style={{ display: selectedBook ? "none" : "block" }}>
        <LibraryPage onOpen={openBook} />
      </div>

      {selectedBook && (
        <ReaderPage
          key={selectedBook.id}
          bookId={selectedBook.id}
          onBack={closeBook}
        />
      )}
    </>
  );
}

createRoot(document.getElementById("root")!).render(<App />);

