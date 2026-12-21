import { useCover } from "../hooks/useCover";
import { readUniversePreference, writeUniversePreference } from "../lib/universePreferences";
import { lazy, Suspense, useEffect, useState } from "react";
import { authFetch, currentAccount } from "../lib/authSession";
import { getBook, pageUrl, type Book } from "../lib/api";
import type { JourneyStep, IssueEdition } from "../lib/journeyApi";
import IssueCover from "./IssueCover";
import IssueMappingEditor from "./IssueMappingEditor";
import "../journey.css";
import "../collection-details-v7.css";
import OmnibusAnalysisPanel from "./OmnibusAnalysisPanel";
import { BookCharactersPanel } from "./BookCharacters";
const BookShowcase = lazy(() => import("./BookShowcase"));

export default function CollectionIssueNavigator({book,onOpen,onClose}: {book:Book;onOpen:(book:Book)=>void;onClose:()=>void}) {
 const cover = useCover(book.id, book.modified, book.size, true);
 const [candidatePage,setCandidatePage] =
   useState<number | null>(null);

 const [candidateIssue,setCandidateIssue] =
   useState("");

 useEffect(() => {
   setCandidatePage(null);
   setCandidateIssue("");
 }, [book.id,book.modified,book.size]);

 // HERMES_V7_DETAILS_TABS
 const [showcase,setShowcase]=useState(false);
 const [tab,setTab]=useState<
   "overview" | "issues" | "characters" | "intelligence"
 >(() => {
    const saved = readUniversePreference(`edition.tab.${book.id}`);
    if (saved === "issues" || saved === "characters") return saved;
    if (saved === "intelligence" && currentAccount()?.role === "admin") return saved;
    return "overview";
  });
 const admin = currentAccount()?.role === "admin";

 const [suggestionResult,setSuggestionResult] = useState<{
   key: string;
   pages: Record<string,number>;
   conflicts: Record<string,number[]>;
 } | null>(null);

 const [suggestionError,setSuggestionError] = useState("");
 const [previewIssue,setPreviewIssue] = useState("");

 const suggestionKey = `${book.id}:${book.modified}:${book.size}`;
 const conflictingPages = admin && suggestionResult?.key === suggestionKey
   ? suggestionResult.conflicts : {};

 const suggestedPages = admin && suggestionResult?.key === suggestionKey
   ? suggestionResult.pages : {};


  useEffect(() => {
    writeUniversePreference(`edition.tab.${book.id}`, tab);
  }, [book.id, tab]);

 useEffect(() => {
   if (!admin && tab === "intelligence") {
     setTab("overview");
   }
 }, [admin, tab]);
 const [issues,setIssues]=useState<JourneyStep[]>([]);const [offset,setOffset]=useState(0);const [revision,setRevision]=useState(0);const [error,setError]=useState("");const [loading,setLoading]=useState(true);
 useEffect(()=>{const controller=new AbortController();setLoading(true);void authFetch(`/api/books/${encodeURIComponent(book.id)}/issues/prepare?offset=${offset}`,{method:"POST",signal:controller.signal}).then(async r=>{if(!r.ok)throw new Error("Unable to load contained issues");const data=await r.json();if(!controller.signal.aborted)setIssues(data);}).catch(e=>{if(!controller.signal.aborted)setError(e.message);}).finally(()=>{if(!controller.signal.aborted)setLoading(false);});return()=>controller.abort();},[book.id,offset,revision]);
 useEffect(() => {
   setSuggestionResult(null);
   setSuggestionError("");
   setPreviewIssue("");

   if (!admin || tab !== "issues") return;

   const controller = new AbortController();

   void authFetch(
     `/api/books/${encodeURIComponent(book.id)}/analysis`,
     {signal: controller.signal}
   ).then(async response => {
     if (!response.ok) throw new Error("Recognition suggestions unavailable");

     const data = await response.json();

     if (controller.signal.aborted) return;

     if (data.status !== "complete" ||
         !["matched","family_confirmed"].includes(data.catalog?.status)) return;

     const rows = Array.isArray(data.issueSuggestions)
       ? data.issueSuggestions : [];

     const byIssue = new Map<string,Set<number>>();
     const byPage = new Map<number,Set<string>>();
     const blocked = new Set<string>();
     const reviewLocations = new Map<string,Set<number>>();

     for (const row of rows) {
       if (typeof row.issueId !== "string" || !row.issueId ||
           !Number.isSafeInteger(row.page) ||
           row.page < 1 || row.page > book.pageCount) continue;

       if (!byPage.has(row.page)) byPage.set(row.page,new Set());
       byPage.get(row.page)!.add(row.issueId);

       const evidence = Array.isArray(row.evidence)
         ? row.evidence.map((e: {kind?: string}) => e.kind)
         : [];

       if (row.reviewRequired === true &&
           evidence.includes("ocr_issue_number") &&
           evidence.includes("omnibus_contents") &&
           evidence.includes("canonical_identity_metadata")) {
         if (!reviewLocations.has(row.issueId)) {
           reviewLocations.set(row.issueId,new Set());
         }
         reviewLocations.get(row.issueId)!.add(row.page);
       }

       const reviewOnlyOCR =
         row.state === "ambiguous" &&
         row.reviewRequired === true &&
         evidence.includes("ocr_issue_number") &&
         evidence.includes("omnibus_contents") &&
         evidence.includes("canonical_identity_metadata") &&
         !evidence.includes("collection_duplicate_candidate");

       if ((row.ambiguous || row.state === "ambiguous") &&
           !reviewOnlyOCR) {
         blocked.add(row.issueId);
         continue;
       }

       if (!reviewOnlyOCR &&
           !["probable","verified"].includes(row.state)) continue;

       if (!byIssue.has(row.issueId)) byIssue.set(row.issueId,new Set());
       byIssue.get(row.issueId)!.add(row.page);
     }

     const pages: Record<string,number> = Object.create(null);

     for (const [id,candidates] of byIssue) {
       if (blocked.has(id) || candidates.size !== 1) continue;

       const page = Array.from(candidates)[0];

       if (byPage.get(page)?.size !== 1) continue;

       pages[id] = page;
     }

     const conflicts: Record<string,number[]> = Object.create(null);

     for (const [id,locations] of reviewLocations) {
       if (pages[id]) continue;
       if (locations.size > 1 ||
           Array.from(locations).some(page =>
             (byPage.get(page)?.size ?? 0) > 1
           )) {
         conflicts[id] = Array.from(locations).sort((a,b) => a-b);
       }
     }

     setSuggestionResult({key:suggestionKey,pages,conflicts});
   }).catch(error => {
     if (!controller.signal.aborted) {
       setSuggestionError(error instanceof Error
         ? error.message : "Recognition suggestions unavailable");
     }
   });

   return () => controller.abort();
 }, [admin,tab,book.id,book.modified,book.size,book.pageCount,revision]);

 async function open(e:IssueEdition){try{const current=await getBook(e.bookId);if(e.status!=="verified"||e.pageStart===null||current.modified!==e.modified||current.size!==e.size)throw new Error("Location changed. Revalidate the mapping.");onOpen({...current,readerEntry:{page:e.pageStart,sourceModified:e.modified,sourceSize:e.size}});}catch(e){setError(e instanceof Error?e.message:"Unable to open issue");}}
 return <section className="collection-issue-navigator"><div className="collection-edition-breadcrumb">
    <button type="button" onClick={onClose}>
      <span aria-hidden="true">&larr;</span> Collection
    </button>
  </div>
  <header className="collection-edition-header">
    <div className="collection-edition-art" ref={cover.containerRef}>
      {cover.state === "image" ? (
        <img src={cover.url} alt={book.title}
          onError={cover.onImageError} decoding="async"/>
      ) : (
        <span>Cover unavailable</span>
      )}
    </div>
    <div className="collection-edition-information">
      <span className="collection-edition-kicker">PHYSICAL EDITION</span>
      <h2>{book.title}</h2>
      <div className="collection-edition-metadata">
        <span>{book.pageCount || "Unknown"} pages</span>
        <span>Original archive preserved</span>
      </div>
      <div className="collection-edition-actions">
        <button type="button" className="collection-read-primary"
          onClick={() => onOpen(book)}>Read omnibus</button>
        <button type="button"
          aria-expanded={showcase}
          onClick={() => {
              setTab("overview");
              setShowcase(v => tab === "overview" ? !v : true);
            }}>
          View in 3D
        </button>

      </div>
    </div>
  </header>

  <nav className="collection-details-tabs"
    aria-label="Collection details">
    {(["overview", "issues", "characters", "intelligence"] as const)
      .filter(value => value !== "intelligence" || admin)
      .map(value => (
        <button
          key={value}
          type="button"
          aria-pressed={tab === value}
          onClick={() => setTab(value)}
        >
          {value.charAt(0).toUpperCase() + value.slice(1)}
        </button>
      ))}
  </nav>

  {tab === "overview" && (
    <section className="collection-tab-panel">
      <h3>Edition overview</h3>

      <div className="collection-overview-stats">
        <div>
          <strong>{book.pageCount || "Unknown"}</strong>
          <small>Archive pages</small>
        </div>
        <div>
          <strong>{book.format.toUpperCase()}</strong>
          <small>Archive format</small>
        </div>
        <div>
          <strong>{book.completed ? "Completed" : "Available"}</strong>
          <small>Reading status</small>
        </div>
      </div>

      <div className="collection-overview-links">
        <button type="button" onClick={() => setTab("issues")}>
          Browse contained issues
        </button>
        <button type="button" onClick={() => setTab("characters")}>
          Explore characters
        </button>
        {admin && (
          <button type="button" onClick={() => setTab("intelligence")}>
            Open recognition tools
          </button>
        )}
      </div>
    </section>
  )}
  {tab === "overview" && showcase&&<Suspense fallback={<p>Loading showcase…</p>}><BookShowcase book={book}/></Suspense>}
  {admin && tab === "intelligence" && <OmnibusAnalysisPanel
    bookId={book.id}
    pageCount={book.pageCount}
    onCollectionConfirmed={() => {
      setRevision(value => value + 1);
      setOffset(0);
      setError("");
      setTab("issues");
    }}
    onReviewCandidate={page => {
      if (!Number.isSafeInteger(page) ||
          page < 1 || page > book.pageCount) return;

      setCandidatePage(page);
      setTab("issues");
      setCandidateIssue("");
    }}
  />}
{tab === "characters" && (
    <section className="collection-tab-panel">
      <BookCharacterDisclosure
        key={book.id}
        bookId={book.id}
      />
    </section>
  )}

  {tab === "issues" && (
    <section className="collection-tab-panel">
    {candidatePage !== null && currentAccount()?.role === "admin" && (
    <section className="collection-candidate-review">
      <h3>Review recognition candidate</h3>

      <p>
        Proposed archive page {candidatePage}.
        This is not a verified issue boundary.
      </p>

      <label>
        Associate with a contained issue
        <select
          value={candidateIssue}
          onChange={event =>
            setCandidateIssue(event.target.value)}
        >
          <option value="">Select an issue</option>

          {[...issues].sort((a, b) =>
      a.comic.series.localeCompare(b.comic.series, "en", {numeric: true}) ||
      a.comic.number.localeCompare(b.comic.number, "en", {numeric: true}) ||
      a.position - b.position
    ).map(issue => (
            <option
              key={`${issue.id}:${issue.position}`}
              value={issue.issueId}
            >
              {issue.comic.series} #{issue.comic.number}
            </option>
          ))}
        </select>
      </label>

      <small>
        Choose the correct issue on the current contents page.
        Navigate to another contents page if necessary.
      </small>

      {candidateIssue && (
        <p>
          Open the selected issue's verification editor,
          then inspect the proposed page.
        </p>
      )}

      <button
        type="button"
        onClick={() => {
          setCandidatePage(null);
          setCandidateIssue("");
        }}
      >
        Clear candidate
      </button>
    </section>
  )}

<div className="collection-edition-section-heading">
    <h3>Contained issues</h3>
    {admin && suggestionResult?.key === suggestionKey && (
      <small>{Object.keys(suggestedPages).length} recognition suggestions</small>
    )}
    {admin && suggestionError && (
      <small role="alert">{suggestionError}</small>
    )}
    <span>Original publications</span>
  </div>
  {error&&<p role="alert">{error}</p>}{loading?<p role="status">Loading sourced contents…</p>:issues.length===0?<p>No documented contained issues on this page. No page ranges have been inferred.</p>:<div className="collection-issue-grid">{[...issues].sort((a, b) =>
      a.comic.series.localeCompare(b.comic.series, "en", {numeric: true}) ||
      a.comic.number.localeCompare(b.comic.number, "en", {numeric: true}) ||
      a.position - b.position
    ).map(issue=><article key={`${issue.id}:${issue.position}`}>{admin && suggestedPages[issue.issueId] &&
      !issue.editions.some(e =>
        e.bookId === book.id && e.status === "verified"
      ) ? (
        <div className="collection-suggested-cover">
          <img
            src={pageUrl(book.id,suggestedPages[issue.issueId])}
            alt={`Suggested cover for issue ${issue.comic.number}`}
            loading="lazy"
            decoding="async"
            onError={event => {
              event.currentTarget.style.display = "none";
              event.currentTarget.parentElement?.classList.add(
                "collection-suggested-cover-error"
              );
            }}
          />
          <span>Suggested cover</span>
        </div>
      ) : (
        <IssueCover issueId={issue.issueId} bookId={book.id}/>
      )}
    {admin && conflictingPages[issue.issueId]?.length > 0 &&
      !issue.editions.some(e =>
        e.bookId === book.id && e.status === "verified"
      ) && (
      <div className="collection-recognition-suggestion">
        <small>Competing OCR locations - manual review required</small>
        {conflictingPages[issue.issueId].map(page => (
          <button type="button" key={page} onClick={() => {
            setCandidateIssue(issue.issueId);
            setCandidatePage(page);
            setPreviewIssue(issue.issueId);
          }}>
            Review page {page}
          </button>
        ))}
        {previewIssue === issue.issueId &&
          candidateIssue === issue.issueId &&
          candidatePage !== null && (
          <img
            src={pageUrl(book.id,candidatePage)}
            alt="Unverified competing candidate"
            loading="lazy"
            decoding="async"
            className="collection-candidate-preview"
          />
        )}
      </div>
    )}
    {admin && suggestedPages[issue.issueId] &&
      !issue.editions.some(e =>
        e.bookId === book.id && e.status === "verified"
      ) && (
      <div className="collection-recognition-suggestion">
        <small>Recognition suggestion - review required</small>
        <p>Candidate page {suggestedPages[issue.issueId]}</p>
        <button type="button" onClick={() => {
          setPreviewIssue(previous =>
            previous === issue.issueId ? "" : issue.issueId
          );
          setCandidateIssue(issue.issueId);
          setCandidatePage(suggestedPages[issue.issueId]);
        }}>
          {previewIssue === issue.issueId
            ? "Hide candidate preview" : "Review suggested cover"}
        </button>
        {previewIssue === issue.issueId && (
          <small>Inspect the suggested artwork above before verification.</small>
        )}
      </div>
    )}<h3>{issue.comic.series} #{issue.comic.number}</h3><p>{issue.completed?"Completed":"Not marked completed"}</p>{issue.editions.filter(e=>e.bookId===book.id).map(e=><div key={e.segment}><p>Pages {e.pageStart??"unknown"}–{e.pageEnd??"unknown"} · {e.status}</p><small>Start: {e.startEvidence||"unknown"} · End: {e.endEvidence||"unknown"} · Cover: {e.coverEvidence||"unknown"}</small><button disabled={e.status!=="verified"||e.pageStart===null} onClick={()=>void open(e)}>Read issue</button></div>)}{currentAccount()?.role==="admin"&&<IssueMappingEditor
    defaultBook={book}
    candidatePage={
      candidateIssue === issue.issueId
        ? candidatePage ?? undefined
        : undefined
    } issueId={issue.issueId} editions={issue.editions.filter(e=>e.bookId===book.id)} onSaved={()=>setRevision(r=>r+1)}/>}</article>)}</div>}
  <div className="pagination"><button disabled={offset===0||loading} onClick={()=>setOffset(Math.max(0,offset-48))}>Previous issues</button><button disabled={issues.length<48||loading} onClick={()=>setOffset(offset+48)}>Next issues</button></div>
    </section>
  )}
 </section>;
}


function BookCharacterDisclosure({
    bookId,
}: {
    bookId: string;
}) {
    return (
        <BookCharactersPanel bookId={bookId}/>
    );
}
