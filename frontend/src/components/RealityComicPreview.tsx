import { useEffect, useRef, useState } from "react";
import { useCover } from "../hooks/useCover";
import { sessionEpoch } from "../lib/authSession";
import {
  getRealityIssues,
  type RealityIssue,
  type RealityIssuesResult,
} from "../lib/universeApi";

const PREVIEW_LIMIT = 6;

function ComicPreviewCard({
  issue,
}: {
  issue: RealityIssue;
}) {
  const owner = issue.ownership;

  const cover = useCover(
    owner.bookId,
    owner.coverModified,
    owner.coverSize,
    Boolean(owner.bookId),
  );

  return (
    <article className="atlas-comic-preview-card">
      <div
        className="atlas-comic-preview-art"
        ref={cover.containerRef}
      >
        {owner.bookId && cover.state === "image" ? (
          <img
            src={cover.url}
            alt=""
            loading="lazy"
            decoding="async"
            onError={cover.onImageError}
          />
        ) : (
          <div className="atlas-comic-preview-placeholder">
            <strong>#{issue.number}</strong>
            <small>
              {!owner.bookId
                ? "No local cover"
                : cover.state === "failed"
                  ? "Cover unavailable"
                  : "Cover pending"}
            </small>
          </div>
        )}

        {owner.bookId && owner.collectedEdition && (
          <span className="atlas-comic-preview-label">
            Omnibus cover
          </span>
        )}
      </div>

      <strong
        className="atlas-comic-preview-title"
        title={`${issue.series} #${issue.number}`}
      >
        {issue.series} #{issue.number}
      </strong>

      <small className="atlas-comic-preview-publisher">
        {issue.publisher}
        {issue.startYear ? ` - ${issue.startYear}` : ""}
      </small>
    </article>
  );
}

export default function RealityComicPreview({
  realityId,
  onExplore,
}: {
  realityId: number;
  onExplore: () => void;
}) {
  const container = useRef<HTMLElement>(null);
  const [activated, setActivated] = useState(false);
  const [revision, setRevision] = useState(0);
  const [result, setResult] =
    useState<RealityIssuesResult | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (activated || !container.current) return;

    if (typeof IntersectionObserver === "undefined") {
      setActivated(true);
      return;
    }

    const observer = new IntersectionObserver(
      entries => {
        if (entries.some(entry => entry.isIntersecting)) {
          setActivated(true);
          observer.disconnect();
        }
      },
      { rootMargin: "120px" },
    );

    observer.observe(container.current);

    return () => observer.disconnect();
  }, [activated]);

  useEffect(() => {
    if (!activated) return;

    const controller = new AbortController();
    const generation = sessionEpoch();

    setResult(null);
    setError("");
    setLoading(true);

    const current = () =>
      !controller.signal.aborted &&
      generation === sessionEpoch();

    async function load() {
      try {
        const page = await getRealityIssues(
          realityId,
          PREVIEW_LIMIT,
          0,
          controller.signal,
        );

        if (!current()) return;

        if (
          !page ||
          page.realityId !== realityId ||
          page.offset !== 0 ||
          !Number.isSafeInteger(page.total) ||
          page.total < 0 ||
          !Array.isArray(page.issues) ||
          page.issues.length > PREVIEW_LIMIT ||
          page.issues.length > page.total
        ) {
          throw new Error("Invalid comic preview response");
        }

        const seen = new Set<number>();

        for (const issue of page.issues) {
          if (
            !issue ||
            !Number.isSafeInteger(issue.id) ||
            issue.id <= 0 ||
            seen.has(issue.id) ||
            typeof issue.series !== "string" ||
            typeof issue.number !== "string" ||
            typeof issue.publisher !== "string" ||
            !issue.ownership ||
            typeof issue.ownership.bookId !== "string" ||
            typeof issue.ownership.coverModified !== "string" ||
            !Number.isSafeInteger(issue.ownership.coverSize) ||
            issue.ownership.coverSize < 0 ||
            typeof issue.ownership.collectedEdition !== "boolean"
          ) {
            throw new Error("Invalid comic preview identity");
          }

          seen.add(issue.id);
        }

        setResult(page);
      } catch {
        if (current()) {
          setError("Associated comics are temporarily unavailable.");
        }
      } finally {
        if (current()) setLoading(false);
      }
    }

    const timer = setTimeout(() => {
      if (current()) void load();
    }, 350);

    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [activated, realityId, revision]);

  return (
    <section
      ref={container}
      className="atlas-comic-preview"
      aria-label="Associated comics"
      aria-busy={loading}
    >
      <div className="atlas-comic-preview-heading">
        <h4>Associated comics</h4>
        <button type="button" onClick={onExplore}>
          View all
        </button>
      </div>

      <p className="atlas-comic-preview-note">
        Documented publications associated with this reality.
      </p>

      {!activated && (
        <p className="atlas-comic-preview-note">
          Comic previews load when visible.
        </p>
      )}

      {loading && (
        <p role="status" className="atlas-comic-preview-note">
          Discovering associated comics...
        </p>
      )}

      {error && (
        <div className="atlas-comic-preview-error">
          <p role="alert">{error}</p>
          <button
            type="button"
            onClick={() => setRevision(value => value + 1)}
          >
            Retry
          </button>
        </div>
      )}

      {result && (
        <>
          <div className="atlas-comic-preview-grid">
            {result.issues.map(issue => (
              <ComicPreviewCard
                key={issue.id}
                issue={issue}
              />
            ))}
          </div>

          {result.issues.length === 0 ? (
            <p className="atlas-comic-preview-note">
              No associated publications are available.
            </p>
          ) : (
            <p className="atlas-comic-preview-note">
              First {result.issues.length} catalog associations.
              Local covers are shown where available.
            </p>
          )}
        </>
      )}
    </section>
  );
}
