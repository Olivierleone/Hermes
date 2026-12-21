import { useEffect, useRef, useState } from "react";
import { getBook, type Book } from "../lib/api";
import { useCover } from "../hooks/useCover";

export default function ReadingOrderCover({
  bookId,
  title,
  missing,
}: {
  bookId: string;
  title: string;
  missing: boolean;
}) {
  const container = useRef<HTMLDivElement>(null);
  const [visible, setVisible] = useState(false);
  const [book, setBook] = useState<Book | null>(null);

  useEffect(() => {
    const element = container.current;
    if (!element) return;

    if (typeof IntersectionObserver === "undefined") {
      setVisible(true);
      return;
    }

    const observer = new IntersectionObserver(entries => {
      if (entries.some(entry => entry.isIntersecting)) {
        setVisible(true);
        observer.disconnect();
      }
    }, {rootMargin: "150px"});

    observer.observe(element);
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    setBook(null);
    if (!visible || missing || !bookId) return;

    const controller = new AbortController();

    getBook(bookId, controller.signal)
      .then(data => {
        if (!controller.signal.aborted) setBook(data);
      })
      .catch(() => {});

    return () => controller.abort();
  }, [bookId, visible, missing]);

  const current = book?.id === bookId ? book : null;

  const cover = useCover(
    current?.id ?? "",
    current?.modified ?? "0",
    current?.size ?? 0,
    Boolean(current && !missing),
  );

  return (
    <div className="local-order-cover-shell" ref={container}>
      <div
        className="local-order-cover book-cover"
        ref={cover.containerRef}
      >
        {!missing && current && cover.state === "image" ? (
          <img
            src={cover.url}
            alt={title}
            loading="lazy"
            decoding="async"
            draggable={false}
            onError={cover.onImageError}
          />
        ) : (
          <div className="local-order-cover-placeholder">
            <svg width="32" height="36" viewBox="0 0 32 36"
              fill="none" aria-hidden="true">
              <rect x="4" y="2" width="24" height="32"
                rx="3" stroke="currentColor" strokeWidth="1.5"/>
              <path d="M9 2V34M13 12H24M13 17H24"
                stroke="currentColor" strokeWidth="1.5"/>
            </svg>
            <small>{missing
              ? "Missing issue"
              : !current && bookId
                ? "Collection artwork"
                : cover.state === "pending"
                  ? "Preparing artwork"
                  : "Artwork unavailable"}</small>
          </div>
        )}
      </div>
    </div>
  );
}
