import { useEffect, useState } from "react";
import { useCover } from "../hooks/useCover";
import IssueCover from "./IssueCover";

import {
  getBookMetadata,
  pageUrl,
} from "../lib/api";

import type {
  ChronologyNode,
  ChronologyResult,
} from "../lib/universeApi";

import { formatPlacementDate } from "../lib/chronologyLayout";

import { useIssueSynopsis } from "../hooks/useIssueSynopsis";
import { synopsisExcerpt } from "../lib/synopsisExcerpt";

import { useIssueLocation } from "../hooks/useIssueLocation";
import { resolveIssuePreview } from "../lib/issueLocation";
import type { ChronologyIssueLocation } from "../lib/universeApi";

import "../chronology-inspector.css";

/** Properties for the selected story encyclopedia panel. */
type Props = {
  node: ChronologyNode;
  page: ChronologyResult;
  pages: ChronologyResult[];
  opening: boolean;
  onClose: () => void;
  onSelect: (id: string) => void;
  onOpen: () => void;
  onOpenIssue: () => void;
};

/** Displays an identified local issue page on demand. */
function ComicPreview({
  node,
  location,
  loading,
  onRefresh,
}: {
  node: ChronologyNode;
  location: ChronologyIssueLocation | null;
  loading: boolean;
  onRefresh: () => void;
}) {
  const [requested, setRequested] = useState(false);
  const [failed, setFailed] = useState(false);
  const [loaded, setLoaded] = useState(false);

  const target = resolveIssuePreview(node, location);

  if (!node.bookId) return null;

  const caption =
    target?.kind === "original_cover"
      ? "Identified original issue cover"
      : target?.kind === "issue_start"
        ? "Identified first page of this issue"
        : "First page of your local comic file";

  return (
    <section className="story-inspector-preview">
      <h4>Comic preview</h4>

      {loading ? (
        <p className="story-inspector-muted" role="status">
          Checking original issue location...
        </p>
      ) : !target ? (
        <>
          <p className="story-inspector-muted">
            Individual issue location is not established yet.
            Collection artwork will not be presented as
            original issue artwork.
          </p>

          <button type="button" onClick={onRefresh}>
            Check again
          </button>
        </>
      ) : !requested ? (
        <>
          <small className="story-inspector-muted">
            {caption}
            {" | "}
            Archive page {target.page}
          </small>

          <button
            type="button"
            onClick={() => setRequested(true)}
          >
            {target.kind === "original_cover"
              ? "Show original cover"
              : "Show comic page"}
          </button>
        </>
      ) : failed ? (
        <>
          <p className="story-inspector-muted">
            This comic preview could not be loaded.
          </p>

          <button
            type="button"
            onClick={() => {
              setRequested(false);
              setFailed(false);
              setLoaded(false);
              onRefresh();
            }}
          >
            Retry preview
          </button>
        </>
      ) : (
        <figure>
          {!loaded && (
            <small role="status">Loading comic page...</small>
          )}

          <img
            src={pageUrl(node.bookId, target.page)}
            alt={`${caption}: ${node.seriesName} ${node.issueNumber}`}
            loading="lazy"
            decoding="async"
            draggable={false}
            onLoad={() => setLoaded(true)}
            onError={() => setFailed(true)}
          />

          <figcaption>
            {caption}
            {" | "}
            Archive page {target.page}
          </figcaption>
        </figure>
      )}
    </section>
  );
}

/**
 * Presents readable story information before technical provenance.
 *
 * Metadata is requested only for the selected standalone issue.
 * Collection summaries are never substituted for original issues.
 */
export default function ChronologyStoryInspector({
  node,
  page,
  pages,
  opening,
  onClose,
  onSelect,
  onOpen,
  onOpenIssue,
}: Props) {
  const { issue, loading: synopsisLoading } =
    useIssueSynopsis(node.id);

  const {
    location,
    loading: locationLoading,
    refresh: refreshLocation,
  } = useIssueLocation(node);


  useEffect(() => {
    function handleEscape(event: KeyboardEvent) {
      if (event.key === "Escape" && !event.defaultPrevented) {
        onClose();
      }
    }

    document.addEventListener("keydown", handleEscape);

    return () => {
      document.removeEventListener("keydown", handleEscape);
    };
  }, [onClose]);

  const cover = useCover(
    node.bookId || "",
    node.coverModified,
    node.coverSize,
    Boolean(node.bookId && !node.collectedEdition),
  );

  const readingState = !node.bookId
    ? "Not matched"
    : node.collectedEdition
      ? "Available in omnibus"
      : node.completed
        ? "Completed"
        : node.currentPage > 0
          ? "In progress"
          : "Owned - unread";

  const canReadIssue = Boolean(
    node.collectedEdition &&
    location?.status === "located" &&
    typeof location.pageStart === "number" &&
    Number.isSafeInteger(location.pageStart) &&
    location.pageStart >= 1 &&
    location.pageStart <= 20000,
  );

  const [summary, setSummary] = useState("");
  const [publicationYear, setPublicationYear] =
    useState<number | null>(null);

  useEffect(() => {
    if (!node.bookId || node.collectedEdition) return;

    const controller = new AbortController();

    getBookMetadata(node.bookId, controller.signal)
      .then(data => {
        if (controller.signal.aborted) return;

        const text =
          data.overrides.summary ??
          data.extracted?.summary ??
          "";

        const year =
          data.overrides.year ??
          data.extracted?.year ??
          null;

        setSummary(text.trim());

        setPublicationYear(
          year && year > 0 ? year : null,
        );
      })
      .catch(() => {
        // Missing descriptions must not interrupt reading.
      });

    return () => controller.abort();
  }, [node.bookId, node.collectedEdition]);

  const related = new Map<
    string,
    ChronologyResult["connections"][number]
  >();

  for (const item of pages) {
    for (const connection of item.connections ?? []) {
      if (
        connection.fromPlacementId === node.id ||
        connection.toPlacementId === node.id
      ) {
        related.set(connection.id, connection);
      }
    }

    for (const branch of item.branches ?? []) {
      const connection = branch.connection;

      if (
        connection.fromPlacementId === node.id ||
        connection.toPlacementId === node.id
      ) {
        related.set(connection.id, connection);
      }
    }
  }

  const allNodes = pages.flatMap(item => item.nodes);

  const issueYear =
    issue?.publicationYear ?? publicationYear;

  const offlineSummary =
    issue?.stories[0]?.synopsis ?? "";

  const overview = summary || offlineSummary;
  const excerpt = synopsisExcerpt(overview);

  const hasFullSynopsis =
    Boolean(overview && excerpt !== overview.trim()) ||
    Boolean(!summary && issue && issue.stories.length > 1);

  return (
    <aside
      className="chronology-selection story-inspector story-inspector-v7"
      aria-label="Selected story details"
    >
      <button
        type="button"
        className="chronology-selection-close"
        aria-label="Close story details"
        onClick={onClose}
      >
        <span aria-hidden="true">&#215;</span>
      </button>

      <div className="story-inspector-hero">
        <div
          className="story-inspector-artwork book-cover"
          ref={cover.containerRef}
          data-inspector-artwork={node.id}
        >
          {node.collectedEdition ? (
            <IssueCover
              chronology={!node.issueId}
              issueId={node.issueId || node.id}
            />
          ) : node.bookId && cover.state === "image" ? (
            <img
              src={cover.url}
              alt={`${node.seriesName} ${node.issueNumber}`}
              loading="lazy"
              decoding="async"
              onError={cover.onImageError}
            />
          ) : (
            <div className="story-inspector-artwork-placeholder">
              <strong>{node.seriesName || node.title}</strong>
              {node.issueNumber && (
                <span>#{node.issueNumber}</span>
              )}
              <small>Artwork unavailable</small>
            </div>
          )}
        </div>

        <header className="story-inspector-header">
        <span className="cosmic-kicker">
          {page.continuity.name}
        </span>

        <h3>{node.title}</h3>

        <p className="story-inspector-issue">
          {node.seriesName}
          {node.issueNumber
            ? ` #${node.issueNumber}`
            : ""}
          {issueYear
            ? ` (${issueYear})`
            : ""}
        </p>

        {issue?.releaseDate && (
          <p className="story-inspector-release">
            Released {issue.releaseDate}
          </p>
        )}

        <p className="story-inspector-date">
          {formatPlacementDate(
            node,
            page.continuity.calendar,
          )}
        </p>
        <span
          className="story-inspector-reading-state"
          data-state={readingState.toLowerCase().replaceAll(" ", "-")}
        >
          {readingState}
        </span>

        {node.bookId && !node.collectedEdition &&
          !node.completed && node.currentPage > 0 && (
            <small className="story-inspector-muted">
              Last read: page {node.currentPage}
            </small>
          )}
        </header>
      </div>



      {node.bookId && (
        <button
          type="button"
          className="story-inspector-read"
          disabled={opening}
          onClick={canReadIssue ? onOpenIssue : onOpen}
        >
          {opening
            ? "Opening..."
            : node.collectedEdition
              ? canReadIssue
                ? "Read issue"
                : "Open omnibus"
              : node.completed
                ? "Read again"
                : node.currentPage > 0
                  ? "Resume reading"
                  : "Read comic"}
        </button>
      )}

      {canReadIssue && (
        <button
          type="button"
          disabled={opening}
          onClick={onOpen}
        >
          Resume omnibus
        </button>
      )}

      <section className="story-inspector-overview">
        <h4>Story overview</h4>

        {overview ? (
          <>
            <small className="story-inspector-spoiler">
              Contains story spoilers
            </small>

            {!summary && issue?.stories[0]?.title && (
              <h5 className="story-inspector-story-title">
                {issue.stories[0].title}
              </h5>
            )}

            <p className="story-inspector-description">
              {excerpt}
            </p>

            {hasFullSynopsis && (
              <details
                key={node.id}
                className="story-inspector-full-synopsis"
              >
                <summary>Read full synopsis</summary>

                {summary ? (
                  <p className="story-inspector-description">
                    {summary}
                  </p>
                ) : (
                  issue?.stories.map(story => (
                    <article key={story.number}>
                      {story.title && <h5>{story.title}</h5>}

                      <p className="story-inspector-description">
                        {story.synopsis}
                      </p>
                    </article>
                  ))
                )}
              </details>
            )}

            <small className="story-inspector-muted">
              {summary
                ? "From your local comic metadata"
                : "Issue synopsis from Marvel Database"}
            </small>
          </>
        ) : (
          <p className="story-inspector-muted" role="status">
            {synopsisLoading
              ? "Finding story information..."
              : "A story synopsis is not available yet."}
          </p>
        )}
      </section>

      <ComicPreview
        key={JSON.stringify([
          node.id,
          node.bookId,
          node.coverModified,
          node.coverSize,
          location?.pageStart,
          location?.coverPage,
        ])}
        node={node}
        location={location}
        loading={locationLoading}
        onRefresh={refreshLocation}
      />

      {related.size > 0 && (
        <section className="story-inspector-relationships">
          <h4>Connected stories</h4>

          {[...related.values()].map(connection => {
            const otherId =
              connection.fromPlacementId === node.id
                ? connection.toPlacementId
                : connection.fromPlacementId;

            const other = allNodes.find(
              item => item.id === otherId,
            );

            return (
              <div
                key={connection.id}
                className="story-inspector-related"
              >
                {other ? (
                  <button
                    type="button"
                    onClick={() => onSelect(otherId)}
                  >
                    {other.title}
                  </button>
                ) : (
                  <strong>Connected reality or story</strong>
                )}

                <small>
                  {connection.relationship.replaceAll("_", " ")}
                </small>
              </div>
            );
          })}
        </section>
      )}

      <details className="story-inspector-sources">
        <summary>Sources and technical information</summary>

        <p>
          Source: {node.sourceName}
          {node.sourceVersion
            ? ` (${node.sourceVersion})`
            : ""}
        </p>

        {node.sourceReference && (
          <p>{node.sourceReference}</p>
        )}

        <p>
          Date precision: {node.precision}
          {" | "}
          Confidence: {node.confidence}
        </p>

        <p>Local matching: {node.matchStatus}</p>

        {issue && (
          <>
            <p>Synopsis source: {issue.source}</p>
            <p>Article: {issue.articleTitle}</p>
            <p>Source revision: {issue.revisionId}</p>
            <p>{issue.sourceUrl}</p>
            <p>
              Original issue identity supported by the
              offline comic catalog. Synopsis text is
              sourced independently of fictional chronology.
            </p>
          </>
        )}

        {node.notes && <p>{node.notes}</p>}

        {node.collectedEdition && (
          <>
            {location?.status === "located" ? (
              <p>
                Issue start: archive page {location.pageStart}
                {" | "}
                Evidence: {location.evidence?.replaceAll("_", " ")}
              </p>
            ) : (
              <p>Individual issue location is not established.</p>
            )}

            {location?.coverPage != null && (
              <p>
                Identified cover: archive page {location.coverPage}
              </p>
            )}

            <p>
              Reading progress currently belongs to
              the complete collected edition.
            </p>
          </>
        )}

        {[...related.values()].map(connection => (
          <div key={connection.id}>
            <p>
              {connection.relationship.replaceAll("_", " ")}
              {" | "}
              {connection.confidence}
            </p>

            <p>{connection.sourceReference}</p>

            {connection.notes && <p>{connection.notes}</p>}
          </div>
        ))}
      </details>
    </aside>
  );
}