import { useEffect, useState } from "react";
import { authFetch } from "../lib/authSession";
import { pageUrl } from "../lib/api";

import "../omnibus-acceptance.css";

type AcceptanceDecision = {
  page: number;
  metronId?: number;
  issueId?: string;
  status: string;
  reason: string;
};

type IssueAcceptanceRow = {
  issueId: string;
  series: string;
  number: string;
  position: number;
  status: string;
  reason: string;
  candidatePage?: number;
  evidence?: AcceptanceDecision[];
};

type IssueAcceptanceSummary = {
  version: string;
  expected: number;
  candidates: number;
  secondary: number;
  review: number;
  unresolved: number;
  unassignedObservations: number;
  issues: IssueAcceptanceRow[];
};

type AcceptanceReport = {
  issueSummary?: IssueAcceptanceSummary;
  version: string;
  mode: string;
  status: string;
  candidates: number;
  secondary: number;
  review: number;
  decisions?: AcceptanceDecision[];
};

type CollectionRecoveryResult = {
  metronId: number;
  predicted: number;
  checked: number;
  page?: number;
  distance: number;
  windowGap: number;
  status: string;
};

type OCRIssueSuggestion = {
  page: number;
  issueId?: string;
  reviewRequired?: boolean;
  evidence?: { kind: string }[];
};

type Analysis = {
  issueSuggestions?: OCRIssueSuggestion[];
  automaticAcceptance?: AcceptanceReport;
  collectionArtworkEnabled?: boolean;
  collectionArtworkRecovery?: {
    next: number;
    tasks: { next: number; complete: boolean }[];
  } | null;
  collectionArtworkResults?: CollectionRecoveryResult[] | null;

  status: string;
  nextPage?: number;
  totalPages?: number;
  artworkStatus?: string;
  skippedPages?: number;
  ocr?: { status: string; failed?: number; next?: number };
  catalog?: {
    status: string;
    editionId?: number;
    reason?: string;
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

export default function OmnibusAnalysisPanel({ bookId, pageCount, onReviewCandidate, onCollectionConfirmed }: { bookId: string; pageCount?: number; onReviewCandidate?: (page: number) => void; onCollectionConfirmed?: () => void }) {
  const [result, setResult] = useState<Analysis | null>(null);
  const [revision, setRevision] = useState(0);
  const [error, setError] = useState("");
  const [preview, setPreview] = useState<number | null>(null);
  const [busy, setBusy] = useState(false);

  const [collectionIdentity, setCollectionIdentity] = useState<{
    catalog?: Analysis["catalog"];
    modified: string;
    size: number;
    existing: boolean;
  } | null>(null);

  const [confirmBusy, setConfirmBusy] = useState(false);
  const [confirmError, setConfirmError] = useState("");
  const [confirmReviewed, setConfirmReviewed] = useState(false);
  const [confirmedIssues, setConfirmedIssues] = useState<number | null>(null);

  useEffect(() => {
    const controller = new AbortController();

    setCollectionIdentity(null);
    setConfirmReviewed(false);
    setConfirmedIssues(null);
    setConfirmError("");

    void authFetch(
      `/api/books/${encodeURIComponent(bookId)}/collection/identity`,
      { signal: controller.signal }
    ).then(async response => {
      if (!response.ok) {
        throw new Error("Collection identity unavailable");
      }

      const data = await response.json();

      if (!controller.signal.aborted) {
        setCollectionIdentity(data);
      }
    }).catch(error => {
      if (!controller.signal.aborted) {
        setConfirmError(error.message);
      }
    });

    return () => controller.abort();
  }, [bookId]);

  async function confirmCollection() {
    const candidate = collectionIdentity;

    if (!candidate ||
        candidate.existing ||
        candidate.catalog?.status !== "family_candidate" ||
        !candidate.catalog.editionId ||
        !confirmReviewed ||
        confirmBusy) return;

    setConfirmBusy(true);
    setConfirmError("");

    try {
      const response = await authFetch(
        `/api/books/${encodeURIComponent(bookId)}/collection/confirm`,
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            editionId: candidate.catalog.editionId,
            modified: candidate.modified,
            size: candidate.size,
          }),
        }
      );

      if (!response.ok) {
        throw new Error(
          "Confirmation failed. Collection contents or source may have changed."
        );
      }

      const data = await response.json();

      setConfirmedIssues(data.issues);
      setCollectionIdentity({
        ...candidate,
        existing: true,
      });
      setConfirmReviewed(false);

    } catch (error) {
      setConfirmError(
        error instanceof Error ? error.message : "Confirmation failed"
      );
    } finally {
      setConfirmBusy(false);
    }
  }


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

  const [acceptanceFilter,setAcceptanceFilter] =
    useState("all");

  const [acceptancePage,setAcceptancePage] = useState(0);

  const acceptance = result?.automaticAcceptance;
  const issueSummary = acceptance?.issueSummary;

  useEffect(() => {
    setAcceptanceFilter("all");
    setAcceptancePage(0);
  },[bookId]);

  const issueNumberCollator = new Intl.Collator("en", {
    numeric: true,
    sensitivity: "base",
  });

  const acceptanceRows = (issueSummary?.issues ?? [])
    .filter(row =>
      acceptanceFilter === "all" ||
      row.status === acceptanceFilter
    )
    .sort((a, b) =>
      issueNumberCollator.compare(a.series, b.series) ||
      issueNumberCollator.compare(a.number, b.number) ||
      a.position - b.position
    );

  const acceptancePages = Math.max(
    1,Math.ceil(acceptanceRows.length / 24)
  );

  const currentAcceptancePage = Math.min(
    acceptancePage,acceptancePages - 1
  );

  const visibleAcceptanceRows = acceptanceRows.slice(
    currentAcceptancePage * 24,
    (currentAcceptancePage + 1) * 24
  );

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

  const totalValue = result?.totalPages || pageCount || 0;
  const total = Number.isSafeInteger(totalValue) && totalValue > 0
    ? totalValue : 0;

  const inspected = Math.max(
    0,
    Number.isSafeInteger(result?.nextPage)
      ? (result?.nextPage ?? 1) - 1 : 0
  );

  const scanned = total > 0
    ? Math.min(inspected, total) : inspected;

  const remaining = total > 0 ? total - scanned : null;

  const percent = total > 0
    ? scanned / total * 100 : 0;

  const status = result?.status ?? "loading";
  const active = status === "pending" || status === "running";

  const scanFinished = total > 0 && scanned >= total;

  const statusLabel =
    status === "complete" ? "Analysis finished" :
    status === "failed" ? "Analysis interrupted" :
    status === "pending" ? "Queued" :
    status === "running" && scanFinished ? "Processing recognition evidence" :
    status === "running" ? "Scanning archive" :
    status === "stale" ? "Analysis refresh required" :
    status === "not_requested" ? "Ready to analyze" :
    status === "loading" ? "Loading status" :
    status.replaceAll("_", " ");

  const catalogStatus = result?.catalog?.status;
  const ocrStatus = result?.ocr?.status;

  return <section className="omnibus-analysis">

    {(collectionIdentity?.catalog?.status === "family_candidate" ||
      collectionIdentity?.catalog?.status === "family_confirmed") && (
      <section className="omnibus-scan-card">
        <small className="omnibus-scan-kicker">
          COLLECTION IDENTIFICATION
        </small>

        <h3>Collection contents</h3>

        {collectionIdentity.existing ? (
          <>
            <p>
              {confirmedIssues !== null
                ? `${confirmedIssues} documented issues associated.`
                : "Documented collection contents already exist."}
            </p>

            <small>
              Physical page locations still require recognition
              and verification.
            </small>

            <div className="omnibus-scan-actions">
              <button type="button"
                onClick={() => onCollectionConfirmed?.()}>
                View contained issues
              </button>
            </div>
          </>
        ) : (
          <>
            <p>
              Hermes identified a compatible collection family.
              The exact printing is not verified.
            </p>

            <p>
              <a href={`https://www.comics.org/issue/${collectionIdentity.catalog.editionId}/`}
                target="_blank" rel="noopener noreferrer">
                Review documented contents in GCD
              </a>
            </p>

            <p>
              {collectionIdentity.catalog.issueLinks} issue relationships
              {" / "}
              {collectionIdentity.catalog.storyLinks} story relationships
            </p>

            <label style={{
              display: "flex",
              alignItems: "flex-start",
              gap: 10,
              margin: "16px 0",
            }}>
              <input
                type="checkbox"
                checked={confirmReviewed}
                disabled={confirmBusy}
                onChange={event => setConfirmReviewed(event.target.checked)}
              />
              <span>
                I reviewed the catalog contents against this archive.
                Associate these documented issues without verifying
                physical page locations.
              </span>
            </label>

            <div className="omnibus-scan-actions">
              <button type="button"
                className="omnibus-scan-primary"
                disabled={!confirmReviewed || confirmBusy}
                onClick={() => void confirmCollection()}>
                {confirmBusy ? "Confirming..." : "Confirm collection contents"}
              </button>
            </div>
          </>
        )}
      </section>
    )}

    {confirmError && <p role="alert">{confirmError}</p>}

    <div className="omnibus-scan-card">
      <div className="omnibus-scan-header">
        <div>
          <small className="omnibus-scan-kicker">LIBRARY INTELLIGENCE</small>
          <h3>Omnibus recognition</h3>
          <p>Discover original issues inside this collection.</p>
        </div>

        <span className="omnibus-scan-status" data-status={status}>
          {statusLabel}
        </span>
      </div>

      <div className="omnibus-progress-heading">
        <strong>{total > 0 ? `${percent.toFixed(1)}%` : "--"}</strong>
        <span>
          {total > 0
            ? `${scanned.toLocaleString()} / ${total.toLocaleString()} pages`
            : `${scanned.toLocaleString()} pages inspected`}
        </span>
      </div>

      {total > 0 ? (
        <progress
          className="omnibus-scan-progress"
          aria-label="Archive scanning progress"
          value={scanned}
          max={total}
        />
      ) : active ? (
        <progress
          className="omnibus-scan-progress"
          aria-label="Inspecting archive"
        />
      ) : null}

      <div className="omnibus-scan-metrics">
        <div>
          <small>Inspected</small>
          <strong>{scanned.toLocaleString()}</strong>
        </div>
        <div>
          <small>Remaining</small>
          <strong>{remaining === null ? "--" : remaining.toLocaleString()}</strong>
        </div>
        <div>
          <small>Total pages</small>
          <strong>{total > 0 ? total.toLocaleString() : "--"}</strong>
        </div>
      </div>

      <div className="omnibus-scan-stages">
        <div>
          <span>Archive scanning</span>
          <strong>{scanFinished ? "Complete" : active ? "In progress" : "Not complete"}</strong>
        </div>

        <div>
          <span>Text recognition (OCR)</span>
          <strong>{ocrStatus?.replaceAll("_", " ") ?? "Not started"}</strong>
        </div>

        <div>
          <span>Catalog matching</span>
          <strong>{catalogStatus?.replaceAll("_", " ") ?? "Not started"}</strong>
        </div>

        <div>
          <span>Artwork recognition</span>
          <strong>{result?.artworkStatus?.replaceAll("_", " ") ?? "Not reported"}</strong>
        </div>
      </div>

      {ocrStatus === "unavailable" && (
        <div className="omnibus-scan-notice">
          Text recognition is unavailable on this server.
          Visual candidates can still be reviewed.
        </div>
      )}

      {catalogStatus === "family_confirmed" && (
        <div className="omnibus-scan-notice">
          <strong>Collection membership confirmed</strong>
          <p>
            Documented issues are associated with this archive.
            Recognition can now evaluate their physical locations.
          </p>
          <small>
            Exact printing and page boundaries remain unverified.
          </small>
        </div>
      )}

      {catalogStatus === "family_candidate" && (
        <div className="omnibus-scan-notice">
          <strong>Probable collection identity</strong>
          <p>
            Hermes found a compatible omnibus volume,
            but its exact printing remains unverified.
          </p>
          {result?.catalog?.reason && (
            <p>{result.catalog.reason}</p>
          )}
          {result?.catalog?.editionId && (
            <p>
              <a
                href={`https://www.comics.org/issue/${result.catalog.editionId}/`}
                target="_blank"
                rel="noopener noreferrer"
              >
                Review catalog edition
              </a>
            </p>
          )}
          <small>
            Collection contents require confirmation.
            No issue mappings have been changed.
          </small>
        </div>
      )}

      {catalogStatus &&
        catalogStatus !== "matched" &&
        catalogStatus !== "family_confirmed" &&
        catalogStatus !== "family_candidate" && (
        <div className="omnibus-scan-notice">
          Collection identity has not been confirmed.
          Expected issue matching may be unavailable.
        </div>
      )}

      {result?.proposals?.truncated && (
        <div className="omnibus-scan-notice">
          Candidate limit reached. Recognition coverage is incomplete.
        </div>
      )}

      {error && <p role="alert">{error}</p>}

      <div className="omnibus-scan-actions">
        <button
          type="button"
          className="omnibus-scan-primary"
          disabled={busy || active || status === "loading"}
          onClick={() => void schedule()}>
          {busy ? "Requesting..." :
            active ? "Analysis in progress" :
            status === "complete" ? "Check existing analysis" :
            status === "failed" ? "Retry analysis" :
            "Analyze collection"}
        </button>

        {error && (
          <button type="button"
            onClick={() => setRevision(value => value + 1)}>
            Refresh status
          </button>
        )}

        <small>Runs in the background and prioritizes readers.</small>
      </div>

      <details className="acceptance-evidence">
        <summary>Technical details</summary>
        <p>Job status: {status}</p>
        {result?.catalog?.reason && (
          <p>Catalog explanation: {result.catalog.reason}</p>
        )}
        <p>Skipped images: {result?.skippedPages ?? 0}</p>
        <p>OCR failures: {result?.ocr?.failed ?? 0}</p>
        {result?.catalog?.editionId && (
          <p>Catalog edition: {result.catalog.editionId}.
            Relationships: {result.catalog.issueLinks} issues,
            {" "}{result.catalog.storyLinks} stories,
            {" "}{result.catalog.coverOnlyLinks} cover-only,
            {" "}{result.catalog.unspecifiedLinks} unspecified.
          </p>
        )}
        <p>Recognition suggestions do not establish verified identities
          or reading boundaries.</p>
      </details>
    </div>

        {acceptance && (
      <section className="omnibus-acceptance-dashboard">
        <header>
          <div>
            <small>LIBRARY INTELLIGENCE</small>
            <h4>Issue recognition</h4>
          </div>
          <span className="acceptance-shadow-label">
            Shadow mode
          </span>
        </header>

        <p>
          Expected issue identities and suggested locations.
          No verified mappings or reading boundaries are changed.
        </p>

        {acceptance.status !== "evaluated" || !issueSummary ? (
          <div className="acceptance-notice">
            {acceptance.status === "analysis_incomplete"
              ? "Recognition results will appear after processing."
              : acceptance.status === "catalog_unavailable"
              ? "Collection metadata is required before issues can be identified."
              : acceptance.status.replaceAll("_", " ")}
          </div>
        ) : (
          <>
            <OCREvidenceSummary
              rows={result?.issueSuggestions ?? []}
              expectedIds={issueSummary.issues.map(issue => issue.issueId)}
            />

            <h4>Automatic acceptance (strict)</h4>

            <div className="acceptance-statistics issue-statistics">
              {[
                ["Candidates",issueSummary.candidates,"candidate"],
                ["Secondary",issueSummary.secondary,"secondary"],
                ["Conflicts / review",issueSummary.review,"review"],
                ["Unresolved",issueSummary.unresolved,"unresolved"],
              ].map(([label,count,style]) => (
                <div key={label}
                  className={`acceptance-stat ${style}`}>
                  <small>{label}</small>
                  <strong>{count}</strong>
                </div>
              ))}
            </div>

            {issueSummary.expected > 0 && (
              <div className="acceptance-distribution"
                aria-label="Issue recognition distribution">
                <span className="candidate"
                  style={{flex:issueSummary.candidates}}/>
                <span className="secondary"
                  style={{flex:issueSummary.secondary}}/>
                <span className="review"
                  style={{flex:issueSummary.review}}/>
                <span className="unresolved"
                  style={{flex:issueSummary.unresolved}}/>
              </div>
            )}

            <p className="acceptance-summary">
              {issueSummary.expected} canonical expected issues.
              Collection metadata may be incomplete.
              {" "}
              {issueSummary.unassignedObservations}
              {" "}unassigned observations retained in diagnostics.
            </p>

            <div className="acceptance-filters">
              {[
                ["all","All"],
                ["acceptance_candidate","Candidates"],
                ["secondary_analysis","Secondary"],
                ["manual_review","Review"],
                ["unresolved","Unresolved"],
              ].map(([value,label]) => (
                <button key={value}
                  type="button"
                  aria-pressed={acceptanceFilter === value}
                  onClick={() => {
                    setAcceptanceFilter(value);
                    setAcceptancePage(0);
                  }}>
                  {label}
                </button>
              ))}
            </div>

            <div className="acceptance-decisions">
              {visibleAcceptanceRows.map(row => {
                const pages = Array.from(new Set(
                  (row.evidence ?? [])
                    .map(item => item.page)
                    .filter(page =>
                      Number.isInteger(page) &&
                      page > 0 && page <= 20000
                    )
                )).sort((a,b) => a-b);

                const ocrPages = Array.from(new Set(
                  (result?.issueSuggestions ?? [])
                    .filter(item =>
                      item.issueId === row.issueId &&
                      item.reviewRequired === true &&
                      Number.isSafeInteger(item.page) &&
                      item.page > 0 &&
                      item.page <= total &&
                      ["ocr_issue_number", "omnibus_contents",
                        "canonical_identity_metadata"].every(kind =>
                          item.evidence?.some(e => e.kind === kind)
                        )
                    )
                    .map(item => item.page)
                )).sort((a, b) => a - b);

                const competingOCR = ocrPages.length > 1 ||
                  ocrPages.some(page =>
                    (result?.issueSuggestions ?? []).some(item =>
                      item.page === page &&
                      item.issueId &&
                      item.issueId !== row.issueId
                    )
                  );

                return (
                  <article key={row.issueId}
                    className="acceptance-decision issue-decision">
                    <div className="acceptance-page-number">
                      <small>ISSUE</small>
                      <strong>{row.number || "-"}</strong>
                    </div>

                    <div className="acceptance-decision-copy">
                      <strong>{row.series} #{row.number}</strong>
                      <small>
                        {row.status.replaceAll("_"," ")}
                      </small>
                      <small>
                        {row.reason.replaceAll("_"," ")}
                      </small>

                      {ocrPages.length > 0 && (
                        <div className="acceptance-evidence-pages">
                          <small>
                            {competingOCR
                              ? "Competing OCR locations"
                              : "OCR suggestion"}
                            {" - review required"}
                          </small>
                          {ocrPages.map(page => (
                            <button key={page}
                              type="button"
                              onClick={() => setPreview(page)}>
                              Page {page}
                            </button>
                          ))}
                        </div>
                      )}

                      {pages.length > 0 ? (
                        <div className="acceptance-evidence-pages">
                          {pages.map(page => (
                            <button key={page}
                              type="button"
                              onClick={() => setPreview(page)}>
                              Page {page}
                            </button>
                          ))}
                        </div>
                      ) : (
                        <small>No strict acceptance candidate</small>
                      )}

                      {(row.evidence ?? []).length > 0 && (
                        <details className="acceptance-evidence">
                          <summary>Recognition evidence</summary>
                          {(row.evidence ?? []).map((item,index) => (
                            <p key={index}>
                              {item.page > 0
                                ? `Page ${item.page}: `
                                : ""}
                              {item.reason.replaceAll("_"," ")}
                            </p>
                          ))}
                        </details>
                      )}
                    </div>

                    {pages.length === 1 && onReviewCandidate && (
                      <button type="button"
                        onClick={() =>
                          onReviewCandidate(pages[0])}>
                        Review mapping
                      </button>
                    )}
                  </article>
                );
              })}

              {visibleAcceptanceRows.length === 0 && (
                <p>No issues match this filter.</p>
              )}
            </div>

            {acceptancePages > 1 && (
              <div className="pagination">
                <button
                  disabled={currentAcceptancePage === 0}
                  onClick={() => setAcceptancePage(
                    currentAcceptancePage - 1
                  )}>Previous</button>

                <span>
                  Page {currentAcceptancePage + 1}
                  {" / "}{acceptancePages}
                </span>

                <button
                  disabled={
                    currentAcceptancePage + 1 >= acceptancePages
                  }
                  onClick={() => setAcceptancePage(
                    currentAcceptancePage + 1
                  )}>Next</button>
              </div>
            )}

            <details className="acceptance-evidence">
              <summary>Raw decision diagnostics</summary>
              <p>
                {acceptance.candidates} candidate observations,
                {" "}{acceptance.secondary} secondary observations,
                {" "}{acceptance.review} review observations.
              </p>
            </details>
          </>
        )}
      </section>
    )}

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

    <details className="acceptance-evidence">
      <summary>Raw candidate page diagnostics</summary>
      <div className="analysis-candidates">{result?.proposals?.candidates?.map(candidate =>
      <button key={candidate.page} onClick={() => setPreview(candidate.page)}>
        Page {candidate.page} · {candidate.signals.map(signal => signal.replaceAll("_", " ")).join(", ")} · Review required
        {candidate.ocrText ? ` · OCR: ${candidate.ocrText}${candidate.ocrConfidence ? ` (${Math.round(candidate.ocrConfidence * 100)}%)` : ""}` : candidate.ocrError ? ` · OCR ${candidate.ocrError}` : ""}
      </button>
    )}</div>
    </details>
    {preview !== null && <div className="issue-page-picker">
      <button onClick={() => setPreview(null)}>Close page preview</button>
      <p>Page {preview} — inspect before making a separate verified mapping.</p>
            {onReviewCandidate && (
        <button
          type="button"
          onClick={() => onReviewCandidate(preview)}
        >
          Review candidate in issue mapper
        </button>
      )}
      <img src={pageUrl(bookId, preview)} alt={`Unverified candidate on archive page ${preview}`} />
    </div>}
  </section>;
}


function OCREvidenceSummary({
  rows,
  expectedIds,
}: {
  rows: OCRIssueSuggestion[];
  expectedIds: string[];
}) {
  const expected = new Set(expectedIds);
  const byIssue = new Map<string,Set<number>>();
  const byPage = new Map<number,Set<string>>();

  for (const row of rows) {
    if (!row.issueId || !expected.has(row.issueId) ||
        !Number.isSafeInteger(row.page) || row.page < 1) continue;

    if (!byPage.has(row.page)) {
      byPage.set(row.page,new Set());
    }
    byPage.get(row.page)!.add(row.issueId);

    const evidence = row.evidence?.map(e => e.kind) ?? [];

    if (!row.reviewRequired ||
        !evidence.includes("ocr_issue_number") ||
        !evidence.includes("omnibus_contents") ||
        !evidence.includes("canonical_identity_metadata")) continue;

    if (!byIssue.has(row.issueId)) {
      byIssue.set(row.issueId,new Set());
    }
    byIssue.get(row.issueId)!.add(row.page);
  }

  let unique = 0;
  let conflicts = 0;

  for (const locations of byIssue.values()) {
    if (locations.size === 1 &&
        Array.from(locations).every(page =>
          byPage.get(page)?.size === 1
        )) {
      unique++;
    } else {
      conflicts++;
    }
  }

  const missing = expected.size - unique - conflicts;
  const coverage = expected.size
    ? ((unique + conflicts) / expected.size * 100).toFixed(1)
    : "0.0";

  return (
    <section className="omnibus-acceptance-dashboard">
      <h4>Detected issue locations (OCR)</h4>
      <p>
        {unique + conflicts} of {expected.size} expected issues
        have reviewable OCR evidence ({coverage}%).
      </p>
      <div className="acceptance-statistics issue-statistics">
        {[
          ["Unique suggestions",unique,"secondary"],
          ["Competing locations",conflicts,"review"],
          ["Missing OCR evidence",missing,"unresolved"],
        ].map(([label,count,style]) => (
          <div key={label} className={`acceptance-stat ${style}`}>
            <small>{label}</small>
            <strong>{count}</strong>
          </div>
        ))}
      </div>
      <p className="acceptance-summary">
        Suggested artwork and competing locations are available
        in the Issues tab. OCR coverage is not verified accuracy.
      </p>
    </section>
  );
}
