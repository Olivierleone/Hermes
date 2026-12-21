import { useState } from "react";
import { getBooks, pageUrl, type Book } from "../lib/api";
import { saveIssueSegment, type IssueEdition } from "../lib/journeyApi";
import { authFetch } from "../lib/authSession";

export default function IssueMappingEditor({issueId, editions, onSaved, defaultBook, candidatePage, alternativePages = []}: {issueId: string; editions: IssueEdition[]; onSaved: () => void; defaultBook?: Book; candidatePage?: number; alternativePages?: number[]}) {
 const [books,setBooks] = useState<Book[]>([]); const [selected,setSelected] = useState<IssueEdition | null>(null);
 const [page,setPage] = useState(1); const [preview,setPreview] = useState(false);const [error,setError] = useState("");const [busy,setBusy] = useState(false);
 function select(e: IssueEdition) {setSelected({...e,identityEvidence:"manual"});setPage(e.coverPage ?? e.pageStart ?? 1);setPreview(false);}
 return <details className="issue-mapping-editor"><summary>Modify cover / mapping</summary>
  {defaultBook && (
    <button
      type="button"
      disabled={busy}
      onClick={() => select(
        editions.find(e => e.bookId === defaultBook.id) ?? {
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
          sharedPages: false,
        }
      )}
    >
      Review current omnibus
    </button>
  )}

  {defaultBook && alternativePages.length > 0 && (
    <div className="issue-candidate-import">
      <strong>Alternative recognition candidates</strong>
      {alternativePages.filter(page =>
        Number.isSafeInteger(page) &&
        page >= 1 &&
        page <= defaultBook.pageCount
      ).map(page => (
        <button type="button" key={page} disabled={busy}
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
              sharedPages: false,
            });
            setPage(page);
            setPreview(true);
          }}>
          Inspect alternative page {page}
        </button>
      ))}
    </div>
  )}

  {defaultBook && candidatePage !== undefined && (
    <div className="issue-candidate-import">
      <p>
        Unverified recognition candidate: archive page
        {" "}{candidatePage}
      </p>

      <button
        type="button"
        disabled={
          busy ||
          !Number.isSafeInteger(candidatePage) ||
          candidatePage < 1 ||
          candidatePage > defaultBook.pageCount
        }
        onClick={() => {
          const existing = editions.find(
            e => e.bookId === defaultBook.id
          );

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
            sharedPages: false,
          });

          setPage(candidatePage);
          setPreview(true);
        }}
      >
        Inspect proposed archive page
      </button>

      <small>
        Automatic cover selection does not verify reading boundaries.
        Confirm the artwork and use the page selection controls.
      </small>
    </div>
  )}

  <p>Confirm the issue identity and each boundary independently. Leave unknown fields empty. Saving never changes the archive.</p>
  <form onSubmit={async event => {event.preventDefault();const file = new FormData(event.currentTarget).get("artwork");if (!(file instanceof File)) return;setBusy(true);setError("");try {if(file.size>2*1024*1024)throw new Error("Image limit is 2 MiB");const response=await authFetch(`/api/issues/${encodeURIComponent(issueId)}/artwork`,{method:"PUT",headers:{"Content-Type":file.type},body:file});if(!response.ok)throw new Error("Artwork rejected; use a valid PNG/JPEG within the limits, or retry after reading.");window.dispatchEvent(new CustomEvent("hermes-issue-artwork",{detail:issueId}));onSaved();}catch(e){setError(e instanceof Error?e.message:"Unable to upload artwork");}finally{setBusy(false);}}}>
   <label>Verified individual issue artwork (PNG/JPEG, 2 MiB)<input name="artwork" type="file" accept="image/png,image/jpeg" required /></label><label><input type="checkbox" required /> This is the correct issue cover</label><button disabled={busy}>Upload issue cover</button>
  </form><button disabled={busy} onClick={async()=>{setBusy(true);try{const response=await authFetch(`/api/issues/${encodeURIComponent(issueId)}/artwork`,{method:"DELETE"});if(!response.ok)throw new Error("Unable to remove artwork");window.dispatchEvent(new CustomEvent("hermes-issue-artwork",{detail:issueId}));onSaved();}catch(e){setError(e instanceof Error?e.message:"Unable to remove artwork");}finally{setBusy(false);}}}>Remove uploaded cover</button>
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
  </form>}{error && <p role="alert">{error}</p>}
 </details>;
}
