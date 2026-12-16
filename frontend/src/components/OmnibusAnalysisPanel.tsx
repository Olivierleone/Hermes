import { useEffect, useState } from "react";
import { authFetch } from "../lib/authSession";
import { pageUrl } from "../lib/api";

type CollectionRecoveryResult = {
  metronId: number;
  predicted: number;
  checked: number;
  page?: number;
  distance: number;
  windowGap: number;
  status: string;
};

type Analysis = {
  collectionArtworkEnabled?: boolean;
  collectionArtworkRecovery?: {
    next: number;
    tasks: { next: number; complete: boolean }[];
  } | null;
  collectionArtworkResults?: CollectionRecoveryResult[] | null;

  status: string;
  nextPage?: number;
  skippedPages?: number;
  ocr?: { status: string; failed?: number; next?: number };
  catalog?: {
    status: string;
    editionId?: number;
    issueLinks: number;
    storyLinks: number;
    coverOnlyLinks: number;
    unspecifiedLinks: number;
  };
  proposals?: {
    candidates?: { page: number; signals: string[]; status: string; ocrText?: string; ocrConfidence?: number; ocrError?: string }[];
    truncated?: boolean;
  };
};

export default function OmnibusAnalysisPanel({ bookId }: { bookId: string }) {
  const [result, setResult] = useState<Analysis | null>(null);
  const [revision, setRevision] = useState(0);
  const [error, setError] = useState("");
  const [preview, setPreview] = useState<number | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    let timer: ReturnType<typeof setTimeout> | undefined;
    setResult(null);
    setPreview(null);
    setError("");
    const load = async () => {
      try {
        const response = await authFetch(`/api/books/${encodeURIComponent(bookId)}/analysis`, { signal: controller.signal });
        if (!response.ok) throw new Error("Unable to read analysis status");
        const data: Analysis = await response.json();
        if (controller.signal.aborted) return;
        setResult(data);
        if (data.status === "pending" || data.status === "running") {
          timer = setTimeout(() => void load(), 5000);
        }
      } catch (e) {
        if (!controller.signal.aborted) setError(e instanceof Error ? e.message : "Analysis unavailable");
      }
    };
    void load();
    return () => { controller.abort(); clearTimeout(timer); };
  }, [bookId, revision]);

  async function schedule() {
    setBusy(true);
    setError("");
    try {
      const response = await authFetch(`/api/books/${encodeURIComponent(bookId)}/analysis`, { method: "POST" });
      if (!response.ok) throw new Error("Analysis could not be scheduled. Check source access and library type.");
      setRevision(value => value + 1);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Analysis unavailable");
    } finally {
      setBusy(false);
    }
  }

  const recovery = result?.collectionArtworkRecovery;
  const recoveryResults = result?.collectionArtworkResults ?? [];
  const recoveredCount = recoveryResults.filter(
    item => item.status === "review_required" && (item.page ?? 0) > 0
  ).length;
  const unresolvedCount = recoveryResults.length - recoveredCount;
  const checkedCount = recovery?.tasks.reduce(
    (total, task) => total + task.next, 0
  ) ?? recoveryResults.reduce(
    (total, item) => total + item.checked, 0
  );

  return <section className="omnibus-analysis">
    <h3>Experimental omnibus recognition</h3>
    <p>Comics only. This scans the selected archive in the background and yields to readers. Visual and OCR candidates are not verified covers, identities or story boundaries. OCR is optional and failures remain reviewable.</p>
    <button disabled={busy || result?.status === "running" || result?.status === "pending"} onClick={() => void schedule()}>
      {result?.status === "complete" ? "Check existing analysis" : "Analyze this comic"}
    </button>
    <p role="status">{result?.status ?? "Loading"}
      {result?.nextPage ? ` · ${result.nextPage - 1} physical images inspected` : ""}
      {result?.skippedPages ? ` · ${result.skippedPages} images could not be analyzed` : ""}
    </p>
    {result?.ocr && <p>OCR: {result.ocr.status}{result.ocr.failed ? ` · ${result.ocr.failed} recoverable failures` : ""}</p>}
    {error && <p role="alert">{error}</p>}
    {result?.catalog && <p>Catalog identity: {result.catalog.status.replaceAll("_", " ")}.
      {result.catalog.editionId ? ` Edition ${result.catalog.editionId}. Relationships: ${result.catalog.issueLinks} issue, ${result.catalog.storyLinks} story, ${result.catalog.coverOnlyLinks} cover-only, ${result.catalog.unspecifiedLinks} unspecified. Relationship counts do not establish complete contents or page boundaries.` : ""}
    </p>}
    {result?.proposals?.truncated && <p>Candidate limit reached. This is incomplete coverage.</p>}
    {result?.collectionArtworkEnabled && (
      <section className="collection-recovery-panel">
        <h4>Collection artwork recovery</h4>
        <p>
          Experimental location suggestions based on collection order
          and reference artwork. No issue identities or boundaries
          are automatically verified.
        </p>

        {recovery && (
          <p role="status">
            Recovery windows: {recovery.next}/{recovery.tasks.length}
            {" · "}{checkedCount} page comparisons
          </p>
        )}

        {recoveryResults.length > 0 && (
          <>
            <p>
              {recoveredCount} suggested locations
              {" · "}{unresolvedCount} unresolved or conflicting
            </p>

            <div className="analysis-candidates">
              {recoveryResults.map(item => (
                <button
                  key={item.metronId}
                  disabled={
                    item.status !== "review_required" ||
                    !item.page
                  }
                  onClick={() => {
                    if (
                      item.status === "review_required" &&
                      item.page
                    ) {
                      setPreview(item.page);
                    }
                  }}
                >
                  {item.page
                    ? `Page ${item.page}`
                    : `Predicted page ${item.predicted}`}
                  {" · "}Metron #{item.metronId}
                  {" · "}{item.status.replaceAll("_", " ")}
                  {" · "}Artwork distance {item.distance}
                  {" · "}Window margin {item.windowGap}
                </button>
              ))}
            </div>
          </>
        )}

        {!recovery && recoveryResults.length === 0 && (
          <p>
            No collection recovery tasks available.
            Complete catalog and artwork references are required.
          </p>
        )}
      </section>
    )}

    <div className="analysis-candidates">{result?.proposals?.candidates?.map(candidate =>
      <button key={candidate.page} onClick={() => setPreview(candidate.page)}>
        Page {candidate.page} · {candidate.signals.map(signal => signal.replaceAll("_", " ")).join(", ")} · Review required
        {candidate.ocrText ? ` · OCR: ${candidate.ocrText}${candidate.ocrConfidence ? ` (${Math.round(candidate.ocrConfidence * 100)}%)` : ""}` : candidate.ocrError ? ` · OCR ${candidate.ocrError}` : ""}
      </button>
    )}</div>
    {preview !== null && <div className="issue-page-picker">
      <button onClick={() => setPreview(null)}>Close page preview</button>
      <p>Page {preview} — inspect before making a separate verified mapping.</p>
      <img src={pageUrl(bookId, preview)} alt={`Unverified candidate on archive page ${preview}`} />
    </div>}
  </section>;
}
