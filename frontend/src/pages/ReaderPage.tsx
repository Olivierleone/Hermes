import { ReaderProgressQueue } from "../lib/readerProgressQueue";
import { authFetch, sessionEpoch } from "../lib/authSession";
import HermesLogo from "../components/HermesLogo";
import { useEffect, useRef, useState } from "react";
import { getBook, pageUrl, getProgress, saveProgress } from "../lib/api";
import ReaderSettings from "../components/ReaderSettings";
import JourneyReaderBar from "../components/JourneyReaderBar";
import { saveJourneyResume } from "../lib/journeyApi";
import VerticalReader from "../components/VerticalReader";
import {
  loadReaderPreferences,
  saveReaderPreferences,
} from "../lib/readerPreferences";
import {
  getSpread,
  nextSpread,
  previousSpread,
  visualOrder,
} from "../lib/readerLayout";
import {
  inspectPage,
  resolveSpread,
  type PageDimensions,
} from "../lib/readerDimensions";
import type { ReaderEntry } from "../lib/api";
import { resolveReaderEntry } from "../lib/readerEntry";
import { resolveReaderGesture } from "../lib/readerGesture";
import type { TouchEvent as ReactTouchEvent } from "react";

import "../style.css";

/**
 * Reader-local book title and total page count.
 */
type Book = {
  name: string;
  pages: number;
};

/**
 * Coordinates image retrieval, fixed and adaptive spreads, vertical mode, navigation, progress persistence and fullscreen controls.
 * @param props - Book identifier and return callback.
 */
export default function ReaderPage({
  bookId,
  onBack,
  entry,
  onOpen,
}: {
  bookId: string;
  onBack: () => void;
  entry?: ReaderEntry;
  onOpen?: (book: import("../lib/api").Book) => void;
}) {
  const [book, setBook] = useState<Book | null>(null);
  const [page, setPage] = useState(1);
  const [sliderPage, setSliderPage] = useState<number | null>(null);

  /**
   * Clears adaptive navigation history and commits the slider preview.
   * @param target - Requested page.
   */
  function commitSlider(target: number) {
    spreadHistory.current.clear();
    setSliderPage(null);
    navigate(target);
  }
  const [image, setImage] = useState<{
    key: string;
    pages: { page: number; url: string }[];
  }>({ key: "", pages: [] });

  const [loadedPages, setLoadedPages] = useState<number[]>([]);
  const [error, setError] = useState("");
  const [retryRevision, setRetryRevision] = useState(0);

  function retryPages() {
    if (!book) return;

    for (const [number, url] of cache.current) {
      URL.revokeObjectURL(url);
      cache.current.delete(number);
    }

    dimensions.current.clear();
    setLoadedPages([]);
    setImage({ key: "", pages: [] });
    setError("");
    setRetryRevision(value => value + 1);
  }
  const [preferences, setPreferences] = useState(loadReaderPreferences);
  const [settingsOpen, setSettingsOpen] = useState(false);

  useEffect(() => {
    if (!settingsOpen) return;

    function dismissSettings(event: PointerEvent) {
      if (!(event.target instanceof Element)) return;

      if (event.target.closest(
        ".reader-settings-panel, [data-reader-settings-toggle]"
      )) return;

      setSettingsOpen(false);
    }

    document.addEventListener("pointerdown", dismissSettings, true);

    return () => {
      document.removeEventListener("pointerdown", dismissSettings, true);
    };
  }, [settingsOpen]);
  const [fullscreen, setFullscreen] = useState(false);
  const [immersive, setImmersive] = useState(false);
  const touchGesture = useRef<{
    id: number;
    x: number;
    y: number;
    time: number;
    multitouch: boolean;
    page: number;
    overflow: boolean;
    zoom: number;
    vertical: boolean;
    direction: "ltr" | "rtl";
  } | null>(null);

  useEffect(() => {
    /**
     * Synchronizes fullscreen and immersive state with the browser fullscreen element.
     */
    function syncFullscreen() {
      const active = !!document.fullscreenElement;
      setFullscreen(active);
      setImmersive(active);
    }

    document.addEventListener("fullscreenchange", syncFullscreen);

    return () => {
      document.removeEventListener("fullscreenchange", syncFullscreen);

      if (document.fullscreenElement) {
        if (typeof document.exitFullscreen === "function") {
          void document.exitFullscreen().catch(console.error);
        }
      }
    };
  }, []);

  useEffect(() => {
    if (!fullscreen) return;

    if (settingsOpen) {
      setImmersive(false);
      return;
    }

    let timer: number;

    /**
     * Shows reader controls and restarts the three-second immersive timeout.
     */
    function revealControls() {
      setImmersive(false);
      window.clearTimeout(timer);

      timer = window.setTimeout(() => {
        if (
          document.activeElement instanceof Element &&
          document.activeElement.closest(
            ".app > header, .app > footer, .reader-settings-panel"
          )
        ) return;

        if (
          document.querySelector(
            ".app > header:hover, .app > footer:hover"
          )
        ) return;

        setImmersive(true);
      }, 3000);
    }

    revealControls();

    window.addEventListener("pointermove", revealControls);
    window.addEventListener("pointerdown", revealControls);

    return () => {
      window.clearTimeout(timer);
      window.removeEventListener("pointermove", revealControls);
      window.removeEventListener("pointerdown", revealControls);
    };
  }, [fullscreen, settingsOpen]);

  const vertical = preferences.layout === "vertical";
  const [verticalStart, setVerticalStart] = useState<number | null>(null);
  const [verticalNavigation, setVerticalNavigation] = useState<{
    page: number;
    sequence: number;
  } | null>(null);

  const zoom = preferences.zoom;
  const fit = preferences.fit;

  useEffect(() => {
    saveReaderPreferences(preferences);
  }, [preferences]);
  const [milliseconds, setMilliseconds] = useState(0);
  const [cached, setCached] = useState(false);


  const cache = useRef(new Map<number, string>());
  const dimensions = useRef(new Map<number, PageDimensions>());
  const [, setDimensionVersion] = useState(0);
  const spreadHistory = useRef(new Map<number, number>());

  const adaptive =
    preferences.layout === "double" &&
    preferences.landscapeDetection;

  const spread = book
    ? adaptive
      ? resolveSpread(
          page,
          book.pages,
          dimensions.current,
          preferences.coverFirst
        )
      : getSpread(page, book.pages, preferences)
    : [];

  const dimensionsReady = !adaptive || (
    dimensions.current.has(page) &&
    (
      page >= (book?.pages || 0) ||
      (preferences.coverFirst && page === 1) ||
      dimensions.current.has(page + 1)
    )
  );

  const spreadKey = spread.join("-");
  const lastPage = spread[spread.length - 1] || page;
  const firstPage = spread[0] || page;

  const [slowTransition, setSlowTransition] = useState(false);
  const [showInitialLoading, setShowInitialLoading] = useState(false);

  // HERMES_V7_READER_INITIAL_LOADING
  useEffect(() => {
    if (error || (book && (vertical || image.pages.length > 0))) {
      setShowInitialLoading(false);
      return;
    }

    const timer = window.setTimeout(() => {
      setShowInitialLoading(true);
    }, 250);

    return () => window.clearTimeout(timer);
  }, [book, vertical, image.pages.length, error]);

  useEffect(() => {
    setSlowTransition(false);

    if (vertical || !image.pages.length ||
        (dimensionsReady && image.key === spreadKey)) return;

    const timer = window.setTimeout(() => {
      setSlowTransition(true);
    }, 250);

    return () => window.clearTimeout(timer);
  }, [vertical, image.key, spreadKey, dimensionsReady, page]);

  useEffect(() => {
    const controller = new AbortController();

    Promise.all([
      getBook(bookId, controller.signal),
      getProgress(bookId, controller.signal),
    ])
      .then(([data, progress]) => {
        if (controller.signal.aborted) return;

        const initialPage = resolveReaderEntry(
          data, progress, entry,
        );

        setPage(initialPage);

        if (entry) {
          setVerticalStart(initialPage);
        }

        setBook({
          name: data.title,
          pages: data.pageCount,
        });
      })
      .catch(e => {
        if (!controller.signal.aborted) {
          setError(e.message);
        }
      });

    const pages = cache.current;

    return () => {
      controller.abort();
      pages.forEach(url => URL.revokeObjectURL(url));
      pages.clear();
    };
  }, []);

  const [saveStatus, setSaveStatus] = useState("");
  const [displayedPage, setDisplayedPage] = useState(0);
  const displayedStart = useRef(0);
  const saveQueue = useRef(new ReaderProgressQueue());

  // HERMES_PROGRESS_QUEUE_V2
  const progressTimer = useRef<number | undefined>(undefined);
  const progressRevision = useRef(0);

  const leavingReader = useRef(false);
  const readerMounted = useRef(true);

  useEffect(() => {
    readerMounted.current = true;

    return () => {
      readerMounted.current = false;
      progressRevision.current++;
      window.clearTimeout(progressTimer.current);
    };
  }, []);

  function cancelAutomaticSave() {
    window.clearTimeout(progressTimer.current);
    progressTimer.current = undefined;
    progressRevision.current++;
  }
  const readingSession = useRef(sessionEpoch());

  /**
   * Serializes progress writes through the promise queue.
   * @param target - Saved one-based page.
   * @param completed - Completion flag.
   */
  function queueProgress(target: number, completed: boolean) {
    if (
      !Number.isSafeInteger(target) ||
      target < 1 ||
      !book ||
      target > book.pages
    ) {
      return Promise.reject(new Error("Invalid reading position"));
    }

    const generation = readingSession.current;
    const journey = entry?.journey;
    const completion = journey ? false : completed;
    const key = JSON.stringify([
      bookId,
      target,
      completion,
      journey?.id,
      journey?.stepId,
      entry?.sourceModified,
      entry?.sourceSize,
    ]);

    return saveQueue.current.enqueue(
      key,
      async () => {
        await saveProgress(bookId, target, completion);

        if (generation !== sessionEpoch()) {
          throw new DOMException("Session changed", "AbortError");
        }

        if (
          journey &&
          target >= journey.start &&
          (journey.end === null || target <= journey.end)
        ) {
          await saveJourneyResume(
            journey.id,
            journey.stepId,
            bookId,
            target,
            entry!.sourceModified,
            entry!.sourceSize
          );
        }
      },
      () => generation === sessionEpoch()
    );
  }

  useEffect(() => {
    cancelAutomaticSave();

    if (
      leavingReader.current ||
      !book ||
      displayedPage < 1
    ) return;

    if (
      !vertical &&
      (
        error ||
        !dimensionsReady ||
        displayedPage !== lastPage ||
        image.key !== spreadKey ||
        !spread.every(p => loadedPages.includes(p))
      )
    ) return;

    const target = displayedStart.current || displayedPage;
    const completed = displayedPage === book.pages;
    const revision = progressRevision.current;

    setSaveStatus("Saving...");

    progressTimer.current = window.setTimeout(() => {
      progressTimer.current = undefined;

      if (
        leavingReader.current ||
        revision !== progressRevision.current
      ) return;

      queueProgress(target, completed).then(
        () => {
          if (
            readerMounted.current &&
            revision === progressRevision.current &&
            readingSession.current === sessionEpoch()
          ) {
            setSaveStatus("Progress saved");
          }
        },
        () => {
          if (
            readerMounted.current &&
            revision === progressRevision.current &&
            readingSession.current === sessionEpoch()
          ) {
            setSaveStatus("Progress not saved");
          }
        }
      );
    }, 500);

    return cancelAutomaticSave;
  }, [
    book,
    spreadKey,
    displayedPage,
    loadedPages,
    image.key,
    dimensionsReady,
    vertical,
    error,
  ]);

  /**
   * Flush the last displayed position before leaving the reader.
   */
async function returnToLibrary() {
    if (leavingReader.current) return;

    leavingReader.current = true;
    cancelAutomaticSave();
    if (book && displayedPage > 0) {
      try {
        await queueProgress(
          displayedStart.current || displayedPage,
          displayedPage === book.pages
        );
      } catch {
        leavingReader.current = false;
        setSaveStatus("Unable to save progress. Please retry.");
        return;
      }
    }

    setImmersive(false);
    setSettingsOpen(false);

    if (document.fullscreenElement) {
      if (typeof document.exitFullscreen === "function") {
        await document.exitFullscreen().catch(console.error);
      }
    }

    onBack();
  }

  useEffect(() => {
    if (
      !error && !vertical && dimensionsReady && image.key === spreadKey &&
      spread.length > 0 &&
      spread.every(p => loadedPages.includes(p))
    ) {
      if (leavingReader.current) return;
      displayedStart.current = firstPage;
      setDisplayedPage(lastPage);
    }
  }, [image.key, spreadKey, loadedPages, lastPage, dimensionsReady, vertical, error]);

  /**
   * Advances through the current fixed or adaptive spread, remembering adaptive transitions.
   */
  function navigateForward() {
    if (!book) return;

    if (vertical) {
      navigate(page + 1);
      return;
    }
    if (adaptive) {
      if (!dimensionsReady) return;

      const next = lastPage + 1;

      if (next <= book.pages) {
        spreadHistory.current.set(next, firstPage);
        navigate(next);
      }

      return;
    }

    navigate(nextSpread(page, book.pages, preferences));
  }

  /**
   * Moves to the previous spread, using recorded adaptive transitions when available.
   */
  function navigateBackward() {
    if (!book) return;

    if (vertical) {
      navigate(page - 1);
      return;
    }
    if (adaptive) {
      const previous = spreadHistory.current.get(firstPage);
      if (previous !== undefined) {
        navigate(previous);
        return;
      }

      const last = firstPage - 1;

      if (last <= 1) {
        navigate(1);
        return;
      }

      const candidate = last - 1;

      const pair = resolveSpread(
        candidate,
        book.pages,
        dimensions.current,
        preferences.coverFirst
      );

      const target = pair.includes(last)
        ? candidate
        : last;

      spreadHistory.current.set(firstPage, target);
      navigate(target);
      return;
    }

    navigate(previousSpread(page, book.pages, preferences));
  }

  /**
   * Changes the active page within book boundaries and updates the vertical start when needed.
   * @param next - Requested page.
   */
  function navigate(next: number) {
    if (!book) return;
    const target = Math.max(1, Math.min(book.pages, next));
    setPage(target);

    if (vertical) {
      setVerticalNavigation(previous => ({
        page: target,
        sequence: (previous?.sequence ?? 0) + 1,
      }));
    }
  }

  useEffect(() => {
    if (!book || vertical) return;

    const controller = new AbortController();
    const signal = controller.signal;
    const start = performance.now();

    setError("");

    const wanted = [
      ...new Set([
        ...spread,
        lastPage + 1,
        lastPage + 2,
        lastPage + 3,
        lastPage + 4,
        firstPage - 1,
        firstPage - 2,
      ])
    ].filter(p => p >= 1 && p <= book.pages);

    const displayedURLs = new Set(image.pages.map(item => item.url));

    for (const [key, url] of cache.current) {
      if (!wanted.includes(key) && !displayedURLs.has(url)) {
        URL.revokeObjectURL(url);
        cache.current.delete(key);
      }
    }

    /**
     * Fetches a page image or reuses its cached object URL and records dimensions when applicable.
     * @param target - One-based page.
     */
    async function load(target: number) {
      const existing = cache.current.get(target);

      if (existing) {
        if (adaptive && !dimensions.current.has(target)) {
          const size = await inspectPage(existing).catch(error => {
            if (cache.current.get(target) === existing) {
              cache.current.delete(target);
              URL.revokeObjectURL(existing);
            }
            throw error;
          });

          if (!signal.aborted) {
            dimensions.current.set(target, size);
            setDimensionVersion(v => v + 1);
          }
        }

        return existing;
      }

      const response = await authFetch(pageUrl(bookId, target), { signal });

      if (!response.ok) {
        throw new Error(`Unable to load page ${target}`);
      }

      const blob = await response.blob();

      if (signal.aborted) {
        throw new Error("Cancelled");
      }

      if (!blob.size) {
        throw new Error(`Page ${target} returned no image data`);
      }

      const url = URL.createObjectURL(blob);
      cache.current.set(target, url);

      if (adaptive && !dimensions.current.has(target)) {
        const size = await inspectPage(url).catch(error => {
          if (cache.current.get(target) === url) {
            cache.current.delete(target);
            URL.revokeObjectURL(url);
          }
          throw error;
        });

        if (!signal.aborted) {
          dimensions.current.set(target, size);
          setDimensionVersion(v => v + 1);
        }
      }

      return url;
    }

    /**
     * Prepares nearby page images using concurrent workers and the current effect cancellation signal.
     */
    async function prepare() {
      try {
        const hit = spread.every(p => cache.current.has(p));

        const images = await Promise.all(
          spread.map(async p => ({
            page: p,
            url: await load(p),
          }))
        );

        if (signal.aborted) return;

        if (dimensionsReady) {
          const decoded = images.map(item => {
            const next = new Image();
            next.src = item.url;
            return next;
          });

          await Promise.all(decoded.map(async (next, index) => {
            try {
              await next.decode();
            } catch {
              const item = images[index];

              if (cache.current.get(item.page) === item.url) {
                cache.current.delete(item.page);
                URL.revokeObjectURL(item.url);
              }

              throw new Error(`Unable to decode page ${item.page}`);
            }
          }));

          if (signal.aborted || readingSession.current !== sessionEpoch()) {
            return;
          }

          if (image.key !== spreadKey) {
            setLoadedPages([]);
          }

          setImage({ key: spreadKey, pages: images });
          setCached(hit);
          setMilliseconds(performance.now() - start);
        }

        const queue = wanted.filter(p => !spread.includes(p));

        /**
         * Consumes pending prefetch targets until exhausted or cancelled.
         */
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
  }, [book, page, spreadKey, adaptive, dimensionsReady, vertical, retryRevision]);

  useEffect(() => {
    if (!book || vertical || image.key !== spreadKey || !dimensionsReady) return;

    const retained = new Set([
      ...spread,
      lastPage + 1,
      lastPage + 2,
      lastPage + 3,
      lastPage + 4,
      firstPage - 1,
      firstPage - 2,
    ]);

    for (const [number, url] of cache.current) {
      if (!retained.has(number)) {
        URL.revokeObjectURL(url);
        cache.current.delete(number);
      }
    }
  }, [image, book, spreadKey, dimensionsReady, vertical]);

  useEffect(() => {
    /**
     * Handles reader keyboard navigation and fullscreen controls while respecting focused form fields.
     * @param e - Keyboard event.
     */
    function onKey(e: KeyboardEvent) {

      if (e.key === "Escape") {
        setSettingsOpen(false);
        setImmersive(false);
        return;
      }

      if (
        settingsOpen &&
        (e.key === "ArrowLeft" || e.key === "ArrowRight") &&
        e.target instanceof HTMLButtonElement &&
        e.target.closest(
          ".reader-settings-panel, [data-reader-settings-toggle]"
        )
      ) {
        e.preventDefault();

        const direction = preferences.direction === "rtl" ? -1 : 1;

        if (e.key === "ArrowRight") {
          direction === 1 ? navigateForward() : navigateBackward();
        } else {
          direction === 1 ? navigateBackward() : navigateForward();
        }

        return;
      }
      if (
        e.defaultPrevented ||
        e.ctrlKey || e.metaKey || e.altKey || e.shiftKey ||
        e.isComposing ||
        (e.target instanceof Element &&
          Boolean(e.target.closest(
            "button, textarea, a, [contenteditable], [role='button'], [role='slider']"
          ))) ||
        e.target instanceof HTMLInputElement ||
        e.target instanceof HTMLSelectElement
      ) return;





      if (e.key === "ArrowRight" || e.key === "ArrowLeft") {
        e.preventDefault();
      }

      if (
        settingsOpen &&
        e.key !== "ArrowLeft" &&
        e.key !== "ArrowRight"
      ) return;

      const direction = preferences.direction === "rtl" ? -1 : 1;

      if (e.key === "ArrowRight") direction === 1 ? navigateForward() : navigateBackward();
      if (e.key === "ArrowLeft") direction === 1 ? navigateBackward() : navigateForward();
      if (e.key.toLowerCase() === "f") toggleFullscreen();
      if (e.key.toLowerCase() === "h") {
        setImmersive(value => !value);
      }
    }

    window.addEventListener("keydown", onKey);

    return () => window.removeEventListener("keydown", onKey);
  }, [book, page, preferences, settingsOpen, spreadKey, dimensionsReady]);

  /**
   * Requests fullscreen for the application container or exits existing fullscreen.
   */
  function handleTouchStart(e: ReactTouchEvent<HTMLElement>) {
    if (e.touches.length !== 1) {
      if (touchGesture.current) {
        touchGesture.current.multitouch = true;
      }
      return;
    }

    if (
      settingsOpen ||
      (e.target instanceof Element &&
        e.target.closest(
          "button, input, select, textarea, a, [contenteditable]"
        ))
    ) {
      touchGesture.current = null;
      return;
    }

    const touch = e.touches[0];
    const surface = e.currentTarget;

    touchGesture.current = {
      id: touch.identifier,
      x: touch.clientX,
      y: touch.clientY,
      time: performance.now(),
      multitouch: false,
      page,
      overflow: surface.scrollWidth > surface.clientWidth + 2,
      zoom,
      vertical,
      direction: preferences.direction,
    };
  }

  function handleTouchMove(e: ReactTouchEvent<HTMLElement>) {
    if (touchGesture.current && e.touches.length > 1) {
      touchGesture.current.multitouch = true;
    }
  }

  function handleTouchEnd(e: ReactTouchEvent<HTMLElement>) {
    const start = touchGesture.current;
    touchGesture.current = null;

    if (
      !start ||
      e.touches.length !== 0 ||
      start.page !== page ||
      start.zoom !== zoom ||
      start.vertical !== vertical ||
      start.direction !== preferences.direction ||
      settingsOpen
    ) return;

    const touch = Array.from(e.changedTouches).find(
      item => item.identifier === start.id
    );

    if (!touch) return;

    const surface = e.currentTarget;

    const action = resolveReaderGesture({
      dx: touch.clientX - start.x,
      dy: touch.clientY - start.y,
      duration: performance.now() - start.time,
      multitouch: start.multitouch,
      zoom,
      vertical,
      overflow: start.overflow ||
        surface.scrollWidth > surface.clientWidth + 2,
      direction: preferences.direction,
    });

    if (action === "tap") {
      setImmersive(false);
      return;
    }

    if (
      !book ||
      error ||
      !dimensionsReady ||
      image.key !== spreadKey ||
      !spread.every(p => loadedPages.includes(p))
    ) return;

    if (action === "forward" && lastPage < book.pages) {
      navigateForward();
    }

    if (action === "backward" && firstPage > 1) {
      navigateBackward();
    }
  }

  async function toggleFullscreen() {
    if (document.fullscreenElement) {
      try {
        if (typeof document.exitFullscreen === "function") {
          await document.exitFullscreen();
        }
      } catch {
        setImmersive(false);
      }
      return;
    }

    const target = document.documentElement;

    if (
      !document.fullscreenEnabled ||
      typeof target.requestFullscreen !== "function"
    ) {
      setSettingsOpen(false);
      setImmersive(value => !value);
      return;
    }

    try {
      await target.requestFullscreen();
    } catch {
      setSettingsOpen(false);
      setImmersive(true);
    }
  }

  return (
    <div className={`app ${immersive && !settingsOpen ? "reader-immersive" : ""}`}>
      {entry?.journey && onOpen && <JourneyReaderBar context={entry.journey} displayedPage={displayedPage} onOpen={onOpen} beforeSwitch={async () => {
        if (leavingReader.current) {
          throw new Error("Reader is already closing");
        }

        cancelAutomaticSave();

        if (displayedPage > 0) {
          await queueProgress(
            displayedStart.current || displayedPage,
            false
          );
        }
      }} />}
      <header>
        <div className="reader-navigation">
          <button
            type="button"
            className="reader-back"
            onClick={returnToLibrary}
            aria-label="Back to library"
            title="Back to library"
          >
            <svg
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.8"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
            >
              <path d="M19 12H5M12 19L5 12L12 5" />
            </svg>
          </button>

          <button
            type="button"
            className="reader-brand"
            onClick={returnToLibrary}
            aria-label="Return to library"
          >
            <HermesLogo compact />
          </button>
        </div>

        <div className="book-title">
          {book?.name.replace(/\.cbz$/i, "") || "Connecting..."}
        </div>

        <button
          onClick={() => setSettingsOpen(open => !open)}
          data-reader-settings-toggle
          aria-expanded={settingsOpen}
          title="Reader settings"
        >
          &#9881; Settings
        </button>

        <button
          onClick={() => setImmersive(value => !value)}
          title="Hide controls (H)"
        >
          Hide UI
        </button>

        <button onClick={toggleFullscreen}>
          {fullscreen
            ? "Exit fullscreen"
            : !document.fullscreenEnabled
              ? "Immersive"
              : "Fullscreen"}
        </button>
      </header>

      {settingsOpen && (
        <ReaderSettings
          preferences={preferences}
          onChange={next => {
            if (
              next.layout !== preferences.layout ||
              next.coverFirst !== preferences.coverFirst ||
              next.landscapeDetection !== preferences.landscapeDetection
            ) {
              spreadHistory.current.clear();
              setPage(firstPage);
              setVerticalStart(firstPage);
              setVerticalNavigation(null);
            }

            setPreferences(next);
          }}
          onClose={() => setSettingsOpen(false)}
        />
      )}

      <main
        className={`reader ${vertical ? "reader-vertical" : ""}`}
        onTouchStart={handleTouchStart}
        onTouchMove={handleTouchMove}
        onTouchEnd={handleTouchEnd}
        onTouchCancel={() => { touchGesture.current = null; }}
        onClick={() => {
          if (immersive) setImmersive(false);
        }}
      >
        {error ? (
          <div className="loading reader-recovery" role="alert">
            <strong>{book ? "Unable to load comic page" : "Unable to open comic"}</strong>
            <span>{error}</span>
            <span>Your last displayed reading position is retained.</span>
            {book && (
              <button type="button" onClick={retryPages}>
                Retry page
              </button>
            )}
            <button type="button" onClick={returnToLibrary}>
              Return to library
            </button>
          </div>
        ) : vertical && book ? (
          <VerticalReader
            key={bookId}
            bookId={bookId}
            totalPages={book.pages}
            initialPage={verticalStart ?? page}
            navigation={verticalNavigation}
            zoom={zoom}
            onPageChange={visible => {
              if (leavingReader.current) return;
              setPage(visible);
              displayedStart.current = visible;
              setDisplayedPage(visible);
            }}
          />
        ) : !book || !image.pages.length ? (
          <div className="loading" role="status" aria-live="polite">
            {showInitialLoading
              ? book
                ? `Loading page ${page}...`
                : "Opening comic..."
              : null}
          </div>
        ) : (
          <div
            className={`reader-spread spread-${fit}`}
            style={{
              width: fit === "width" ? `${zoom}%` : undefined,
              height: fit === "height" ? `${zoom}cqh` : undefined,
            }}
          >
            {visualOrder(image.pages.map(item => item.page), preferences).map(number => {
              const item = image.pages.find(p => p.page === number);

              if (!item) return null;

              return (
                <img
                  key={`${image.key}-${number}`}
                  src={item.url}
                  alt={`Page ${number}`}
                  className="spread-image"
                  onLoad={() => {
                    setLoadedPages(old =>
                      old.includes(number) ? old : [...old, number]
                    );
                  }}
                  onError={() => {
                    setLoadedPages(old => old.filter(p => p !== number));

                    if (cache.current.get(number) === item.url) {
                      cache.current.delete(number);
                      URL.revokeObjectURL(item.url);
                    }

                    setError(`Unable to display page ${number}`);
                  }}
                />
              );
            })}
          </div>
        )}
      </main>

      <footer className="reader-footer">
        <div className="controls">
          <button onClick={navigateBackward}
            aria-label="Previous page" title="Previous page" disabled={firstPage <= 1}>Previous</button>

          <span>{book
            ? `${sliderPage ?? (vertical ? page : spread.join("-"))} / ${book.pages}`
            : "Opening comic"}</span>

          <button onClick={navigateForward}
            aria-label="Next page" title="Next page" disabled={!book || !dimensionsReady || lastPage >= book.pages}>Next</button>

          <button aria-label="Zoom out" title="Zoom out" onClick={() => setPreferences(p => ({ ...p, zoom: Math.max(50, p.zoom - 25) }))}>
            -
          </button>

          <span>{zoom}%</span>

          <button aria-label="Zoom in" title="Zoom in" onClick={() => setPreferences(p => ({ ...p, zoom: Math.min(300, p.zoom + 25) }))}>
            +
          </button>

          <button onClick={() => setPreferences(p => ({ ...p, fit: p.fit === "height" ? "width" : "height" }))}>
            Fit {fit}
          </button>
        </div>

        <input
          type="range"
          aria-label="Go to page"
          min={1}
          max={book?.pages || 1}
          disabled={!book}
          value={sliderPage ?? page}
          onChange={e => setSliderPage(Number(e.target.value))}
          onPointerUp={e => commitSlider(Number(e.currentTarget.value))}
          onPointerCancel={() => setSliderPage(null)}
          onKeyUp={e => commitSlider(Number(e.currentTarget.value))}
          onBlur={e => {
            if (sliderPage !== null) {
              commitSlider(Number(e.currentTarget.value));
            }
          }}
        />

        <div className="status">
          <span className="dot" />
          {!book
            ? showInitialLoading ? "Opening comic..." : ""
            : vertical
              ? "Vertical reading"
              : !image.pages.length
                ? showInitialLoading ? `Loading page ${page}...` : ""
                : slowTransition
                  ? `Loading page ${page}...`
                  : cached ? "Cache hit" : "Direct streaming"}
          {!vertical && image.pages.length > 0 && (
            <>{" | "}{milliseconds.toFixed(2)} ms image data ready</>
          )}
          {saveStatus && <>{" | "}{saveStatus}</>}
        </div>
      </footer>
    </div>
  );
}
