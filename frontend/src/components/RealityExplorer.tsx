import { useEffect, useImperativeHandle, useLayoutEffect, useRef, useState, type Ref } from "react";
import { getBook, type Book } from "../lib/api";
import { useCover } from "../hooks/useCover";
import PlanetaryAtlas, { realityPlanetArtwork } from "./PlanetaryAtlas";
import RealityEncyclopedia from "./RealityEncyclopedia";
import RealityStatisticsPanel from "./RealityStatisticsPanel";
import {
  searchRealities,
  getRealityIssues,
  type RealitySummary,
  type RealitySearchResult,
  type RealityIssue,
  type RealityIssuesResult,
} from "../lib/universeApi";

import {
  readAtlasPreferences,
  updateAtlasPreferences,
} from "../lib/atlasPreferences";
import { sessionEpoch } from "../lib/authSession";

import "../reality.css";

/** Contextual navigation exposed to the parent workspace. */
export type RealityExplorerHandle = {
  goBack: () => boolean;
};

/** Reader and progress integration for the reality catalog. */
type Props = {
  ref?: Ref<RealityExplorerHandle>;
  onDepthChange: (insideReality: boolean) => void;
  franchise: string;
  refreshKey: number;
  onOpen: (book: Book) => void;
  onTimeline?: () => void;
  onOrders?: () => void;
  artwork?: {coverBookId:string;coverModified:string;coverSize:number};
};

const PAGE_SIZE = 48;

/** Formats a reality identity without duplicating its designation. */
function realityLabel(reality: RealitySummary): string {
  return reality.designation || reality.name;
}

/** Converts matching evidence into a reader-facing status. */
function ownershipLabel(issue: RealityIssue): string {
  const owner = issue.ownership;

  if (owner.bookId) {
    if (owner.collectedEdition) return "In omnibus";
    if (owner.completed) return "Completed";
    if (owner.currentPage > 1) return "In progress";
    return "Owned";
  }

  if (owner.status === "ambiguous") return "Ambiguous match";
  if (owner.status === "uncertain") return "Uncertain match";

  return "Missing";
}

/** Displays a real local cover or an unresolved comic placeholder. */
function RealityComicCard({
  issue,
  disabled,
  onOpen,
}: {
  issue: RealityIssue;
  disabled: boolean;
  onOpen: () => void;
}) {
  const owner = issue.ownership;

  const cover = useCover(
    owner.bookId,
    owner.coverModified,
    owner.coverSize,
    Boolean(owner.bookId),
  );

  return (
    <article className={`reality-comic ${
      owner.bookId ? "is-owned" : "is-unmatched"
    }`}>
      <div className="reality-comic-cover" ref={cover.containerRef}>
        {owner.bookId && cover.state === "image" ? (
          <img
            src={cover.url}
            alt=""
            loading="lazy"
            decoding="async"
            onError={cover.onImageError}
          />
        ) : (
          <div className="reality-cover-placeholder">
            <strong>#{issue.number}</strong>
            <span>{owner.bookId ? "Cover pending" : "No local cover"}</span>
          </div>
        )}

        <span className={`reality-ownership ${
          owner.collectedEdition ? "is-collected" : ""
        }`}>
          {owner.collectedEdition ? "Omnibus cover" : ownershipLabel(issue)}
        </span>
      </div>

      <div className="reality-comic-info">
        <strong>{issue.series} #{issue.number}</strong>

        <small>
          {issue.publisher}
          {issue.startYear ? ` - ${issue.startYear} series` : ""}
        </small>

        {owner.bookId ? (
          <button
            type="button"
            disabled={disabled}
            onClick={onOpen}
          >
            {owner.collectedEdition
              ? "Open omnibus"
              : owner.completed
                ? "Read again"
                : "Read comic"}
          </button>
        ) : (
          <span className="reality-unavailable">
            Not matched to your library
          </span>
        )}
      </div>
    </article>
  );
}

/**
 * Browses documented reality membership independently
 * of fictional chronology and divergence relationships.
 */
export default function RealityExplorer({
  artwork,
  onTimeline,
  onOrders,
  ref,
  onDepthChange,
  franchise,
  refreshKey,
  onOpen,
}: Props) {
  const [initialAtlas] = useState(() =>
    readAtlasPreferences(franchise),
  );
  const [atlasEpoch] = useState(() => sessionEpoch());

  const [search, setSearch] = useState(initialAtlas.search);
  const [query, setQuery] = useState(initialAtlas.search);
  const [realityPage, setRealityPage] = useState(initialAtlas.page);
  const [discovery, setDiscovery] = useState<{
    identity: string;
    result: RealitySearchResult;
  } | null>(null);

  const discoveryIdentity = JSON.stringify([
    franchise, query, realityPage,
  ]);

  const searchPending = search.trim() !== query;

  const currentDiscovery =
    discovery?.identity === discoveryIdentity
      ? discovery.result
      : null;

  const realities = searchPending
    ? []
    : currentDiscovery?.realities ?? [];

  const realityTotalPages = Math.max(
    1, Math.ceil((currentDiscovery?.total ?? 0) / PAGE_SIZE),
  );
  const [selected, setSelected] = useState<RealitySummary | null>(null);
  const [selectedArtwork, setSelectedArtwork] = useState("");
  const [issuePage, setIssuePage] = useState(0);
  const [issues, setIssues] = useState<RealityIssuesResult | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [actionError, setActionError] = useState("");
  const [revision, setRevision] = useState(0);
  const [opening, setOpening] = useState(false);

  const openRequest = useRef<AbortController | null>(null);
  const discoveryScroll = useRef<Array<{
    element: Element;
    top: number;
    left: number;
  }>>([]);
  const restoreScroll = useRef(false);
  const explorerRoot = useRef<HTMLElement>(null);

  /** Saves the committed search and page as one navigation state. */
  useEffect(() => {
    updateAtlasPreferences(
      franchise,
      {
        search: query,
        page: realityPage,
      },
      atlasEpoch,
    );
  }, [franchise, query, realityPage, atlasEpoch]);

  useEffect(() => {
    onDepthChange(Boolean(selected));
    return () => onDepthChange(false);
  }, [selected, onDepthChange]);

  /** Restores discovery scroll after the previous page renders. */
  useLayoutEffect(() => {
    if (selected || loading || error || !restoreScroll.current) {
      return;
    }

    restoreScroll.current = false;

    for (const position of discoveryScroll.current) {
      if (position.element.isConnected) {
        position.element.scrollTop = position.top;
        position.element.scrollLeft = position.left;
      }
    }
  }, [selected, loading, error, realities]);

  useEffect(() => {
    return () => openRequest.current?.abort();
  }, []);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      const next = search.trim();

      if (next !== query) {
        setLoading(true);
        setError("");
        setQuery(next);
        setRealityPage(0);
      }
    }, 250);

    return () => window.clearTimeout(timer);
  }, [search, query]);

  useEffect(() => {
    if (selected || searchPending) return;

    const controller = new AbortController();

    setLoading(true);
    setError("");

    searchRealities(
      franchise,
      query,
      PAGE_SIZE,
      realityPage * PAGE_SIZE,
      controller.signal,
    )
      .then(data => {
        if (controller.signal.aborted) return;

        const lastPage = Math.max(
          0, Math.ceil(data.total / PAGE_SIZE) - 1,
        );

        if (realityPage > lastPage) {
          setRealityPage(lastPage);
          return;
        }

        setDiscovery({
          identity: discoveryIdentity,
          result: data,
        });
      })
      .catch(error => {
        if (controller.signal.aborted) return;

        setError(
          String(error).includes("503")
            ? "The offline reality catalog is not installed."
            : String(error).includes("404")
              ? "Global reality discovery requires an updated Hermes backend."
              : "Unable to load documented realities.",
        );
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });

    return () => controller.abort();
  }, [franchise, query, realityPage, selected, revision, searchPending, discoveryIdentity]);

  useEffect(() => {
    if (!selected) return;

    const controller = new AbortController();

    setLoading(true);
    setError("");

    getRealityIssues(
      selected.id,
      PAGE_SIZE,
      issuePage * PAGE_SIZE,
      controller.signal,
    )
      .then(data => {
        if (!controller.signal.aborted) setIssues(data);
      })
      .catch(() => {
        if (!controller.signal.aborted) {
          setError("Unable to load reality comics.");
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });

    return () => controller.abort();
  }, [selected, issuePage, revision, refreshKey]);

  /** Selects a reality and resets its bounded comic page. */
  function selectReality(reality: RealitySummary) {
    const elements = new Set<Element>();

    let element: Element | null = explorerRoot.current;

    while (element) {
      elements.add(element);
      element = element.parentElement;
    }

    if (document.scrollingElement) {
      elements.add(document.scrollingElement);
    }

    discoveryScroll.current = [...elements].map(element => ({
      element,
      top: element.scrollTop,
      left: element.scrollLeft,
    }));

    restoreScroll.current = false;

    setIssues(null);
    setIssuePage(0);
    setLoading(true);
    setError("");
    setActionError("");
    setSelectedArtwork(realityPlanetArtwork(reality, realities));
    setSelected(reality);
  }

  /** Returns to the current reality discovery page. */
  function backToRealities() {
    openRequest.current?.abort();
    openRequest.current = null;
    setOpening(false);

    restoreScroll.current = true;

    setLoading(true);
    setIssues(null);
    setError("");
    setActionError("");
    setSelectedArtwork("");
    setSelected(null);
  }

  useImperativeHandle(ref, () => ({
    goBack() {
      if (!selected) return false;

      backToRealities();
      return true;
    },
  }));

  /** Loads the current local archive before entering the reader. */
  async function openComic(issue: RealityIssue) {
    if (!issue.ownership.bookId || openRequest.current) return;

    const controller = new AbortController();

    openRequest.current = controller;
    setOpening(true);
    setActionError("");

    try {
      const book = await getBook(
        issue.ownership.bookId,
        controller.signal,
      );

      if (!controller.signal.aborted) onOpen(book);
    } catch {
      if (!controller.signal.aborted) {
        setActionError("Unable to open this comic.");
      }
    } finally {
      if (openRequest.current === controller) {
        openRequest.current = null;
      }

      if (!controller.signal.aborted) setOpening(false);
    }
  }

  const discoveryFailed = Boolean(error) && !searchPending;
  const discoveryBusy = loading || searchPending ||
    (!currentDiscovery && !discoveryFailed);

  const ownedOnPage = issues?.issues.filter(
    issue => Boolean(issue.ownership.bookId),
  ).length ?? 0;

  return (
    <section ref={explorerRoot} className="reality-explorer">
      {selected && <header className="reality-header">
        <div>
          <span className="cosmic-kicker">
            OFFLINE MULTIVERSE ATLAS
          </span>

          <h2>{selected ? realityLabel(selected) : "Explore realities"}</h2>

          <p>
            {selected
              ? (selected.lore?.alternateName || selected.name)
              : "Discover documented alternate worlds and their comics."}
          </p>
        </div>

        <div className="reality-actions">


          <button
            type="button"
            disabled={loading || opening}
            onClick={() => setRevision(value => value + 1)}
          >
            Refresh
          </button>
        </div>
      </header>}

      {selected && <details className="reality-provenance">
  <summary>Catalog information</summary>
  <p>Grand Comics Database. Reality membership does not establish fictional dates, reading sequences or divergence events.</p>
</details>}

      {selected && (
        <div className="reality-detail-overview">
          <div className="reality-world-hero">
            <div className="reality-world-artwork">
              <img
                src={selectedArtwork || realityPlanetArtwork(selected)}
                alt=""
                decoding="async"
              />
            </div>

            <div className="reality-world-identity">
              <small>REALITY ENCYCLOPEDIA</small>
              <h3>{selected.designation || selected.name}</h3>
              <p>{selected.lore?.alternateName || selected.name}</p>

              {selected.lore?.keyPublication && (
                <div className="reality-world-publication">
                  <small>Key publication</small>
                  <strong>{selected.lore.keyPublication}</strong>
                </div>
              )}

              <span className="reality-world-art-note">
                Illustrative planetary artwork
              </span>
            </div>
          </div>
          <section
            className="reality-detail-encyclopedia"
            aria-label="World encyclopedia"
          >


            <RealityEncyclopedia
              key={`${atlasEpoch}:${selected.id}`}
              reality={selected}
              onOpenBook={onOpen}
            />
          </section>


        </div>
      )}

      {selected && (
        <div className="reality-detail-comics-heading">
          <h3>Associated comics</h3>
          <p>
            Explore documented comic associations and
            matches from your local library.
          </p>
        </div>
      )}

      {actionError && <p role="alert">{actionError}</p>}

      {error && selected ? (
        <div className="cosmic-empty" role="alert">
          <p>{error}</p>
          <button onClick={() => setRevision(value => value + 1)}>
            Retry
          </button>
        </div>
      ) : loading && selected ? (
        <div className="cosmic-empty" role="status">
          {selected ? "Matching local comics..." : "Discovering realities..."}
        </div>
      ) : !selected ? (
        <>
          {discoveryFailed && (
            <div className="cosmic-empty" role="alert">
              <p>{error}</p>
              <button onClick={() => {
                setLoading(true);
                setError("");
                setRevision(value => value + 1);
              }}>
                Retry
              </button>
            </div>
          )}

          <PlanetaryAtlas
            franchise={franchise}
            discoveryIdentity={discoveryIdentity}
            statisticsRevision={`${refreshKey}:${revision}`}
            refreshing={discoveryBusy}
            discoveryFailed={discoveryFailed}
            onRefresh={() => {
              setLoading(true);
              setError("");
              setRevision(value => value + 1);
            }}
            realities={discoveryFailed ? [] : realities}
            search={search}
            onSearchChange={setSearch}
            artwork={artwork}
            onExplore={selectReality}
            onOpenBook={onOpen}
            onTimeline={onTimeline}
            onOrders={onOrders}
          />

          {currentDiscovery && !searchPending && !discoveryFailed && (
            <div className="reality-page-summary">
              <span>
                {currentDiscovery.total.toLocaleString()} matching realities
              </span>
            </div>
          )}

          <nav className="pagination" aria-label="Reality pages">
            <button
              disabled={discoveryBusy || discoveryFailed || realityPage === 0}
              onClick={() => {
                setLoading(true);
                setRealityPage(value => value - 1);
              }}
            >
              Previous
            </button>

            <span>
              {discoveryFailed
                ? "Results unavailable"
                : discoveryBusy
                  ? "Loading results"
                  : `Page ${realityPage + 1} of ${realityTotalPages}`}
            </span>

            <button
              disabled={
                discoveryBusy || discoveryFailed ||
                !currentDiscovery ||
                realityPage + 1 >= realityTotalPages
              }
              onClick={() => {
                setLoading(true);
                setRealityPage(value => value + 1);
              }}
            >
              Next
            </button>
          </nav>
        </>
      ) : issues ? (
        <>
          <div className="reality-page-summary">
            <span>{issues.total.toLocaleString()} catalog comics</span>
            <span>{ownedOnPage} matched on this page</span>

          </div>

          {issues.issues.length === 0 ? (
            <div className="cosmic-empty">
              No eligible comic identities in this reality.
            </div>
          ) : (
            <div className="reality-comic-grid">
              {issues.issues.map(issue => (
                <RealityComicCard
                  key={issue.id}
                  issue={issue}
                  disabled={opening}
                  onOpen={() => void openComic(issue)}
                />
              ))}
            </div>
          )}

          <div className="pagination">
            <button
              disabled={issuePage === 0 || opening}
              onClick={() => {
                setLoading(true);
                setIssuePage(value => value - 1);
              }}
            >
              Previous
            </button>

            <span>
              Page {issuePage + 1} of {
                Math.max(1, Math.ceil(issues.total / PAGE_SIZE))
              }
            </span>

            <button
              disabled={
                opening ||
                (issuePage + 1) * PAGE_SIZE >= issues.total
              }
              onClick={() => {
                setLoading(true);
                setIssuePage(value => value + 1);
              }}
            >
              Next
            </button>
          </div>
        </>
      ) : null}

      {selected && (
        <section
          className="reality-detail-statistics"
          aria-label="Optional collection statistics"
        >
          <RealityStatisticsPanel
            key={`${atlasEpoch}:${selected.id}:${refreshKey}:${revision}`}
            realityId={selected.id}
          />
        </section>
      )}
    </section>
  );
}
