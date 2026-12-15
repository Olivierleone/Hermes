import { useEffect, useState } from "react";
import type { Book } from "../lib/api";
import { currentAccount } from "../lib/authSession";
import { getJourney, journeyBook, journeyPosition, journeyState, playableEdition, startJourney, type Journey, type JourneyStep } from "../lib/journeyApi";
import IssueCover from "./IssueCover";
import IssueMappingEditor from "./IssueMappingEditor";
import "../journey.css";

export default function JourneyView({orderId, onOpen, refreshKey}: {orderId: number; onOpen: (book: Book) => void; refreshKey: number}) {
 const [journey, setJourney] = useState<Journey | null>(null);
 const [id, setID] = useState(""); const [offset, setOffset] = useState(0);
 const [selected, setSelected] = useState(""); const [revision, setRevision] = useState(0);
 const [owned, setOwned] = useState(false); const [spoilers, setSpoilers] = useState(true);
 const [search, setSearch] = useState(""); const [error, setError] = useState(""); const [busy, setBusy] = useState(false);
 useEffect(() => {const c = new AbortController(); setJourney(null); setID(""); setOffset(0); setSelected("");
  startJourney(orderId, c.signal).then(result => {if (!c.signal.aborted) setID(result.id);}).catch(e => {if (!c.signal.aborted) setError(e.message);}); return () => c.abort();
 }, [orderId]);
 useEffect(() => {if (!id) return; const c = new AbortController();
  getJourney(id, offset, c.signal).then(j => {if (!c.signal.aborted) {setJourney(j); setSelected(s => j.steps.some(step => step.id === s) ? s : j.steps.find(step => step.id === j.current)?.id ?? j.steps[0]?.id ?? "");}}).catch(e => {if (!c.signal.aborted) setError(e.message);});return () => c.abort();
 }, [id, offset, revision, refreshKey]);
 async function action(fn: () => Promise<void>) {setBusy(true);setError("");try {await fn();} catch(e) {setError(e instanceof Error ? e.message : "Unable to update journey");} finally {setBusy(false);}}
 async function resume() {if (!journey) return; const target = await journeyPosition(id, "resume"); if (target.position === null) {setError("All known steps are completed or explicitly skipped.");return;} const nextOffset = Math.floor((target.position - 1) / 48) * 48; const j = await getJourney(id, nextOffset);const step = j.steps.find(s => s.position === target.position);setOffset(nextOffset);setJourney(j);if (!step) return;setSelected(step.id); if (!playableEdition(step)) {setError("The next issue is missing or unresolved. Choose an edition, locate it, or explicitly skip it.");return;}onOpen(await journeyBook(j, step, undefined, undefined, true));}
 async function change(step: JourneyStep, command: string) {await journeyState(id, step.id, command);setRevision(r => r + 1);}
 const active = journey?.steps.find(s => s.id === selected);
 const entries = journey?.steps.filter(s => (!owned || s.editions.length > 0) && `${s.comic.series} ${s.comic.number}`.toLowerCase().includes(search.toLowerCase())) ?? [];
 return <section className="guided-journey" aria-label="Guided reading journey">
  <header className="journey-banner"><div><small>DOCUMENTED READING ORDER</small><h2>{journey?.name ?? "Preparing journey…"}</h2><p>{journey?.source} · Source revision: {journey?.version || "Not provided"}</p></div>
   <button className="journey-primary" disabled={!journey || busy} onClick={() => void action(resume)}>{journey?.steps.some(s => s.resume !== null) || journey?.completed ? "Continue Journey" : "Start Journey"}</button>
   {journey && <div><span>{journey.completed} / {journey.total} known order steps completed</span><progress value={journey.completed} max={Math.max(1,journey.total)} /></div>}
  </header>
  {error && <p role="alert">{error}</p>}
  <div className="journey-filters"><input aria-label="Search this order page" placeholder="Search this page" value={search} onChange={e => setSearch(e.target.value)} /><label><input type="checkbox" checked={owned} onChange={e => setOwned(e.target.checked)} /> Owned only</label><label><input type="checkbox" checked={spoilers} onChange={e => setSpoilers(e.target.checked)} /> Hide future artwork</label><small>Source sequence retained; unknown eras are not invented.</small></div>
  <div className="journey-workspace"><ol className="journey-sequence" start={offset + 1}>
   {entries.map(step => <li key={step.id} className={step.id === selected ? "is-selected" : ""}>
    <button onClick={() => setSelected(step.id)} aria-pressed={selected === step.id}><span className="journey-number">{step.position}</span><IssueCover issueId={step.issueId} hidden={spoilers && !step.completed && step.id !== journey?.current} /><span><strong>{step.comic.series} #{step.comic.number}</strong><small>{step.comic.numberKind} {step.comic.startYear ?? ""}</small><small>{step.editions[0]?.title ?? "No verified owned edition"}</small></span><span className="journey-status">{step.completed ? "✓ Completed" : step.skipped ? "Skipped" : step.id === journey?.current ? `Current · ${step.status}` : step.status === "owned" ? "Owned · Upcoming" : step.status === "missing" ? "Missing" : "Unresolved"}</span></button>
   </li>)}
  </ol>
  {active && journey && <aside className="journey-inspector" aria-label="Selected issue details"><button className="journey-mobile-close" onClick={() => setSelected("")}>Close details</button><IssueCover issueId={active.issueId} hidden={spoilers && !active.completed && active.id !== journey.current} /><h3>{active.comic.series} #{active.comic.number}</h3><p>{active.comic.publisher}</p>
   {active.editions.map(e => <div key={`${e.bookId}:${e.segment}`} className="journey-edition"><strong>{e.title}</strong><p>{e.status === "stale" ? "Archive changed — revalidate mapping" : `Pages ${e.pageStart ?? "unknown"}–${e.pageEnd ?? "unknown"}`}</p><small>Identity: {e.identityEvidence || "unknown"} · Start: {e.startEvidence || "unknown"} · End: {e.endEvidence || "unknown"} · Cover: {e.coverEvidence || "unknown"}</small><button disabled={busy || e.status !== "verified" || e.pageStart === null} onClick={() => void action(async () => onOpen(await journeyBook(journey, active, e)))}>Read issue · segment {e.segment}</button></div>)}
   <div className="journey-actions"><button disabled={busy} onClick={() => void action(() => change(active, active.completed ? "uncomplete" : "complete"))}>{active.completed ? "Mark unread / reread" : "Mark issue completed"}</button><button disabled={busy} onClick={() => void action(() => change(active, active.skipped ? "unskip" : "skip"))}>{active.skipped ? "Undo skip" : "Skip for now"}</button></div>
   {currentAccount()?.role === "admin" && <IssueMappingEditor issueId={active.issueId} editions={active.editions} onSaved={() => setRevision(r => r + 1)} />}
  </aside>}
  </div>
  <div className="pagination"><button disabled={offset === 0} onClick={() => setOffset(Math.max(0,offset - 48))}>Previous</button><span>Steps {offset + 1}–{Math.min(offset + 48,journey?.total ?? 0)}</span><button disabled={!journey || offset + 48 >= journey.total} onClick={() => setOffset(offset + 48)}>Next</button></div>
 </section>;
}
