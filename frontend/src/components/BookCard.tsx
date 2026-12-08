import React, { useState } from "react";
import { Book, coverUrl, formatSize } from "../lib/api";

type Props = {
  book: Book;
  onOpen: (book: Book) => void;
};

export default function BookCard({ book, onOpen }: Props) {
  const [failed, setFailed] = useState(false);
  const readable = (book.format === "cbz" || book.format === "cbr");

  return (
    <button
      className="book-card"
      onClick={() => onOpen(book)}
      title={book.title}
    >
      <div className="book-cover">
        {readable && !failed ? (
          <img
            src={coverUrl(book.id, book.modified, book.size)}
            alt={book.title}
            loading="lazy"
            decoding="async"
            onError={() => setFailed(true)}
          />
        ) : (
          <div className="cover-placeholder">
            <span>&#128214;</span>
            <strong>{book.format.toUpperCase()}</strong>
          </div>
        )}

        <span className="format-label">
          {book.format.toUpperCase()}
        </span>

        <div className="cover-overlay">
          {readable ? "Read now" : "Coming soon"}
        </div>
      </div>

      <div className="book-info">
        <h3>{book.title}</h3>
        <span>{formatSize(book.size)}</span>
      </div>
    </button>
  );
}


