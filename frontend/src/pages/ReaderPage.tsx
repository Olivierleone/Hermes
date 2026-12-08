import React, { useEffect, useRef, useState } from "react";
import { getBook, pageUrl } from "../lib/api";
import "../style.css";

type Book = {
  name: string;
  pages: number;
};

export default function ReaderPage({ bookId, onBack }: { bookId: string; onBack: () => void }) {
  const [book, setBook] = useState<Book | null>(null);
  const [page, setPage] = useState(1);
  const [image, setImage] = useState({ page: 0, url: "" });
  const [error, setError] = useState("");
  const [zoom, setZoom] = useState(100);
  const [milliseconds, setMilliseconds] = useState(0);
  const [cached, setCached] = useState(false);
  const [fit, setFit] = useState<"height" | "width">("height");

  const cache = useRef(new Map<number, string>());

  useEffect(() => {
    getBook(bookId)
      .then(data => setBook({ name: data.title, pages: data.pageCount }))
      .catch(e => setError(e.message));

    const pages = cache.current;

    return () => {
      pages.forEach(url => URL.revokeObjectURL(url));
      pages.clear();
    };
  }, []);

  function navigate(next: number) {
    if (!book) return;
    setPage(Math.max(1, Math.min(book.pages, next)));
  }

  useEffect(() => {
    if (!book) return;

    const controller = new AbortController();
    const signal = controller.signal;
    const start = performance.now();

    setError("");

    const wanted = [
      page,
      page + 1,
      page + 2,
      page + 3,
      page + 4,
      page + 5,
      page - 1,
      page - 2,
    ].filter(p => p >= 1 && p <= book.pages);

    for (const [key, url] of cache.current) {
      if (!wanted.includes(key)) {
        URL.revokeObjectURL(url);
        cache.current.delete(key);
      }
    }

    async function load(target: number) {
      const existing = cache.current.get(target);

      if (existing) return existing;

      const response = await fetch(pageUrl(bookId, target), { signal });

      if (!response.ok) {
        throw new Error(`Unable to load page ${target}`);
      }

      const blob = await response.blob();

      if (signal.aborted) {
        throw new Error("Cancelled");
      }

      const url = URL.createObjectURL(blob);
      cache.current.set(target, url);

      return url;
    }

    async function prepare() {
      try {
        const hit = cache.current.has(page);
        const url = await load(page);

        if (signal.aborted) return;

        setImage({ page, url });
        setCached(hit);
        setMilliseconds(performance.now() - start);

        const queue = wanted.slice(1);

        async function worker() {
          while (!signal.aborted && queue.length) {
            const next = queue.shift()!;

            try {
              await load(next);
            } catch {
              // A failed prefetch must not interrupt reading.
            }
          }
        }

        await Promise.all([worker(), worker()]);
      } catch (e) {
        if (!signal.aborted) {
          setError(String(e));
        }
      }
    }

    void prepare();

    return () => controller.abort();
  }, [book, page]);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.target instanceof HTMLInputElement) return;

      if (e.key === "ArrowRight") navigate(page + 1);
      if (e.key === "ArrowLeft") navigate(page - 1);
      if (e.key.toLowerCase() === "f") toggleFullscreen();
    }

    window.addEventListener("keydown", onKey);

    return () => window.removeEventListener("keydown", onKey);
  }, [book, page]);

  function toggleFullscreen() {
    if (document.fullscreenElement) {
      void document.exitFullscreen();
    } else {
      void document.documentElement.requestFullscreen();
    }
  }

  return (
    <div className="app">
      <header><button onClick={onBack}>Back to library</button>
        <div className="brand">
          <span className="bolt">&#9889;</span>
          HERMES
        </div>

        <div className="book-title">
          {book?.name.replace(/\.cbz$/i, "") || "Connecting..."}
        </div>

        <button onClick={toggleFullscreen}>Fullscreen</button>
      </header>

      <main className="reader">
        {error ? (
          <div className="loading">{error}</div>
        ) : image.page !== page ? (
          <div className="loading">Loading page {page}...</div>
        ) : (
          <img
            src={image.url}
            alt={`Comic page ${page}`}
            className={`comic fit-${fit}`}
            style={{
              maxWidth: fit === "width" ? `${zoom}%` : undefined,
              height: fit === "height" ? `${zoom}%` : undefined,
            }}
          />
        )}
      </main>

      <footer>
        <div className="controls">
          <button onClick={() => navigate(page - 1)}
            disabled={page <= 1}>Previous</button>

          <span>{page} / {book?.pages || 0}</span>

          <button onClick={() => navigate(page + 1)}
            disabled={!book || page >= book.pages}>Next</button>

          <button onClick={() => setZoom(z => Math.max(50, z - 25))}>
            -
          </button>

          <span>{zoom}%</span>

          <button onClick={() => setZoom(z => Math.min(300, z + 25))}>
            +
          </button>

          <button onClick={() => setFit(f => f === "height" ? "width" : "height")}>
            Fit {fit}
          </button>
        </div>

        <input
          type="range"
          min={1}
          max={book?.pages || 1}
          value={page}
          onChange={e => navigate(Number(e.target.value))}
        />

        <div className="status">
          <span className="dot" />
          {cached ? "Cache hit" : "Direct streaming"}
          {" | "}
          {milliseconds.toFixed(2)} ms image data ready
        </div>
      </footer>
    </div>
  );
}



