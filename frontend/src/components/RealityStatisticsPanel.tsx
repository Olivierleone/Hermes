import { useEffect, useRef, useState } from "react";
import { sessionEpoch } from "../lib/authSession";
import {
  getRealityStatistics,
  type RealityStatistics,
} from "../lib/universeApi";

function percentage(
  numerator: number,
  denominator: number,
): string {
  if (denominator === 0) return "Not applicable";

  return new Intl.NumberFormat(undefined, {
    style: "percent",
    maximumFractionDigits: 1,
  }).format(numerator / denominator);
}

function statisticsError(error: unknown): string {
  const message = String(error);

  if (message.includes("failed: 503")) {
    return "Statistics are busy or unavailable. Please retry.";
  }

  if (message.includes("failed: 504")) {
    return "Calculation timed out. Please retry.";
  }

  if (message.includes("failed: 422")) {
    return "This reality exceeds the supported calculation limit.";
  }

  if (message.includes("failed: 404")) {
    return "Statistics require a supported catalog and backend.";
  }

  return "Unable to calculate collection statistics.";
}

export default function RealityStatisticsPanel({
  realityId,
}: {
  realityId: number;
}) {
  const [expanded, setExpanded] = useState(false);
  const [loading, setLoading] = useState(false);
  const [result, setResult] =
    useState<RealityStatistics | null>(null);
  const [error, setError] = useState("");

  const [generation] = useState(() => sessionEpoch());

  const request = useRef<AbortController | null>(null);

  useEffect(() => {
    return () => {
      request.current?.abort();
      request.current = null;
    };
  }, []);

  function cancel() {
    request.current?.abort();
    request.current = null;
    setLoading(false);
  }

  function toggle() {
    if (expanded) {
      cancel();
      setResult(null);
      setError("");
    }

    setExpanded(!expanded);
  }

  async function calculate() {
    if (
      request.current ||
      generation !== sessionEpoch()
    ) return;

    const controller = new AbortController();
    request.current = controller;

    setLoading(true);
    setResult(null);
    setError("");

    function isCurrent() {
      return (
        request.current === controller &&
        !controller.signal.aborted &&
        generation === sessionEpoch()
      );
    }

    try {
      const data = await getRealityStatistics(
        realityId,
        controller.signal,
      );

      if (isCurrent()) setResult(data);
    } catch (error) {
      if (isCurrent()) {
        setError(statisticsError(error));
      }
    } finally {
      if (isCurrent()) {
        request.current = null;
        setLoading(false);
      }
    }
  }

  if (generation !== sessionEpoch()) return null;

  const rows: Array<[string, number | string]> =
    result ? [
      ["Catalog issues", result.total],
      ["Owned issues", result.owned],
      ["Collection coverage",
        percentage(result.owned, result.total)],
      ["Standalone issues", result.standalone],
      ["Collected issues", result.collected],
      ["Verified completed", result.completed],
      ["In progress", result.inProgress],
      ["Unread / page one", result.unread],
      ["Reading progress unknown", result.progressUnknown],
      ["Missing", result.missing],
      ["Ambiguous matches", result.ambiguous],
      ["Uncertain matches", result.uncertain],
    ] : [];

  return (
    <section className="atlas-collection-statistics">
      <button
        type="button"
        className="atlas-statistics-toggle"
        aria-expanded={expanded}
        onClick={toggle}
      >
        <span>My collection statistics</span>
        <span aria-hidden="true">
          {expanded ? "-" : "+"}
        </span>
      </button>

      {expanded && (
        <div className="atlas-statistics-content">
          {!result && !loading && !error && (
            <p>
              Calculate your library coverage and
              verified reading progress for this reality.
            </p>
          )}

          {loading && (
            <p role="status">
              Calculating collection statistics...
            </p>
          )}

          {error && <p role="alert">{error}</p>}

          {result && (
            <>
              <dl className="atlas-statistics-values">
                {rows.map(([label, value]) => (
                  <div key={label}>
                    <dt>{label}</dt>
                    <dd>
                      {typeof value === "number"
                        ? value.toLocaleString()
                        : value}
                    </dd>
                  </div>
                ))}
              </dl>

              <p className="atlas-statistics-note">
                Counts represent original catalog issues,
                not archive files. Reading progress inside
                collected editions is not inferred from
                archive completion.
              </p>

              <p className="atlas-statistics-note">
                Results reflect the library when calculated.
              </p>
            </>
          )}

          {loading ? (
            <button type="button" onClick={cancel}>
              Cancel calculation
            </button>
          ) : (
            <button
              type="button"
              onClick={() => void calculate()}
            >
              {result
                ? "Refresh statistics"
                : error
                  ? "Retry calculation"
                  : "Calculate statistics"}
            </button>
          )}
        </div>
      )}
    </section>
  );
}
