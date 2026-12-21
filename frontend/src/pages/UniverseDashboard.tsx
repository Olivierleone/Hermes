import "../universe.css";
import "../collection-edition.css";
import {
  readUniversePreference,
  writeUniversePreference,
} from "../lib/universePreferences";

import { useEffect, useRef, useState } from "react";
import { getBook, type Book } from "../lib/api";
import { useCover } from "../hooks/useCover";
import BookCard from "../components/BookCard";
import CollectionIssueNavigator from "../components/CollectionIssueNavigator";
import { currentAccount as collectionCurrentAccount } from "../lib/authSession";
import { clampCollectionScroll } from "../lib/collectionScroll";
import ChronologyViewer from "../components/ChronologyViewer";
import RealityExplorer, { type RealityExplorerHandle } from "../components/RealityExplorer";

import ReadingOrdersPanel from "../components/ReadingOrdersPanel";
import {
  getUniverses,
  getUniverseBooks,
  getContinuities,
  type UniverseSummary,
  type UniverseBooksResult,
  type ContinuitySummary,
} from "../lib/universeApi";

/** Reader integration and external progress refresh. */
type Props = {
  onOpen: (book: Book) => void;
  refreshKey: number;
  onProgressChange: () => void;
};

const PAGE_SIZE = 48;

/** Visual accents identify franchises without requiring remote artwork. */
const UNIVERSE_COLORS: Record<string, string> = {
  marvel: "#ed4665",
  dc: "#528dff",
  "star-wars": "#d1ad67",
  transformers: "#8c86ff",
  tmnt: "#6bd69c",
  hellboy: "#eb754f",
  "gi-joe": "#69a791",
  "power-rangers": "#ed6697",
  alien: "#8db85d",
  predator: "#e7a05e",
  sonic: "#39baff",
  godzilla: "#73ba9a",
  "doctor-who": "#638eff",
  "star-trek": "#dfb871",
  spawn: "#b75876",
  invincible: "#efd568",
  "walking-dead": "#a5a89f",
};

/** Displays request failures without assuming an Error instance. */
function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

/** Renders an actual local representative cover through the shared loader. */
function UniverseCard({
  universe,
  onSelect,
}: {
  universe: UniverseSummary;
  onSelect: () => void;
}) {
  const cover = useCover(
    universe.coverBookId,
    universe.coverModified,
    universe.coverSize,
    Boolean(universe.coverBookId),
  );

  const color = UNIVERSE_COLORS[universe.id] || "#9d9ac4";

  const progress = universe.bookCount > 0
    ? Math.min(100, Math.round(
        universe.completedCount / universe.bookCount * 100,
      ))
    : 0;

  return (
    <button
      type="button"
      className="cosmic-universe-card"
      onClick={onSelect}
      style={{ borderColor: `${color}45` }}
    >
      <div
        className="cosmic-card-art"
        ref={cover.containerRef}
        style={{ color }}
      >
        <div className="cosmic-orbit" aria-hidden="true" />

        {cover.state === "image" && universe.coverBookId ? (
          <img
            src={cover.url}
            alt=""
            loading="lazy"
            decoding="async"
            onError={cover.onImageError}
          />
        ) : (
          <span className="cosmic-card-initial">
            {universe.name.slice(0, 1).toUpperCase()}
          </span>
        )}

        <div className="cosmic-art-shade" />

        <span className="cosmic-card-count">
          {universe.bookCount.toLocaleString()} books
        </span>
      </div>

      <div className="cosmic-card-body">
        <span className="cosmic-kicker" style={{ color }}>
          {universe.id === "unclassified"
            ? "UNASSIGNED COLLECTION"
            : "EXPLORE UNIVERSE"}
        </span>

        <strong>{universe.name}</strong>

        <span className="cosmic-card-meta">
          {universe.completedCount} read
          {" / "}
          {universe.readingCount} in progress
        </span>

        <div
          className="cosmic-progress"
          role="progressbar"
          aria-label={`${universe.name} reading progress`}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={progress}
        >
          <span style={{
            width: `${progress}%`,
            backgroundColor: color,
          }} />
        </div>
      </div>
    </button>
  );
}

/** Displays available continuities and their documented coverage. */
function ContinuityPanel({
  universeId,
  refreshKey,
  onOpen,
}: {
  universeId: string;
  refreshKey: number;
  onOpen: (book: Book) => void;
}) {
  const [items, setItems] = useState<ContinuitySummary[]>([]);
  const [selected, setSelected] = useState(
    () => readUniversePreference(`continuity.${universeId}`),
  );

  useEffect(() => {
    writeUniversePreference(
      `continuity.${universeId}`,
      selected,
    );
  }, [universeId, selected]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const controller = new AbortController();

    setLoading(true);
    setError("");

    getContinuities(universeId, controller.signal)
      .then(result => {
        if (controller.signal.aborted) return;

        setItems(result);
        setSelected(previous =>
          result.some(item => item.id === previous)
            ? previous
            : result[0]?.id || "",
        );
      })
      .catch(error => {
        if (!controller.signal.aborted) {
          setError(messageOf(error));
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      });

    return () => controller.abort();
  }, [universeId, refreshKey]);

  const continuity = items.find(item => item.id === selected);

  if (loading && items.length === 0) {
    return <div role="status">Loading continuities...</div>;
  }

  if (error && items.length === 0) {
    return <div role="alert">{error}</div>;
  }

  return (
    <section className="cosmic-continuity-panel">
      {items.length === 0 ? (
        <div className="cosmic-empty">
          No documented continuities are available for this universe.
        </div>
      ) : (
        <>
          <div className="cosmic-continuity-toolbar">
            <label>
              <span>Continuity</span>
              <select
                value={selected}
                onChange={event => setSelected(event.target.value)}
                aria-label="Select fictional continuity"
              >
                {items.map(item => (
                  <option key={item.id} value={item.id}>
                    {item.name}
                  </option>
                ))}
              </select>
            </label>

            {continuity && (
              <span className="cosmic-continuity-coverage">
                {continuity.placementCount} stories
                {" / "}
                {continuity.matchedCount} matched
              </span>
            )}
          </div>

          {continuity && (
            <div className="cosmic-continuity-detail">
              <ChronologyViewer
                key={continuity.id}
                continuityId={continuity.id}
                refreshKey={refreshKey}
                onOpen={onOpen}
              />
            </div>
          )}
        </>
      )}
    </section>
  );
}

/** Browses one universe without loading the entire collection at once. */
function UniverseCollection({
  universe,
  onOpen,
  refreshKey,
  onProgressChange,
  onBack,
}: Props & {
  universe: UniverseSummary;
  onBack: () => void;
}) {
  const [view, setView] = useState<"books" | "chronology" | "orders" | "realities">(() => {
    const saved = readUniversePreference(`view.${universe.id}`);
    if (saved === "books" || saved === "chronology" || saved === "orders") return saved;
    if (saved === "realities" && ["marvel", "dc"].includes(universe.id)) return saved;
    return universe.id === "unclassified" ? "books" : "chronology";
  });

  useEffect(() => {
    writeUniversePreference(`view.${universe.id}`, view);
  }, [universe.id, view]);

  const realityExplorer = useRef<RealityExplorerHandle>(null);
  const headerCover = useCover(
    universe.coverBookId,
    universe.coverModified,
    universe.coverSize,
    Boolean(universe.coverBookId),
  );

  const editionPreferenceKey = `edition.${universe.id}`;

  const [editionDetails, setEditionDetails] = useState<Book | null>(null);
  const [editionId, setEditionId] = useState(() =>
    readUniversePreference(editionPreferenceKey) || ""
  );
  const [restoreError, setRestoreError] = useState("");

  function selectEdition(book: Book | null) {
    if (book && !editionId) {
      collectionReturnScroll.current = {
        key: collectionScrollIdentity,
        position: window.scrollY,
      };
      pendingCollectionReturn.current = false;
    } else if (!book && editionId) {
      pendingCollectionReturn.current = true;
    }
    setEditionDetails(book);
    setEditionId(book?.id ?? "");
    setRestoreError("");
    writeUniversePreference(editionPreferenceKey, book?.id ?? "");
  }

  useEffect(() => {
    if (view !== "books" || !editionId || editionDetails?.id === editionId) return;

    const controller = new AbortController();
    setRestoreError("");

    getBook(editionId, controller.signal)
      .then(book => {
        if (!controller.signal.aborted) setEditionDetails(book);
      })
      .catch(error => {
        if (!controller.signal.aborted) {
          setRestoreError(messageOf(error));
        }
      });

    return () => controller.abort();
  }, [view, editionId, editionDetails?.id]);
  const [insideReality, setInsideReality] = useState(false);

  /** Returns to the nearest parent workspace. */
  function goBack() {
    if (view === "books" && editionId) {
      selectEdition(null);
      return;
    }
    if (view === "realities" && realityExplorer.current?.goBack()) {
      return;
    }

    onBack();
  }
  const [search, setSearch] = useState("");
  const [query, setQuery] = useState("");
  const [page, setPage] = useState(0);
  const [revision, setRevision] = useState(0);
  const [result, setResult] = useState<UniverseBooksResult | null>(null);

  // HERMES_COLLECTION_CACHE_V1
  // Retain one successfully loaded collection page.
  // Refresh, pagination, search and progress invalidate it.
  const loadedCollectionKey = useRef<string | null>(null);

  // HERMES_DEV115_SILENT_REFRESH
  const loadedCollectionIdentity = useRef<string | null>(null);

  const collectionGrid = useRef<HTMLDivElement>(null);

  const collectionReturnScroll = useRef<{
    key: string;
    position: number;
  } | null>(null);

  const pendingCollectionReturn = useRef(false);

  const collectionScrollIdentity = JSON.stringify([
    collectionCurrentAccount()?.id ?? "",
    universe.id,
    query,
    page,
  ]);
  const collectionKey = JSON.stringify([
    universe.id, query, page, revision, refreshKey
  ]);

  const hasCurrentCollection =
    result !== null &&
    loadedCollectionIdentity.current === collectionScrollIdentity;
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const color = UNIVERSE_COLORS[universe.id] || "#9d9ac4";

  useEffect(() => {
    if (!pendingCollectionReturn.current ||
        view !== "books" ||
        editionId ||
        editionDetails ||
        loading ||
        error ||
        !result ||
        loadedCollectionKey.current !== collectionKey) return;

    const frame = requestAnimationFrame(() => {
      const grid = collectionGrid.current;

      if (result.books.length > 0 &&
          !grid?.getClientRects().length) return;

      const saved = collectionReturnScroll.current;

      if (saved?.key === collectionScrollIdentity) {
        window.scrollTo({
          top: clampCollectionScroll(
            saved.position,
            document.documentElement.scrollHeight,
            window.innerHeight,
          ),
          behavior: "instant",
        });
      } else {
        window.scrollTo({
          top: 0,
          behavior: "instant",
        });
      }

      pendingCollectionReturn.current = false;
      collectionReturnScroll.current = null;
    });

    return () => cancelAnimationFrame(frame);
  }, [
    view,editionId,editionDetails,loading,error,result,
    collectionKey,collectionScrollIdentity,
  ]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setQuery(search.trim());
      setPage(0);
    }, 200);

    return () => window.clearTimeout(timer);
  }, [search]);

  useEffect(() => {
    if (view !== "books") return;

    if (loadedCollectionKey.current === collectionKey) {
      setLoading(false);
      setError("");
      return;
    }

    const controller = new AbortController();

    setLoading(true);
    setError("");

    getUniverseBooks(
      universe.id,
      query,
      PAGE_SIZE,
      page * PAGE_SIZE,
      controller.signal,
    )
      .then(data => {
        if (controller.signal.aborted) return;

        if (data.books.length === 0 && page > 0) {
          setPage(previous => previous - 1);
        } else {
          loadedCollectionKey.current = collectionKey;
          loadedCollectionIdentity.current = collectionScrollIdentity;
          setResult(data);
        }
      })
      .catch(error => {
        if (!controller.signal.aborted) {
          setError(messageOf(error));
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      });

    return () => controller.abort();
  }, [
    universe.id, query, page, revision, refreshKey,
    view, collectionKey, collectionScrollIdentity,
  ]);

  return (
    <section className={`cosmic-collection cosmic-workspace ${
      view === "chronology" ? "cosmic-workspace-timeline" : ""
    }`}>
      {/* HERMES_DEV115_UNIVERSE_HEADER */}
      <div className="universe-breadcrumb">
        <button
          type="button"
          className="universe-back-link"
          onClick={goBack}
        >
          <span aria-hidden="true">&larr;</span>
          {view === "books" && editionId
            ? "Back to collection"
            : view === "realities" && insideReality
              ? "All realities"
              : "All universes"}
        </button>
        <span aria-hidden="true">/</span>
        <span className="universe-breadcrumb-current">
          {universe.name}
        </span>
      </div>

      <header
        className="cosmic-workspace-toolbar cinematic-universe-header universe-header-v2"
        data-franchise={universe.id}
        style={{"--universe-accent": color} as React.CSSProperties}
      >
        <div className="cinematic-header-art"
          ref={headerCover.containerRef}
          aria-hidden="true">
          {headerCover.state === "image" && (
            <img src={headerCover.url} alt=""
              decoding="async"
              onError={headerCover.onImageError}/>
          )}
        </div>

        <div className="universe-hero-content">
          <div className="cosmic-workspace-identity">
            <div className="cinematic-universe-brand">
            <span className="cinematic-universe-eyebrow">
              READING UNIVERSE
            </span>
            <h1>{universe.name}</h1>
          </div>
          </div>

          <div className="universe-hero-stats">
            <div>
              <strong>{universe.bookCount.toLocaleString()}</strong>
              <span>Books</span>
            </div>
            <div>
              <strong>{universe.completedCount.toLocaleString()}</strong>
              <span>Completed</span>
            </div>
          </div>
        </div>
      </header>

      <div className="universe-navigation-v2">
          <nav
          className="cosmic-workspace-nav"
          aria-label="Universe views"
        >
          <button
            type="button"
            aria-pressed={view === "chronology"}
            onClick={() => setView("chronology")}
          >
            <svg className="universe-nav-icon" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg><span>Timeline</span>
          </button>

          {(universe.id === "marvel" || universe.id === "dc") && (
            <button
              type="button"
              aria-pressed={view === "realities"}
              onClick={() => setView("realities")}
            >
              <svg className="universe-nav-icon" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" aria-hidden="true"><circle cx="12" cy="12" r="4"/><ellipse cx="12" cy="12" rx="11" ry="6" transform="rotate(-35 12 12)"/></svg><span>Multiverse</span>
            </button>
          )}

          <button
            type="button"
            aria-pressed={view === "books"}
            onClick={() => setView("books")}
          >
            <svg className="universe-nav-icon" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" aria-hidden="true"><rect x="3" y="4" width="4" height="16" rx="1"/><rect x="9" y="4" width="4" height="16" rx="1"/><path d="m16 5 4-1 3 15-4 1z"/></svg><span>Collection</span>
          </button>

          <button
            type="button"
            aria-pressed={view === "orders"}
            onClick={() => setView("orders")}
          >
            <svg className="universe-nav-icon" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" aria-hidden="true"><path d="M9 6h12M9 12h12M9 18h12M3 6h2M3 12h2M3 18h2"/></svg><span>Reading orders</span>
          </button>
        </nav>
        </div>

{view === "realities" ? (
        <RealityExplorer
          artwork={universe}
          onTimeline={() => setView("chronology")}
          onOrders={() => setView("orders")}
          ref={realityExplorer}
          onDepthChange={setInsideReality}
          key={universe.id}
          franchise={universe.id}
          refreshKey={refreshKey}
          onOpen={onOpen}
        />
      ) : view === "orders" ? (
        <ReadingOrdersPanel
          key={universe.id}
          universeId={universe.id}
          refreshKey={refreshKey}
          onOpen={onOpen}
        />
      ) : view === "chronology" ? (
        <ContinuityPanel
          key={universe.id}
          universeId={universe.id}
          refreshKey={refreshKey}
          onOpen={onOpen}
        />
      ) : (
        <>
          {/* HERMES_COLLECTION_POLISH_V1 */}
          {editionId && !editionDetails ? (
            <div className="cosmic-empty" role={restoreError ? "alert" : "status"}>
              <p>{restoreError || "Restoring edition..."}</p>
              <button onClick={() => selectEdition(null)}>Back to collection</button>
            </div>
          ) : editionDetails ? (
            <CollectionIssueNavigator
              key={JSON.stringify([editionDetails.id,editionDetails.modified,editionDetails.size])}
              book={editionDetails}
              onOpen={onOpen}
              onClose={() => selectEdition(null)}
            />
          ) : (
          <>
          <div className="cosmic-collection-toolbar">
            <h2>Collection</h2>
            <input
              type="search"
              aria-label="Search universe comics"
              placeholder="Search comics..."
              value={search}
              maxLength={500}
              onChange={event => setSearch(event.target.value)}
            />
          </div>

          {error && hasCurrentCollection && (
            <div className="collection-refresh-error" role="alert">
              <span>Could not refresh: {error}</span>
              <button
                type="button"
                onClick={() => setRevision(value => value + 1)}
              >
                Retry
              </button>
            </div>
          )}

          {error && !hasCurrentCollection ? (
            <div className="cosmic-empty" role="alert">
              <p>{error}</p>
              <button onClick={() => setRevision(value => value + 1)}>
                Retry
              </button>
            </div>
          ) : !hasCurrentCollection ? (
            <div className="cosmic-empty" role="status">
              Loading comics...
            </div>
          ) : result && result.books.length > 0 ? (
            <>
              <p className="cosmic-result-count">
                {result.total.toLocaleString()} matching books
              </p>

              <div ref={collectionGrid} className="cosmic-book-grid">
                {result.books.map(book => (
                  <div key={book.id}>
                  <BookCard
                    key={book.id}
                    book={book}
                    onOpen={onOpen}
                    onProgressChange={onProgressChange}
                  />
                  <button
                    type="button"
                    className="collection-view-edition"
                    onClick={() => selectEdition(book)}
                    aria-label={`View edition: ${book.title}`}
                  >
                    <svg width="15" height="15" viewBox="0 0 24 24"
                      fill="none" stroke="currentColor" strokeWidth="1.7"
                      aria-hidden="true">
                      <rect x="4" y="3" width="16" height="18" rx="2"/>
                      <path d="M8 3v18M12 8h4M12 12h4"/>
                    </svg>
                    <span>View edition</span>
                  </button>
                  </div>
                ))}
              </div>


<div className="pagination">
                <button
                  disabled={page === 0}
                  onClick={() => setPage(value => value - 1)}
                >
                  Previous
                </button>

                <span>
                  Page {page + 1} of {
                    Math.max(1, Math.ceil(result.total / PAGE_SIZE))
                  }
                </span>

                <button
                  disabled={(page + 1) * PAGE_SIZE >= result.total}
                  onClick={() => setPage(value => value + 1)}
                >
                  Next
                </button>
              </div>
            </>
          ) : (
            <div className="cosmic-empty">
              No matching comics.
            </div>
          )}</>)}
        </>
      )}
    </section>
  );
}

/** Automatically discovers and displays local fictional universes. */
// HERMES_DEV115_GLOBAL_PROGRESS
export default function UniverseDashboard({
  onOpen,
  refreshKey,
  onProgressChange,
}: Props) {
  const selectedPreferenceKey = "selected";
  const [universes, setUniverses] = useState<UniverseSummary[]>([]);
  const [selectedId, setSelectedId] = useState(
    () => readUniversePreference(selectedPreferenceKey),
  );

  useEffect(() => {
    writeUniversePreference(selectedPreferenceKey, selectedId);
  }, [selectedId, selectedPreferenceKey]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [revision, setRevision] = useState(0);

  useEffect(() => {
    const controller = new AbortController();

    setLoading(true);
    setError("");

    getUniverses(controller.signal)
      .then(result => {
        if (!controller.signal.aborted) {
          setUniverses(result);
        }
      })
      .catch(error => {
        if (!controller.signal.aborted) {
          setError(messageOf(error));
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      });

    return () => controller.abort();
  }, [refreshKey, revision]);

  const selected = universes.find(item => item.id === selectedId);

  if (selected) {
    return (
      <UniverseCollection
        key={selected.id}
        universe={selected}
        onOpen={onOpen}
        onProgressChange={onProgressChange}
        refreshKey={refreshKey}
        onBack={() => {
          setSelectedId("");
          setRevision(value => value + 1);
        }}
      />
    );
  }

  const classified = universes.filter(
    universe => universe.id !== "unclassified",
  );

  const unclassified = universes.find(
    universe => universe.id === "unclassified",
  );

  return (
    <section className="cosmic-dashboard">
      <header className="cosmic-hero">
        <div className="cosmic-hero-orbits" aria-hidden="true" />

        <span className="cosmic-kicker">
          YOUR COLLECTION. INFINITE WORLDS.
        </span>

        <h1>Reading Universe</h1>

        <p>
          Explore connected stories, alternate realities and fictional timelines across your comic collection.
        </p>

        <div className="cosmic-stats">
          <div>
            <strong>{classified.filter(universe => universe.id !== "star-trek").length}</strong>
            <span>Discovered universes</span>
          </div>

        </div>
      </header>

      <div className="cosmic-section-heading">
        <div>
          <span className="cosmic-kicker">THE MULTIVERSE</span>
          <h2>Your universes</h2>
        </div>

        <button
          type="button"
          disabled={loading}
          onClick={() => setRevision(value => value + 1)}
        >
          Refresh
        </button>
      </div>

      {error ? (
        <div className="cosmic-empty" role="alert">
          <p>{error}</p>
          <button onClick={() => setRevision(value => value + 1)}>
            Retry
          </button>
        </div>
      ) : loading && universes.length === 0 ? (
        <div className="cosmic-empty" role="status">
          Discovering your universes...
        </div>
      ) : (
        <>
          {classified.length > 0 ? (
            <div className="cosmic-universe-grid">
              {classified.filter(universe => universe.id !== "star-trek").map(universe => (
                <UniverseCard
                  key={universe.id}
                  universe={universe}
                  onSelect={() => setSelectedId(universe.id)}
                />
              ))}
            </div>
          ) : (
            <div className="cosmic-empty">
              <h3>No classified universes yet</h3>
              <p>
                Scan your collection and allow metadata extraction
                to finish. Discovered franchises will appear here.
              </p>
            </div>
          )}

          {unclassified && unclassified.bookCount > 0 && (
            <section className="cosmic-unclassified">
              <div>
                <h3>Unclassified comics</h3>
                <p>
                  {unclassified.bookCount.toLocaleString()} comics
                  without a confirmed universe assignment.
                </p>
              </div>

              <button
                type="button"
                onClick={() => setSelectedId(unclassified.id)}
              >
                Browse books
              </button>
            </section>
          )}
        </>
      )}
    </section>
  );
}
