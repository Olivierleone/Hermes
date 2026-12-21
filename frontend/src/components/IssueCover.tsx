import { useEffect, useRef, useState } from "react";
import { pageUrl } from "../lib/api";
import { authFetch } from "../lib/authSession";
import { RequestLimiter } from "../lib/coverRequestLimiter";
const issueCoverRequests = new RequestLimiter(1);

// Issue artwork is never substituted silently with its parent edition cover.
export default function IssueCover({issueId, bookId, hidden = false, chronology = false, fallbackPage}: {issueId: string; bookId?: string; hidden?: boolean; chronology?: boolean; fallbackPage?: number}) {
 const root = useRef<HTMLSpanElement>(null);
 const [url, setURL] = useState("");
 const [missing,setMissing] = useState(false);
 const [revision,setRevision] = useState(0);
 useEffect(()=>{const changed=(event:Event)=>{if((event as CustomEvent).detail===issueId)setRevision(v=>v+1);};window.addEventListener("hermes-issue-artwork",changed);return()=>window.removeEventListener("hermes-issue-artwork",changed);},[issueId]);
 useEffect(() => {
  setMissing(false); if (hidden) return;
  const controller = new AbortController(); let objectURL = ""; let started = false; let attempts = 0; let visible = false; let timer: ReturnType<typeof setTimeout> | undefined;
  const load = async () => {
   if (started || !visible || controller.signal.aborted) return; started = true; attempts++;
   try {
    const response = await issueCoverRequests.run(() => authFetch(`/api/${chronology ? "chronology" : "issues"}/${encodeURIComponent(issueId)}/cover${bookId ? `?book=${encodeURIComponent(bookId)}` : ""}`, {signal: controller.signal}), controller.signal);
    if (response.status === 404 && !controller.signal.aborted) setMissing(true); if (!response.ok) {if(response.status===503 && attempts<4){started=false;timer=setTimeout(()=>void load(),2000);}return;}
    const blob = await response.blob(); if (controller.signal.aborted || blob.size > 524288) return;
    objectURL = URL.createObjectURL(blob); setURL(objectURL);
   } catch { /* Honest placeholder on unavailable or deferred artwork. */ }
  };
  const observer = new IntersectionObserver(entries => { visible=entries.some(e => e.isIntersecting); if(visible) void load();else clearTimeout(timer); }, {rootMargin: "120px"});
  if (root.current) observer.observe(root.current);
  return () => {controller.abort();clearTimeout(timer); observer.disconnect(); if (objectURL) URL.revokeObjectURL(objectURL); setURL("");};
 }, [issueId, bookId, hidden, chronology, revision]);
 return <span ref={root} className="journey-issue-cover">{url && !hidden ? <img src={url} alt="Verified issue cover" /> : missing && !hidden && bookId && fallbackPage &&
    Number.isSafeInteger(fallbackPage) && fallbackPage > 0
    ? <img src={pageUrl(bookId,fallbackPage)}
        alt="Automatically selected issue cover"
        loading="lazy" decoding="async"/>
    : <span>{hidden ? "Spoiler hidden" : "Issue cover unavailable"}</span>}</span>;
}
