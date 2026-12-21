import { useEffect, useRef, useState } from "react";
import { getBooks, pageUrl, type Book } from "../lib/api";
import { saveIssueSegment, saveIssueCoverPage, type IssueEdition } from "../lib/journeyApi";
import { authFetch, currentAccount } from "../lib/authSession";

export default function IssueMappingEditor({issueId, editions, onSaved, defaultBook, candidatePage, alternativePages = []}: {issueId: string; editions: IssueEdition[]; onSaved: () => void; defaultBook?: Book; candidatePage?: number; alternativePages?: number[]}) {
 const [books,setBooks] = useState<Book[]>([]); const [selected,setSelected] = useState<IssueEdition | null>(null);
 const [page,setPage] = useState(1); const [preview,setPreview] = useState(false);const [error,setError] = useState("");const [busy,setBusy] = useState(false);
 function select(e: IssueEdition) {setSelected({...e,identityEvidence:"manual"});setPage(e.coverPage ?? e.pageStart ?? 1);setPreview(false);}
 const dialogRef = useRef<HTMLDialogElement>(null);

 const [editorOpen,setEditorOpen] = useState(false);

 const [coverSaved,setCoverSaved] = useState(false);

 useEffect(() => {
   if (!coverSaved) return;
   const timer = window.setTimeout(() => setCoverSaved(false), 4000);
   return () => window.clearTimeout(timer);
 }, [coverSaved]);


 const storageKey = JSON.stringify([
   "hermes.issue-cover-editor",
   currentAccount()?.id ?? "",
   defaultBook?.id ?? "journey",
   defaultBook?.modified ?? "",
   issueId
 ]);

 useEffect(() => {
   try {
     const raw = sessionStorage.getItem(storageKey);
     if (!raw) return;

     const saved = JSON.parse(raw);
     const edition = editions.find(e =>
       e.bookId === saved.bookId &&
       e.segment === saved.segment &&
       e.modified === saved.modified &&
       e.size === saved.size &&
       e.status !== "stale"
     );

     if (!edition ||
         !Number.isSafeInteger(saved.page) ||
         saved.page < 1 ||
         saved.page > edition.pageCount) {
       sessionStorage.removeItem(storageKey);
       return;
     }

     setSelected(edition);
     setPage(saved.page);
     setPreview(true);

     if (dialogRef.current && !dialogRef.current.open) {
       dialogRef.current.showModal();
     }

     setEditorOpen(true);
   } catch {
     // Temporary editor state must never prevent opening the library.
   }
 }, [storageKey]);

 useEffect(() => {
   if (!editorOpen || !selected) return;

   try {
     sessionStorage.setItem(storageKey, JSON.stringify({
       bookId: selected.bookId,
       segment: selected.segment,
       modified: selected.modified,
       size: selected.size,
       page
     }));
   } catch {
     // Storage may be unavailable in restricted browsers.
   }
 }, [editorOpen,selected,page,storageKey]);


 function currentEdition(): IssueEdition | null {
   if (!defaultBook) return null;

   return editions.find(e => e.bookId === defaultBook.id) ?? {
     bookId: defaultBook.id,
     title: defaultBook.title,
     modified: defaultBook.modified,
     size: defaultBook.size,
     pageCount: defaultBook.pageCount,
     segment: 1,
     pageStart: null,
     pageEnd: null,
     coverPage: null,
     identityEvidence: "manual",
     startEvidence: "",
     endEvidence: "",
     coverEvidence: "",
     status: "unresolved",
     sharedPages: false
   };
 }

 async function saveCover() {
   if (!selected || busy || !Number.isSafeInteger(page) ||
       page < 1 || page > selected.pageCount) return;

   const existing = editions.find(e =>
     e.bookId === selected.bookId &&
     e.segment === selected.segment
   );

   if (!existing && selected.segment !== 1) {
     setError("Select an existing edition before saving its cover.");
     return;
   }

   setBusy(true);
   setError("");

   try {
     await saveIssueCoverPage(issueId, {
        bookId: selected.bookId,
        segment: selected.segment,
        coverPage: page,
        modified: selected.modified,
        size: selected.size
      });

     window.dispatchEvent(new CustomEvent(
       "hermes-issue-artwork", {detail: issueId}
     ));

     setCoverSaved(true);
     dialogRef.current?.close();
     onSaved();
   } catch (error) {
      console.error("Hermes cover save failed:", error);
      setError(error instanceof Error ? error.message : String(error));
   } finally {
     setBusy(false);
   }
 }

 return <>
   {coverSaved && (
     <div className="issue-cover-success-toast" role="status">
       <span className="issue-cover-success-icon" aria-hidden="true">
         &#10003;
       </span>
       <div>
         <strong>Cover saved successfully</strong>
         <small>Issue artwork has been updated.</small>
       </div>
       <button type="button"
         aria-label="Dismiss notification"
         onClick={() => setCoverSaved(false)}>
         &times;
       </button>
     </div>
   )}
  <button
    type="button"
    className="issue-mapping-trigger"
    onClick={() => {
      setError("");
      const edition = currentEdition();

      if (edition) {
        select(edition);
        setPage(edition.coverPage ?? candidatePage ?? 1);
        setPreview(true);
      } else {
        setSelected(null);
        setPreview(false);
      }

      dialogRef.current?.showModal();
       setEditorOpen(true);

      dialogRef.current
        ?.querySelector(".issue-mapping-dialog-body")
        ?.scrollTo({top: 0});
    }}
  >
    Modify cover / mapping
  </button>

  <dialog
    ref={dialogRef}
    className="issue-mapping-dialog"
    onClick={event => {
      if (busy || event.target !== event.currentTarget) return;
      const rect = event.currentTarget.getBoundingClientRect();
      if (
        event.clientX < rect.left ||
        event.clientX > rect.right ||
        event.clientY < rect.top ||
        event.clientY > rect.bottom
      ) {
        event.currentTarget.close();
      }
    }}
    aria-label="Modify issue cover and mapping"
    onClose={() => {
      setEditorOpen(false);
      try {
        sessionStorage.removeItem(storageKey);
      } catch {
        // Storage unavailable.
      }
    }}
    onCancel={event => {
      if (busy) event.preventDefault();
    }}
  >
    <header className="issue-mapping-dialog-header">
      <div>
        <h2>Modify issue cover</h2>
        <p>Artwork and archive mapping</p>
      </div>
      <button
        type="button"
        className="issue-mapping-close"
        aria-label="Close editor"
        disabled={busy}
        onClick={() => dialogRef.current?.close()}
      >
        &times;
      </button>
    </header>

    <div className="issue-mapping-editor issue-mapping-dialog-body">
  {defaultBook && (
    <section className="issue-cover-workspace">
      <div className="issue-cover-section-heading">
        <h3>Choose issue artwork</h3>
        <p>Select a recognized cover or browse the archive.</p>
      </div>

      <div className="issue-cover-candidates">
        {Array.from(new Set([
          ...editions.filter(e => e.bookId === defaultBook.id)
            .map(e => e.coverPage),
          candidatePage,
          ...alternativePages
        ])).filter((value): value is number =>
          typeof value === "number" &&
          Number.isSafeInteger(value) &&
          value >= 1 &&
          value <= defaultBook.pageCount
        ).map(value => {
          const saved = editions.some(e =>
            e.bookId === defaultBook.id && e.coverPage === value
          );
          const active = selected?.bookId === defaultBook.id &&
            page === value;

          return (
            <button
              type="button"
              key={value}
              disabled={busy}
              aria-pressed={active}
              className={`issue-cover-option${active ? " is-selected" : ""}`}
              onClick={() => {
                select(editions.find(e => e.bookId === defaultBook.id) ?? {
                  bookId: defaultBook.id,
                  title: defaultBook.title,
                  modified: defaultBook.modified,
                  size: defaultBook.size,
                  pageCount: defaultBook.pageCount,
                  segment: 1,
                  pageStart: null,
                  pageEnd: null,
                  coverPage: null,
                  identityEvidence: "manual",
                  startEvidence: "",
                  endEvidence: "",
                  coverEvidence: "",
                  status: "unresolved",
                  sharedPages: false
                });
                setPage(value);
                setPreview(true);
              }}
            >
              <img
                src={pageUrl(defaultBook.id, value)}
                alt={`Cover candidate, archive page ${value}`}
                loading="lazy"
                decoding="async"
              />
              <span className="issue-cover-option-info">
                <strong>{saved ? "Saved cover" :
                  value === candidatePage ? "Automatic cover" :
                  "Alternative cover"}</strong>
                <small>Archive page {value}</small>
                {active && <span className="issue-cover-selected-label">
                  Selected
                </span>}
              </span>
            </button>
          );
        })}
      </div>

      <button
        type="button"
        disabled={busy}
        onClick={() => {
          const existing = editions.find(e => e.bookId === defaultBook.id);
          select(existing ?? {
            bookId: defaultBook.id,
            title: defaultBook.title,
            modified: defaultBook.modified,
            size: defaultBook.size,
            pageCount: defaultBook.pageCount,
            segment: 1,
            pageStart: null,
            pageEnd: null,
            coverPage: null,
            identityEvidence: "manual",
            startEvidence: "",
            endEvidence: "",
            coverEvidence: "",
            status: "unresolved",
            sharedPages: false
          });
          setPage(existing?.coverPage ?? candidatePage ?? 1);
          setPreview(true);
        }}
      >
        Browse archive pages
      </button>

      {selected && selected.bookId === defaultBook.id && (
        <div className="issue-cover-live-preview">
          <div className="issue-cover-preview-art">
            {preview && page >= 1 && page <= selected.pageCount && (
              <img src={pageUrl(selected.bookId, page)}
                alt={`Archive page ${page}`} />
            )}
          </div>

          <div className="issue-cover-preview-controls">
            <h3>Cover preview</h3>
            <p>Page {page} of {selected.pageCount}</p>

            <label>
              Archive page
              <input type="number" min={1}
                max={selected.pageCount} value={page}
                onChange={event => {
                  setPage(Number(event.target.value));
                  setPreview(true);
                }} />
            </label>

            <div className="issue-cover-page-buttons">
              {[-10, -1, 1, 10].map(delta => (
                <button type="button" key={delta}
                  disabled={busy || page + delta < 1 ||
                    page + delta > selected.pageCount}
                  onClick={() => {
                    setPage(value => value + delta);
                    setPreview(true);
                  }}>
                  {delta > 0 ? `+${delta}` : delta}
                </button>
              ))}
            </div>

            <small>
              Selecting artwork does not verify reading boundaries.
            </small>
          </div>
        </div>
      )}
    </section>
  )}
  <details className="issue-mapping-advanced">
    <summary>Custom artwork</summary>
    <div className="issue-mapping-advanced-content">
  <p>Confirm the issue identity and each boundary independently. Leave unknown fields empty. Saving never changes the archive.</p>
  <form onSubmit={async event => {event.preventDefault();const file = new FormData(event.currentTarget).get("artwork");if (!(file instanceof File)) return;setBusy(true);setError("");try {if(file.size>2*1024*1024)throw new Error("Image limit is 2 MiB");const response=await authFetch(`/api/issues/${encodeURIComponent(issueId)}/artwork`,{method:"PUT",headers:{"Content-Type":file.type},body:file});if(!response.ok)throw new Error("Artwork rejected; use a valid PNG/JPEG within the limits, or retry after reading.");window.dispatchEvent(new CustomEvent("hermes-issue-artwork",{detail:issueId}));onSaved();}catch(e){setError(e instanceof Error?e.message:"Unable to upload artwork");}finally{setBusy(false);}}}>
   <label>Verified individual issue artwork (PNG/JPEG, 2 MiB)<input name="artwork" type="file" accept="image/png,image/jpeg" required /></label><label><input type="checkbox" required /> This is the correct issue cover</label><button disabled={busy}>Upload issue cover</button>
  </form><button disabled={busy} onClick={async()=>{setBusy(true);try{const response=await authFetch(`/api/issues/${encodeURIComponent(issueId)}/artwork`,{method:"DELETE"});if(!response.ok)throw new Error("Unable to remove artwork");window.dispatchEvent(new CustomEvent("hermes-issue-artwork",{detail:issueId}));onSaved();}catch(e){setError(e instanceof Error?e.message:"Unable to remove artwork");}finally{setBusy(false);}}}>Remove uploaded cover</button>
    </div>
  </details>

  <details className="issue-mapping-advanced">
    <summary>Advanced edition and reading boundaries</summary>
    <div className="issue-mapping-advanced-content">
  <form onSubmit={async event => {event.preventDefault();const form = event.currentTarget;setBusy(true);try {const result = await getBooks(String(new FormData(form).get("search")),"",12);setBooks(result.books);}catch {setError("Unable to search editions");}finally{setBusy(false);}}}><input name="search" aria-label="Find physical edition" placeholder="Search owned editions" required /><button disabled={busy}>Find edition</button></form>
  {editions.map(e => <button key={`${e.bookId}:${e.segment}`} onClick={() => select(e)}>{e.title} · segment {e.segment}</button>)}
  {books.map(b => <button key={b.id} onClick={() => select({bookId:b.id,title:b.title,modified:b.modified,size:b.size,pageCount:b.pageCount,segment:1,pageStart:null,pageEnd:null,coverPage:null,identityEvidence:"manual",startEvidence:"",endEvidence:"",coverEvidence:"",status:"unresolved",sharedPages:false})}>{b.title}</button>)}
  {selected && <form onSubmit={async event => {event.preventDefault();setBusy(true);setError("");try {await saveIssueSegment(issueId,selected);window.dispatchEvent(new CustomEvent("hermes-issue-artwork",{detail:issueId}));onSaved();setSelected(null);}catch {setError("Mapping rejected. Check page bounds, archive changes and overlapping ranges.");}finally {setBusy(false);}}}>
   <strong>{selected.title}</strong>
   <label>Segment <input type="number" min={1} max={1000} value={selected.segment} onChange={e => setSelected({...selected,segment:Number(e.target.value)})} /></label>
   {([['pageStart','Verified start'],['pageEnd','Verified end'],['coverPage','Verified issue cover']] as const).map(([field,label]) => <label key={field}>{label}<input type="number" min={1} max={selected.pageCount} value={selected[field] ?? ""} onChange={e => setSelected({...selected,[field]:e.target.value ? Number(e.target.value) : null})} /></label>)}
   <label><input type="checkbox" checked={selected.sharedPages} onChange={e => setSelected({...selected,sharedPages:e.target.checked})} /> These ranges intentionally share pages</label>
   <label>Inspect archive page <input type="number" min={1} max={selected.pageCount} value={page} onChange={e => {setPage(Number(e.target.value));setPreview(false);}} /></label><button type="button" onClick={() => setPreview(true)}>Preview this page</button>
       <div className="issue-mapping-page-navigation">
      {[-10, -1, 1, 10].map(delta => (
        <button
          key={delta}
          type="button"
          disabled={
            busy ||
            page + delta < 1 ||
            page + delta > selected.pageCount
          }
          onClick={() => {
            setPage(value => value + delta);
            setPreview(true);
          }}
        >
          {delta > 0 ? `+${delta}` : delta}
        </button>
      ))}
    </div>

{preview && page >= 1 && page <= selected.pageCount && <div className="issue-page-picker"><img src={pageUrl(selected.bookId,page)} alt={`Archive page ${page}; verify its contents before choosing`} /><button type="button" onClick={() => setSelected({...selected,pageStart:page})}>Use as start</button><button type="button" onClick={() => setSelected({...selected,pageEnd:page})}>Use as end</button><button type="button" onClick={() => setSelected({...selected,coverPage:page})}>Use as issue cover</button></div>}
   <label><input type="checkbox" required /> I verified this issue identity and the entered page evidence</label><button disabled={busy}>Save verified mapping</button>
  </form>}
    </div>
  </details>

  {error && <p className="issue-mapping-error" role="alert">{error}</p>}
     </div>
    <footer className="issue-mapping-dialog-footer">
      <small>Cover changes do not assign new reading boundaries.</small>
      <div className="issue-mapping-footer-actions">
        <button type="button" disabled={busy}
          onClick={() => dialogRef.current?.close()}>
          Cancel
        </button>
        <button type="button"
          className="issue-mapping-save-cover"
          disabled={busy || !selected || !preview ||
            !Number.isSafeInteger(page) ||
            page < 1 || page > selected.pageCount}
          onClick={() => void saveCover()}>
          {busy ? "Working..." : "Save cover"}
        </button>
      </div>
    </footer>
  </dialog>
 </>;
}
