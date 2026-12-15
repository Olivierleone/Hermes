import { useState } from "react";
import { type Book } from "../lib/api";
import { getJourney, journeyBook, journeyPosition, journeyState, type JourneyContext } from "../lib/journeyApi";
import "../journey.css";

export default function JourneyReaderBar({context, displayedPage, onOpen, beforeSwitch}: {context: JourneyContext; displayedPage: number; onOpen: (book: Book) => void; beforeSwitch: () => Promise<void>}) {
 const [busy,setBusy]=useState(false);const [error,setError]=useState("");const [completed,setCompleted]=useState(false);
 async function advance(direction: string, complete = false) {
  setBusy(true);setError("");try {
   await beforeSwitch();
   if (complete) {await journeyState(context.id,context.stepId,"complete");setCompleted(true);}
   const result = await journeyPosition(context.id,direction,context.stepId);
   if (result.position === null) {setError(direction === "previous" ? "This is the first step." : "You reached the end of this documented order.");return;}
   const journey = await getJourney(context.id,Math.floor((result.position - 1) / 48) * 48);
   const step = journey.steps.find(s => s.position === result.position);if (!step) throw new Error("The source order changed. Return to the journey.");
   onOpen(await journeyBook(journey,step));
  } catch(e) {setError(e instanceof Error ? e.message : "Unable to advance");} finally {setBusy(false);}
 }
 const atEnd = context.end !== null && displayedPage >= context.end;
 return <section className="journey-reader-bar" aria-label="Reading journey"><span><strong>{context.name}</strong> · Issue {context.position} of {context.total}</span><button disabled={busy} onClick={() => void advance("previous")}>Previous issue</button><button disabled={busy} onClick={() => void advance("next")}>Next issue</button>
  {atEnd && !completed && <button className="journey-primary" disabled={busy} onClick={() => void advance("next",true)}>Verified issue end · Complete and continue</button>}
  {context.end === null && <small>End boundary unknown · mark completion in Reading Orders</small>}{error && <span role="alert">{error}</span>}
 </section>;
}
