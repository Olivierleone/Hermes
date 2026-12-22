import { resolveCollectionCovers } from "../lib/collectionCoverSelection";
import {
  COLLECTION_PAGE_SIZE,
  MAX_COLLECTION_ISSUES,
  parseCollectionTotal,
  collectionHasNext,
  clampCollectionOffset,
  collectionVisiblePages,
} from "../lib/collectionPagination";
import { useCover } from "../hooks/useCover";
import {
  readCollectionOffset,
  writeCollectionOffset,
} from "../lib/collectionNavigation";
import { readUniversePreference, writeUniversePreference } from "../lib/universePreferences";
import { lazy, Suspense, useEffect, useRef, useState } from "react";
import {
  collectionScrollKey,
  readCollectionScroll,
  writeCollectionScroll,
  clampCollectionScroll,
  type CollectionScrollScope,
} from "../lib/collectionScroll";
import { authFetch, currentAccount } from "../lib/authSession";
import { getBook, type Book } from "../lib/api";
import type { JourneyStep, IssueEdition } from "../lib/journeyApi";
import IssueCover from "./IssueCover";
import IssueMappingEditor from "./IssueMappingEditor";
import "../journey.css";
import "../collection-edition.css";
import "../collection-details-v7.css";
import OmnibusAnalysisPanel from "./OmnibusAnalysisPanel";
import { BookCharactersPanel } from "./BookCharacters";
const BookShowcase = lazy(() => import("./BookShowcase"));

export default function CollectionIssueNavigator({book,onOpen,onClose}: {book:Book;onOpen:(book:Book)=>void;onClose:()=>void}) {
 const cover = useCover(book.id, book.modified, book.size, true);
 const showcaseAnchor = useRef<HTMLDivElement>(null);
 const issueHeading = useRef<HTMLDivElement>(null);
 const navigatorRoot = useRef<HTMLElement>(null);
 const pendingPageScroll = useRef(false);
 const pendingShowcaseScroll = useRef(false);
 const restoredScrollKey = useRef("");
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
 const [issues,setIssues]=useState<JourneyStep[]>([]);const [offset,setOffset]=useState(()=>readCollectionOffset(book));const [revision,setRevision]=useState(0);const [error,setError]=useState("");const [loading,setLoading]=useState(true);
 const [loadedIssuePage,setLoadedIssuePage]=useState("");
 const issuePageKey = JSON.stringify([book.id,book.modified,book.size,offset]);
 const [totalIssues,setTotalIssues] = useState<number | null>(null);
 const [issueLoadError,setIssueLoadError] = useState("");
 const pageSize = COLLECTION_PAGE_SIZE;
 const currentPage = Math.floor(offset/pageSize)+1;
 const totalPages = totalIssues === null
   ? null
   : Math.ceil(totalIssues/pageSize);
 const pageReady = loadedIssuePage === issuePageKey;
 const paginationBusy = loading || !pageReady || Boolean(issueLoadError);
 const hasNextPage =
   offset+pageSize < MAX_COLLECTION_ISSUES &&
   collectionHasNext(totalIssues,offset,issues.length);

 const visiblePages = collectionVisiblePages(
   totalPages,currentPage,
 );

 function goIssuePage(page:number) {
   if (paginationBusy || !Number.isSafeInteger(page) || page<1) return;
   if (totalPages !== null && page>totalPages) return;
   if (page===currentPage) return;
   if ((page-1)*pageSize >= MAX_COLLECTION_ISSUES) return;
   setCandidateIssue("");
   saveCurrentScroll();
   pendingPageScroll.current = true;
   setOffset((page-1)*pageSize);
 }
 const refreshingIssues = loading && loadedIssuePage === issuePageKey;

 const scrollScope: CollectionScrollScope = {
   accountId: currentAccount()?.id ?? "",
   bookId: book.id,
   modified: book.modified,
   size: book.size,
   tab,
   offset,
 };

 const scrollKey = collectionScrollKey(scrollScope);
 const scrollReady = tab !== "issues" ||
   (pageReady && !loading && !issueLoadError);

 function saveCurrentScroll() {
   if (!scrollScope.accountId ||
       restoredScrollKey.current !== scrollKey ||
       !scrollReady ||
       !navigatorRoot.current?.getClientRects().length) return;

   try {
     writeCollectionScroll(
       sessionStorage,scrollScope,window.scrollY,
     );
   } catch {
     // Browser storage may be unavailable.
   }
 }

 useEffect(() => {
   if (!scrollReady || !scrollScope.accountId) return;

   let frame = 0;
   let saveFrame = 0;

   const save = () => {
     if (saveFrame) return;

     saveFrame = requestAnimationFrame(() => {
       saveFrame = 0;
       saveCurrentScroll();
     });
   };

   frame = requestAnimationFrame(() => {
     if (!navigatorRoot.current?.getClientRects().length) return;

     if (restoredScrollKey.current !== scrollKey) {
       if (tab === "issues" && pendingPageScroll.current) {
         pendingPageScroll.current = false;

         issueHeading.current?.scrollIntoView({
           behavior:"instant",
           block:"start",
         });
       } else if (!pendingShowcaseScroll.current) {
         let saved: number | null = null;

         try {
           saved = readCollectionScroll(
             sessionStorage,scrollScope,
           );
         } catch {
           // Storage is optional.
         }

         if (saved !== null) {
           window.scrollTo({
             top:clampCollectionScroll(
               saved,
               document.documentElement.scrollHeight,
               window.innerHeight,
             ),
             behavior:"instant",
           });
         } else {
           navigatorRoot.current.scrollIntoView({
             behavior:"instant",
             block:"start",
           });
         }
       }

       restoredScrollKey.current = scrollKey;
     }

     window.addEventListener("scroll",save,{passive:true});
     window.addEventListener("pagehide",saveCurrentScroll);
   });

   return () => {
     cancelAnimationFrame(frame);
     cancelAnimationFrame(saveFrame);
     window.removeEventListener("scroll",save);
     window.removeEventListener("pagehide",saveCurrentScroll);
   };
 }, [scrollKey,scrollReady]);

 function changeCollectionTab(next: typeof tab) {
   if (next === tab) return;

   saveCurrentScroll();
   pendingPageScroll.current = false;
   setTab(next);
 }

 useEffect(() => {
   if (pageReady && !loading && !issueLoadError) {
     writeCollectionOffset(book,offset);
   }
 }, [book.id,book.modified,book.size,offset,pageReady,loading,issueLoadError]);
 useEffect(() => {
   const controller = new AbortController();

   setLoading(true);
   setIssueLoadError("");
   setError("");

   void authFetch(
     `/api/books/${encodeURIComponent(book.id)}/issues/prepare?offset=${offset}`,
     {method:"POST",signal:controller.signal}
   ).then(async response => {
     if (!response.ok) {
       throw new Error("Unable to load contained issues");
     }

     const data = await response.json();

     if (controller.signal.aborted) return;

     if (!Array.isArray(data) || data.length>pageSize) {
       throw new Error("Invalid collection response");
     }

     const total = parseCollectionTotal(
       response.headers.get("X-Hermes-Total-Issues"),
       offset,
       data.length,
     );

     setTotalIssues(total);

     if (total !== null && offset>0 && offset>=total) {
       setOffset(clampCollectionOffset(offset,total));
       return;
     }

     setIssues(data);
     setLoadedIssuePage(issuePageKey);

   }).catch(e => {
     if (!controller.signal.aborted) {
       setIssueLoadError(
         e instanceof Error ? e.message : "Unable to load contained issues"
       );
     }
   }).finally(() => {
     if (!controller.signal.aborted) setLoading(false);
   });

   return () => controller.abort();
 }, [book.id,book.modified,book.size,offset,revision]);
 useEffect(() => {
   setSuggestionResult(null);
   setSuggestionError("");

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

     const {pages,conflicts} = resolveCollectionCovers(rows,book.pageCount);
      setSuggestionResult({key:suggestionKey,pages,conflicts});
   }).catch(error => {
     if (!controller.signal.aborted) {
       setSuggestionError(error instanceof Error
         ? error.message : "Recognition suggestions unavailable");
     }
   });

   return () => controller.abort();
 }, [admin,tab,book.id,book.modified,book.size,book.pageCount]);

 async function open(e:IssueEdition){try{const current=await getBook(e.bookId);if(e.status!=="verified"||e.pageStart===null||current.modified!==e.modified||current.size!==e.size)throw new Error("Location changed. Revalidate the mapping.");saveCurrentScroll();onOpen({...current,readerEntry:{page:e.pageStart,sourceModified:e.modified,sourceSize:e.size}});}catch(e){setError(e instanceof Error?e.message:"Unable to open issue");}}

 useEffect(() => {
   if (tab !== "overview" || !showcase ||
        !pendingShowcaseScroll.current) return;

   const frame = requestAnimationFrame(() => {
     pendingShowcaseScroll.current = false;
      showcaseAnchor.current?.scrollIntoView({
       behavior: "instant",
       block: "start",
     });
   });

   return () => cancelAnimationFrame(frame);
 }, [tab, showcase]);

 return <section ref={navigatorRoot} className="collection-issue-navigator"><div className="collection-edition-breadcrumb">
    <button type="button" onClick={()=>{saveCurrentScroll();onClose();}}>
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
          onClick={() => {saveCurrentScroll();onOpen(book);}}>Read omnibus</button>
        <button type="button"
          aria-expanded={tab === "overview" && showcase}
          onClick={() => {
            const opening = tab !== "overview" || !showcase;
            pendingShowcaseScroll.current = opening;
            changeCollectionTab("overview");
            setShowcase(opening);
          }}>
          {tab === "overview" && showcase
            ? "Hide 3D Showcase"
            : "View in 3D"}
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
          onClick={() => changeCollectionTab(value)}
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
        <button type="button" onClick={() => changeCollectionTab("issues")}>
          Browse contained issues
        </button>
        <button type="button" onClick={() => changeCollectionTab("characters")}>
          Explore characters
        </button>
        {admin && (
          <button type="button" onClick={() => changeCollectionTab("intelligence")}>
            Open recognition tools
          </button>
        )}
      </div>
    </section>
  )}
  {tab === "overview" && showcase && (
    <div
      ref={showcaseAnchor}
      style={{ scrollMarginTop: 24 }}
    >
      <Suspense fallback={<p>Loading 3D showcase…</p>}>
        <BookShowcase book={book}/>
      </Suspense>
    </div>
  )}
  {admin && tab === "intelligence" && <OmnibusAnalysisPanel
    bookId={book.id}
    pageCount={book.pageCount}
    onCollectionConfirmed={() => {
      changeCollectionTab("issues");
      setCandidatePage(null);
      setCandidateIssue("");
      pendingPageScroll.current = true;
      setRevision(value => value + 1);
      setOffset(0);
      setError("");
    }}
    onReviewCandidate={page => {
      if (!Number.isSafeInteger(page) ||
          page < 1 || page > book.pageCount) return;

      setCandidatePage(page);
      changeCollectionTab("issues");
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
          disabled={paginationBusy}
          onChange={event =>
            setCandidateIssue(event.target.value)}
        >
          <option value="">Select an issue</option>

          {(pageReady && !issueLoadError ? issues : []).map(issue => (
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

<div ref={issueHeading} style={{scrollMarginTop:80}} className="collection-edition-section-heading">
    <h3>Contained issues</h3>
    {admin && suggestionResult?.key === suggestionKey && (
      <small>{Object.keys(suggestedPages).length} automatically selected covers</small>
    )}
    {admin && suggestionError && (
      <small role="alert">{suggestionError}</small>
    )}
    <span>Original publications</span>
  </div>
  {error&&<p role="alert">{error}</p>}{issueLoadError?<div role="alert" className="collection-page-error">
    <p>{issueLoadError}</p>
    <button disabled={loading} onClick={()=>setRevision(r=>r+1)}>Retry</button>
  </div>:(loading&&!refreshingIssues)||!pageReady?<p role="status">Loading sourced contents…</p>:issues.length===0?<p>No documented contained issues on this page. No page ranges have been inferred.</p>:<div className="collection-issue-grid">{issues.map(issue=><article key={`${issue.id}:${issue.position}`}><IssueCover
      issueId={issue.issueId}
      bookId={book.id}
      fallbackPage={suggestedPages[issue.issueId]}
    />
<h3>{issue.comic.series} #{issue.comic.number}</h3><p>{issue.completed?"Completed":"Not marked completed"}</p>{issue.editions.filter(e=>e.bookId===book.id).map(e=><div key={e.segment}><p>Pages {e.pageStart??"unknown"}–{e.pageEnd??"unknown"} · {e.status}</p><small>Start: {e.startEvidence||"unknown"} · End: {e.endEvidence||"unknown"} · Cover: {e.coverEvidence||"unknown"}</small><button disabled={e.status!=="verified"||e.pageStart===null} onClick={()=>void open(e)}>Read issue</button></div>)}{currentAccount()?.role==="admin"&&<IssueMappingEditor
    defaultBook={book}
    alternativePages={conflictingPages[issue.issueId] ?? []}
    candidatePage={
      candidateIssue === issue.issueId
        ? candidatePage ?? suggestedPages[issue.issueId]
        : suggestedPages[issue.issueId]
    } issueId={issue.issueId} editions={issue.editions.filter(e=>e.bookId===book.id)} onSaved={()=>setRevision(r=>r+1)}/>}</article>)}</div>}
  <div className="collection-pagination">
    {pageReady && !issueLoadError && (
      <p className="collection-pagination-summary" aria-live="polite">
        {issues.length>0
          ? `Showing ${offset+1}–${offset+issues.length}${totalIssues===null?"":` of ${totalIssues}`} issues`
          : totalIssues===0
            ? "0 documented issues"
            : "No issues on this page"}
      </p>
    )}

    <nav className="pagination collection-pagination-controls" aria-label="Collection issue pages">
      <button
        disabled={offset===0||paginationBusy}
        onClick={()=>goIssuePage(currentPage-1)}
      >
        Previous
      </button>

      {visiblePages.map((page,index)=>(
        <span className="collection-page-item" key={page}>
          {index>0 && page-visiblePages[index-1]>1 && (
            <span aria-hidden="true">…</span>
          )}
          <button
            aria-label={`Page ${page}`}
            aria-current={page===currentPage?"page":undefined}
            disabled={paginationBusy||page===currentPage}
            onClick={()=>goIssuePage(page)}
          >
            {page}
          </button>
        </span>
      ))}

      {totalPages===null && <span>Page {currentPage}</span>}

      <button
        disabled={paginationBusy||!hasNextPage}
        onClick={()=>goIssuePage(currentPage+1)}
      >
        Next
      </button>
    </nav>
  </div>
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
