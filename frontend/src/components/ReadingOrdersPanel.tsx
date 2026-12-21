import CuratedOrdersPanel from "./CuratedOrdersPanel";
import { useEffect, useMemo, useRef, useState } from "react";

import { getBook, type Book } from "../lib/api";

import {
  getAutomaticReadingOrders,
  type AutomaticReadingOrder,
  type AutomaticReadingOrdersResult,
} from "../lib/universeApi";

import {
  rankReadingOrders,
  readingOrderProgress,
  readingOrderSource,
  readingOrderState,
} from "../lib/readingOrderLogic";

import "../reading-orders.css";
import "../reading-orders-v7.css";
import ReadingOrderCover from "./ReadingOrderCover";

/** Reader integration for local automatic reading suggestions. */
type Props = {
  universeId: string;
  refreshKey: number;
  onOpen: (book: Book) => void;
};

// HERMES_LOCAL_ORDERS_V7

const ORDER_PAGE_SIZE = 24;
const ENTRY_PAGE_SIZE = 48;

/** Converts a request failure into a displayable message. */
function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

/** Labels reading suggestions without claiming complete lore coverage. */
function orderStatus(order: AutomaticReadingOrder): string {
  switch (readingOrderState(order)) {
    case "conflicting":
      return "Metadata conflicts - review required";

    case "blocked":
      return `Missing required position ${order.nextPosition}`;

    case "available":
      return order.completedCount > 0
        ? "Continue reading"
        : "Ready to explore";

    case "known-completed":
      return "All known local entries read";

    default:
      return "No confirmed next issue";
  }
}

/** Displays one generated plan with local reading progress. */
function ReadingOrderCard({
  order,
  selected,
  onSelect,
}: {
  order: AutomaticReadingOrder;
  selected: boolean;
  onSelect: () => void;
}) {
  const progress = readingOrderProgress(order);
  const state = readingOrderState(order);

  const representative = order.entries.find(
    entry => !entry.missing && Boolean(entry.bookId)
  );

  const years =
    order.dateBasis === "publication" && order.startYear !== null
      ? order.endYear !== null && order.endYear !== order.startYear
        ? `${order.startYear} - ${order.endYear}`
        : String(order.startYear)
      : "";

  return (
    <button
      type="button"
      className="reading-order-card order-catalog-card"
      aria-pressed={selected}
      onClick={onSelect}
      title={order.name}
    >
      <div className="order-catalog-artwork">
        <ReadingOrderCover
          bookId={representative?.bookId || ""}
          title={representative?.title || order.name}
          missing={false}
        />

        <span className="order-catalog-kind">
          {order.kind.replaceAll("_", " ")}
        </span>

        <span className="order-catalog-hover">
          Explore reading order
        </span>
      </div>

      <div className="order-catalog-copy">
        <strong>{order.name}</strong>

        <small>
          {[order.publisher, years].filter(Boolean).join(" | ")
            || "Local collection"}
        </small>

        <progress
          aria-label={`${order.name} known reading progress`}
          value={progress.completed}
          max={Math.max(progress.total, 1)}
        />

        <span className="order-catalog-counts">
          <span>{progress.completed}/{progress.total} read</span>
          <span>{progress.percent}%</span>
        </span>

        {order.missingCount > 0 && (
          <small>{order.missingCount} known missing</small>
        )}

        <span className={`reading-order-status status-${state}`}>
          {orderStatus(order)}
        </span>
      </div>
    </button>
  );
}

/** Presents one bounded portion of an automatically suggested sequence. */
function ReadingOrderDetail({
  order,
  opening,
  onOpen,
}: {
  order: AutomaticReadingOrder;
  opening: boolean;
  onOpen: (id: string) => void;
}) {
  const [page, setPage] = useState(0);

  const [layout, setLayout] =
    useState<"grid" | "list">("grid");

  const [filter, setFilter] =
    useState<"all" | "unread" | "completed" | "missing">("all");

  const [search, setSearch] = useState("");

  const progress = readingOrderProgress(order);
  const state = readingOrderState(order);

  const filtered = order.entries.filter(entry => {
    if (!entry.title.toLowerCase().includes(
      search.trim().toLowerCase()
    )) return false;

    switch (filter) {
      case "completed":
        return entry.completed && !entry.missing;
      case "unread":
        return !entry.completed && !entry.missing;
      case "missing":
        return entry.missing;
      default:
        return true;
    }
  });

  const totalPages = Math.max(
    1,
    Math.ceil(filtered.length / ENTRY_PAGE_SIZE),
  );

  const currentPage = Math.min(page, totalPages - 1);

  const entries = filtered.slice(
    currentPage * ENTRY_PAGE_SIZE,
    (currentPage + 1) * ENTRY_PAGE_SIZE,
  );

  return (
    <section className="reading-order-detail local-order-v7">
      <header className="local-order-banner">
        <div>
          <span className="cosmic-kicker">
            AUTOMATIC READING SUGGESTION
          </span>

          <h3>{order.name}</h3>

          <p>{order.publisher || "Local collection"}</p>
          <small>{readingOrderSource(order)}</small>
        </div>

        {state === "available" && (
          <button
            type="button"
            className="local-order-primary"
            disabled={opening}
            onClick={() => onOpen(order.nextBookId)}
          >
            {opening
              ? "Opening..."
              : progress.completed > 0
                ? "Continue reading"
                : "Start reading"}
          </button>
        )}

        <div className="local-order-banner-progress">
          <span>
            {progress.completed} / {progress.total}
            {" known or expected positions completed"}
          </span>

          <progress
            aria-label="Reading order progress"
            value={progress.completed}
            max={Math.max(1, progress.total)}
          />
        </div>
      </header>

      <div className="local-order-stats">
        <div>
          <strong>{progress.percent}%</strong>
          <small>Known order progress</small>
        </div>

        <div>
          <strong>{progress.completed}/{progress.total}</strong>
          <small>Completed positions</small>
        </div>

        <div>
          <strong>{order.missingCount}</strong>
          <small>Known missing positions</small>
        </div>
      </div>

      <div className={`reading-order-notice status-${state}`}>
        {orderStatus(order)}.

        {order.expectedCount === null && (
          <> The complete original issue count is unknown.</>
        )}

        {order.kind === "series" && (
          <> Unowned issues may not be detected.</>
        )}

        {order.status === "conflicting" && (
          <> Review the sequence before relying on its order.</>
        )}
      </div>

      {order.dateBasis === "publication" &&
        order.startYear !== null && (
          <p className="reading-order-meta">
            Known publication years: {order.startYear}
            {order.endYear !== null &&
              order.endYear !== order.startYear && (
                <> - {order.endYear}</>
              )}
          </p>
        )}

      <div className="local-order-toolbar">
        <input
          type="search"
          placeholder="Search this reading order..."
          aria-label="Search this reading order"
          value={search}
          maxLength={500}
          onChange={event => {
            setSearch(event.target.value);
            setPage(0);
          }}
        />

        <div className="local-order-filter-tabs">
          {(["all", "unread", "completed", "missing"] as const)
            .map(value => (
              <button
                key={value}
                type="button"
                aria-pressed={filter === value}
                onClick={() => {
                  setFilter(value);
                  setPage(0);
                }}
              >
                {value.charAt(0).toUpperCase() + value.slice(1)}
              </button>
            ))}
        </div>

        <div className="local-order-layout-switch">
          <button
            type="button"
            aria-pressed={layout === "grid"}
            onClick={() => setLayout("grid")}
          >Grid</button>

          <button
            type="button"
            aria-pressed={layout === "list"}
            onClick={() => setLayout("list")}
          >List</button>
        </div>
      </div>

      <p className="reading-order-meta">
        {filtered.length} matching entries
        {" / "}
        {order.entries.length} documented entries
      </p>

      <div className={`local-order-entries layout-${layout}`}>
        {entries.map((entry, index) => (
          <article
            key={`${entry.bookId}-${entry.position}-${index}`}
            className={[
              "local-order-entry",
              entry.missing ? "is-missing" : "",
              entry.completed ? "is-completed" : "",
              !entry.missing &&
                !entry.completed &&
                entry.bookId === order.nextBookId
                ? "is-current" : "",
            ].join(" ")}
          >
            <span className="local-order-number">
              {entry.position || "?"}
            </span>

            <ReadingOrderCover
              bookId={entry.bookId || ""}
              title={entry.title}
              missing={entry.missing}
            />

            <div className="local-order-copy">
              <strong>{entry.title}</strong>

              {entry.publicationYear !== null && (
                <small>Published {entry.publicationYear}</small>
              )}

              <span className="local-order-status">
                {entry.missing
                  ? "Missing issue"
                  : entry.completed
                    ? "Completed"
                    : entry.bookId === order.nextBookId
                      ? "Up next"
                      : "Owned - unread"}
              </span>
            </div>

            {!entry.missing && entry.bookId ? (
              <button
                type="button"
                disabled={opening}
                onClick={() => onOpen(entry.bookId)}
              >
                {entry.completed ? "Read again" : "Read comic"}
              </button>
            ) : (
              <small className="reading-order-missing">
                No matched local copy
              </small>
            )}
          </article>
        ))}

        {entries.length === 0 && (
          <p className="local-order-empty">
            No entries match your filters.
          </p>
        )}
      </div>

      {totalPages > 1 && (
        <div className="pagination">
          <button
            disabled={currentPage === 0}
            onClick={() => setPage(currentPage - 1)}
          >Previous</button>

          <span>Page {currentPage + 1} of {totalPages}</span>

          <button
            disabled={currentPage + 1 >= totalPages}
            onClick={() => setPage(currentPage + 1)}
          >Next</button>
        </div>
      )}
    </section>
  );
}

/** Browses local reading recommendations on demand. */
function LocalReadingOrdersPanel({
  universeId,
  refreshKey,
  onOpen,
}: Props) {
  const [result, setResult] =
    useState<AutomaticReadingOrdersResult | null>(null);

  const [category, setCategory] =
    useState<"all" | "events" | "series">("all");

  const [search, setSearch] = useState("");
  const [selectedId, setSelectedId] = useState("");
  const [page, setPage] = useState(0);
  const [revision, setRevision] = useState(0);
  const [loading, setLoading] = useState(true);
  const [opening, setOpening] = useState(false);
  const [error, setError] = useState("");
  const [actionError, setActionError] = useState("");

  const openRequest = useRef<AbortController | null>(null);

  useEffect(() => {
    const controller = new AbortController();

    setLoading(true);
    setError("");

    getAutomaticReadingOrders(
      universeId,
      controller.signal,
    )
      .then(data => {
        if (!controller.signal.aborted) {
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
  }, [universeId, refreshKey, revision]);

  useEffect(() => {
    return () => openRequest.current?.abort();
  }, []);

  const allOrders = useMemo(() => [
    ...(result?.events ?? []),
    ...(result?.series ?? []),
  ], [result]);

  const filtered = useMemo(() => {
    const source = category === "events"
      ? result?.events ?? []
      : category === "series"
        ? result?.series ?? []
        : allOrders;

    const query = search.trim().toLowerCase();

    return rankReadingOrders(source.filter(order =>
      `${order.name} ${order.publisher}`
        .toLowerCase()
        .includes(query)
    ));
  }, [category, search, result, allOrders]);

  const totalPages = Math.max(
    1,
    Math.ceil(filtered.length / ORDER_PAGE_SIZE),
  );

  const currentPage = Math.min(page, totalPages - 1);

  const visible = filtered.slice(
    currentPage * ORDER_PAGE_SIZE,
    (currentPage + 1) * ORDER_PAGE_SIZE,
  );

  const selected = allOrders.find(
    order => order.id === selectedId,
  );

  /** Retrieves current book metadata before opening the reader. */
  async function openComic(id: string) {
    if (!id || openRequest.current || loading) return;

    const controller = new AbortController();

    openRequest.current = controller;
    setOpening(true);
    setActionError("");

    try {
      const book = await getBook(id, controller.signal);

      if (!controller.signal.aborted) {
        onOpen(book);
      }
    } catch (error) {
      if (!controller.signal.aborted) {
        setActionError(messageOf(error));
      }
    } finally {
      if (openRequest.current === controller) {
        openRequest.current = null;
      }

      if (!controller.signal.aborted) {
        setOpening(false);
      }
    }
  }

  return (
    <section className="reading-orders-panel">
      <header className="reading-orders-header">
        <div>
          <span className="cosmic-kicker">DISCOVER YOUR NEXT STORY</span>
          <h2>Reading orders</h2>
          <p>
            Suggestions generated from your comic collection.
            These sequences do not establish fictional chronology.
          </p>
        </div>

        <button
          type="button"
          disabled={loading || opening}
          onClick={() => setRevision(value => value + 1)}
        >
          Refresh
        </button>
      </header>

      {actionError && (
        <p role="alert" className="reading-order-notice status-blocked">
          {actionError}
        </p>
      )}

      <div className="reading-orders-toolbar">
        <nav className="cosmic-tabs" aria-label="Reading order filters">
          {(["all", "events", "series"] as const).map(item => (
            <button
              type="button"
              key={item}
              aria-pressed={category === item}
              onClick={() => {
                setCategory(item);
                setPage(0);
                setSelectedId("");
              }}
            >
              {item === "all"
                ? "All orders"
                : item === "events"
                  ? "Story arcs and events"
                  : "Series"}
            </button>
          ))}
        </nav>

        <input
          type="search"
          placeholder="Search reading orders..."
          aria-label="Search reading orders"
          value={search}
          maxLength={500}
          onChange={event => {
            setSearch(event.target.value);
            setPage(0);
            setSelectedId("");
          }}
        />
      </div>

      {error ? (
        <div className="cosmic-empty" role="alert">
          <p>{error}</p>

          <button onClick={() => setRevision(value => value + 1)}>
            Retry
          </button>
        </div>
      ) : loading ? (
        <div className="cosmic-empty" role="status">
          Discovering local reading orders...
        </div>
      ) : (
        <>
          {selected && (
            <div className="reading-order-selected">
              <button
                type="button"
                onClick={() => setSelectedId("")}
              >
                &larr; Back to all results
              </button>

              <ReadingOrderDetail
                key={selected.id}
                order={selected}
                opening={opening}
                onOpen={id => void openComic(id)}
              />
            </div>
          )}

          {!selected && (
            <>
              <p className="reading-order-meta">
                {filtered.length} suggested reading orders
              </p>

              {visible.length === 0 ? (
                <div className="cosmic-empty">
                  <h3>No matching reading orders</h3>
                  <p>
                    Scan more comics or allow metadata extraction
                    to finish.
                  </p>
                </div>
              ) : (
                <div className="reading-order-grid order-catalog-grid">
                  {visible.map(order => (
                    <ReadingOrderCard
                      key={order.id}
                      order={order}
                      selected={false}
                      onSelect={() => setSelectedId(order.id)}
                    />
                  ))}
                </div>
              )}

              {totalPages > 1 && (
                <div className="pagination">
                  <button
                    disabled={currentPage === 0}
                    onClick={() => setPage(currentPage - 1)}
                  >
                    Previous
                  </button>

                  <span>
                    Page {currentPage + 1} of {totalPages}
                  </span>

                  <button
                    disabled={currentPage + 1 >= totalPages}
                    onClick={() => setPage(currentPage + 1)}
                  >
                    Next
                  </button>
                </div>
              )}
            </>
          )}
        </>
      )}
    </section>
  );
}

/** Switches between local and externally curated reading plans. */
export default function ReadingOrdersPanel(props: Props) {
  const [mode, setMode] = useState<"curated" | "local">("curated");

  return (
    <div className="reading-orders-container">
      <nav className="reading-orders-mode" aria-label="Reading order source">
        <button
          type="button"
          aria-pressed={mode === "curated"}
          onClick={() => setMode("curated")}
        >
          Curated catalog
        </button>

        <button
          type="button"
          aria-pressed={mode === "local"}
          onClick={() => setMode("local")}
        >
          Local suggestions
        </button>
      </nav>

      {mode === "curated"
        ? <CuratedOrdersPanel {...props} />
        : <LocalReadingOrdersPanel {...props} />}
    </div>
  );
}