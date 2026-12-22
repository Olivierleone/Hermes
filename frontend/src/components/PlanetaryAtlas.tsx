import RealityEncyclopedia from "./RealityEncyclopedia";
import RealityComicPreview from "./RealityComicPreview";
import RealityStatisticsPanel from "./RealityStatisticsPanel";
// HERMES_SILENT_ATLAS_REFRESH
import { useEffect, useMemo, useRef, useState } from "react";
import type { RealitySummary } from "../lib/universeApi";

import {
  readAtlasPreferences,
  updateAtlasPreferences,
} from "../lib/atlasPreferences";
import { sessionEpoch } from "../lib/authSession";
import {
  atlasClientPoint,
  normalizeAtlasViewport,
  zoomAtlasAt,
  moveAtlas,
  pinchAtlas,
  resetAtlasViewport,
  type AtlasPoint,
  type AtlasViewport,
} from "../lib/atlasViewport";
import "../atlas.css";

// Positions are decorative, never chronology or relationship evidence.
// HERMES_TEXTURED_ATLAS_V1
const PLANET_ARTWORK = [
  "amber-crystal.webp",
  "arcane-world.webp",
  "coral-ocean.webp",
  "crystal-portal.webp",
  "crystal-vortex.webp",
  "earth-prime.webp",
  "emerald-ring.webp",
  "frozen-crystal.webp",
  "golden-giant.webp",
  "ice-world.webp",
  "lava-world.webp",
  "magenta-rift.webp",
  "mechanical-world.webp",
  "neon-mechanical.webp",
  "obsidian-molten.webp",
  "ocean-world.webp",
  "shattered-volcanic.webp",
  "silver-tempest.webp",
  "verdant-ring.webp",
  "violet-world.webp",
] as const;

// Artwork is decorative, not a claim about fictional geography.
function assignPlanetArtwork(realities: RealitySummary[]) {
  const result = new Map<string, string>();
  const available: string[] = [...PLANET_ARTWORK];

  const earth = available.find(name =>
    /earth-prime|earth-616|realistic-earth|(^|\/)earth\.webp$/i.test(name)
  );

  const prime = realities.find(r =>
    r.designation?.trim().toLowerCase() === "earth-616"
  );

  if (prime && earth) {
    result.set(String(prime.id), `/multiverse/${earth}`);
    available.splice(available.indexOf(earth), 1);
  }

  for (const reality of realities) {
    const id = String(reality.id);
    if (result.has(id)) continue;

    if (!available.length) {
      result.set(id, planetArtwork(id));
      continue;
    }

    const preferred = planetArtwork(id).replace("/multiverse/", "");
    const preferredIndex = available.indexOf(preferred);
    const index = preferredIndex >= 0 ? preferredIndex : 0;
    const image = available.splice(index, 1)[0];

    result.set(id, `/multiverse/${image}`);
  }

  return result;
}
function realityLabel(reality: RealitySummary): string {
  const name = (
    reality.lore?.alternateName ||
    reality.name ||
    ""
  ).trim();

  if (
    !name ||
    name.toLowerCase() === reality.designation.toLowerCase()
  ) {
    return "Documented reality";
  }

  return name.length > 27
    ? `${name.slice(0, 26)}…`
    : name;
}
export function planetArtwork(id: string | number): string {
  const value = String(id);
  let hash = 2166136261;

  for (let i = 0; i < value.length; i++) {
    hash = Math.imul(hash ^ value.charCodeAt(i), 16777619);
  }

  const index = (hash >>> 0) % PLANET_ARTWORK.length;
  return `/multiverse/${PLANET_ARTWORK[index]}`;
}
export function realityPlanetArtwork(
  reality: RealitySummary,
  realities: RealitySummary[] = [reality],
): string {
  const key = reality.artworkKey;

  if (key && PLANET_ARTWORK.some(name => name === key)) {
    return `/multiverse/${key}`;
  }

  return assignPlanetArtwork(realities).get(String(reality.id))
    || planetArtwork(reality.id);
}

// HERMES_ATLAS_INTERACTION_V2
export function atlasPosition(index: number, count: number) {
  const innerCount = Math.min(5, Math.ceil(count / 3));
  const outerCount = Math.max(1, count - innerCount);
  const inner = index < innerCount;

  const position = inner ? index : index - innerCount;
  const total = inner ? innerCount : outerCount;

  const angle =
    (position / Math.max(1, total)) * Math.PI * 2
    - Math.PI / 2
    + (inner ? 0.28 : 0);

  return {
    x: 850 + Math.cos(angle) * (inner ? 310 : 710),
    y: 600 + Math.sin(angle) * (inner ? 245 : 430),
  };
}
export default function PlanetaryAtlas({franchise, discoveryIdentity, statisticsRevision, realities, search, onSearchChange, discoveryFailed=false, onExplore, onOpenBook, onTimeline, onOrders, onRefresh, refreshing=false}: {franchise: string; discoveryIdentity: string; statisticsRevision: string; realities: RealitySummary[]; search: string; onSearchChange: (value: string) => void; discoveryFailed?: boolean; onExplore:(reality: RealitySummary)=>void; onOpenBook:(book: import("../lib/api").Book)=>void; onTimeline?:()=>void; onOrders?:()=>void; onRefresh?:()=>void; refreshing?:boolean; artwork?: {coverBookId:string;coverModified:string;coverSize:number}}) {

 const root = useRef<HTMLDivElement>(null);

 const [initialAtlas] = useState(() =>
   readAtlasPreferences(franchise),
 );
 const [atlasEpoch] = useState(() => sessionEpoch());

 const [list, setList] = useState(initialAtlas.list);
 const [selection, setSelection] = useState<{
   identity: string;
   id: number | null;
 }>(() => ({
   identity: discoveryIdentity,
   id: initialAtlas.selectedId,
 }));

 const selectedId =
   selection.identity === discoveryIdentity
     ? selection.id
     : null;

 function setSelectedId(id: number | null) {
   setSelection({
     identity: discoveryIdentity,
     id,
   });
 }
 const [viewport, setViewport] = useState<AtlasViewport>(
   () => normalizeAtlasViewport({
     zoom: initialAtlas.zoom,
     pan: initialAtlas.pan,
   }),
 );

 const { zoom, pan } = viewport;
 const svgRef = useRef<SVGSVGElement>(null);

 function changeZoom(delta: number) {
   setViewport(previous =>
     zoomAtlasAt(previous, previous.zoom + delta),
   );
 }



 const selected = useMemo(
   () => realities.find(r => r.id === selectedId) ?? null,
   [realities, selectedId]
 );

 function setSelected(reality: RealitySummary) {
   setSelectedId(reality.id);
 }
 const pointers = useRef(new Map<number, {
   point: AtlasPoint;
   type: string;
 }>());

 useEffect(() => {
   const active = pointers.current;
   return () => active.clear();
 }, [list, discoveryIdentity]);const [error,setError]=useState("");

 // HERMES_ATLAS_STABLE_STATE_V1
 // Discovery results are already filtered by the server.
 const filtered = realities;

 const nodes = useMemo(
   () => filtered.slice(0, 16),
   [filtered]
 );
 const artworkAssignments = useMemo(() => {
   const fallback = assignPlanetArtwork(realities);

   for (const reality of realities) {
     const key = reality.artworkKey;

     if (key && PLANET_ARTWORK.some(name => name === key)) {
       fallback.set(String(reality.id), `/multiverse/${key}`);
     }
   }

   return fallback;
 }, [realities]);
 const spaceRef = useRef<HTMLDivElement>(null);

 /** Invalidates selection from a previous discovery identity. */
 useEffect(() => {
   setSelection(previous =>
     previous.identity === discoveryIdentity
       ? previous
       : { identity: discoveryIdentity, id: null },
   );
 }, [discoveryIdentity]);

 /** Discards unavailable selections after successful discovery. */
 useEffect(() => {
   if (
     !refreshing &&
     !discoveryFailed &&
     selectedId !== null &&
     !realities.some(reality => reality.id === selectedId)
   ) {
     setSelection({
       identity: discoveryIdentity,
       id: null,
     });
   }
 }, [
   realities, selectedId, refreshing,
   discoveryFailed, discoveryIdentity,
 ]);

 /** Account storage already batches server preference writes. */
 useEffect(() => {
   updateAtlasPreferences(
     franchise,
     {
       list,
       selectedId,
       zoom,
       pan,
     },
     atlasEpoch,
   );
 }, [franchise, list, selectedId, zoom, pan, atlasEpoch]);

 useEffect(() => {
   const space = spaceRef.current;
   if (!space || list) return;

   const handleWheel = (event: WheelEvent) => {
     if (event.ctrlKey || event.metaKey) return;
     if ((event.target as Element).closest(".atlas-controls")) return;

     event.preventDefault();

     const svg = svgRef.current;
     if (!svg) return;

     const anchor = atlasClientPoint(
       { x: event.clientX, y: event.clientY },
       svg.getBoundingClientRect(),
     );

     if (!anchor) return;

     const unit = event.deltaMode === 1
       ? 16
       : event.deltaMode === 2
         ? svg.clientHeight
         : 1;

     const delta = event.deltaY * unit;

     setViewport(previous =>
       zoomAtlasAt(
         previous,
         previous.zoom * Math.exp(
           Math.max(-2, Math.min(2, -delta * .0015)),
         ),
         anchor,
       ),
     );
   };

   space.addEventListener("wheel", handleWheel, { passive: false });

   return () => {
     space.removeEventListener("wheel", handleWheel);
   };
 }, [list]);

  function reset() {
   pointers.current.clear();
   setViewport(resetAtlasViewport());
 }

 function finishDrag(pointerId: number) {
   pointers.current.delete(pointerId);
 }
 return <div className="planetary-atlas" ref={root}>
  {/* HERMES_ATLAS_TOOLBAR_V3 */}
<div className="atlas-toolbar">
  <div className="atlas-heading">
    <div className="atlas-heading-icon" aria-hidden="true">
      <svg viewBox="0 0 48 48" width="30" height="30"
        fill="none" aria-hidden="true">
        <g stroke="currentColor" strokeWidth="1.7">
          <circle cx="24" cy="24" r="8"/>
          <ellipse cx="24" cy="24" rx="20" ry="11"
            transform="rotate(-45 24 24)"/>
          <ellipse cx="24" cy="24" rx="20" ry="11"
            transform="rotate(45 24 24)"/>
        </g>
        <g fill="currentColor"
          stroke="var(--theme-selected)" strokeWidth="1.5">
          <circle cx="12" cy="12" r="3.4"/>
          <circle cx="36" cy="12" r="3.4"/>
          <circle cx="36" cy="36" r="3.4"/>
          <circle cx="24" cy="24" r="3"/>
        </g>
      </svg>
    </div>
    <div>
      <h2>Multiverse Atlas</h2>
      <p>Explore alternate realities</p>
    </div>
  </div>

  <div className="atlas-toolbar-actions">
    <label className="atlas-search">
      <svg viewBox="0 0 24 24" width="17" height="17"
        fill="none" stroke="currentColor" strokeWidth="1.7"
        aria-hidden="true">
        <circle cx="10.5" cy="10.5" r="6.5"/>
        <path d="m16 16 5 5"/>
      </svg>
      <input type="search"
        aria-label="Search all realities in this franchise"
        placeholder="Search realities..."
        value={search}
        maxLength={200} onChange={e=>onSearchChange(e.target.value)}/>
    </label>

    <div className="atlas-view-switch"
      role="group" aria-label="Atlas display mode">
      <button type="button"
        aria-pressed={!list}
        onClick={()=>setList(false)}>
        Atlas
      </button>
      <button type="button"
        aria-pressed={list}
        onClick={()=>setList(true)}>
        List
      </button>
    </div>

    {onRefresh&&(
      <button type="button" className="atlas-icon-button"
        aria-label={refreshing?"Refreshing realities":"Refresh realities"} aria-busy={refreshing} disabled={refreshing}
        title={refreshing?"Refreshing...":"Refresh realities"}
        onClick={onRefresh}>
        <svg width="18" height="18" viewBox="0 0 24 24"
          fill="none" stroke="currentColor" strokeWidth="1.6"
          aria-hidden="true">
          <path d="M20 4v5h-5M4 20v-5h5"/>
          <path d="M4 11a8 8 0 0 1 13.7-5.7L20 9M4 15l2.3 3.7A8 8 0 0 0 20 13" strokeLinecap="round" strokeLinejoin="round"/>
        </svg>
      </button>
    )}

    <button type="button" className="atlas-icon-button"
      title="Toggle fullscreen"
      aria-label="Toggle fullscreen"
      onClick={()=>{
        if(document.fullscreenElement===root.current)
          void document.exitFullscreen()
            .catch(()=>setError("Unable to exit fullscreen."));
        else
          void root.current?.requestFullscreen()
            .catch(()=>setError("Fullscreen is unavailable."));
      }}>
      <svg width="18" height="18" viewBox="0 0 24 24"
        fill="none" stroke="currentColor" strokeWidth="1.7"
        aria-hidden="true">
        <path d="M8 3H3v5M16 3h5v5M3 16v5h5M21 16v5h-5"/>
      </svg>
    </button>
  </div>
</div>
  {error&&<p role="alert">{error}</p>}
  {!discoveryFailed && realities.length === 0 && (
    <p className="cosmic-empty" role="status">
      {refreshing
        ? "Discovering realities..."
        : search.trim()
          ? "No realities match your search."
          : "No documented realities are available."}
    </p>
  )}
  <div className="atlas-workspace">
   {list?<div className="atlas-list">{filtered.map(r=><button key={r.id} onClick={()=>setSelected(r)}><strong>{r.designation||r.name}</strong><span>{r.name}</span><small>{realityLabel(r)}</small></button>)}</div>:<div className="atlas-space" ref={spaceRef}>

    <svg
      ref={svgRef}
      viewBox="0 0 1700 1200"
      preserveAspectRatio="xMidYMid meet"
      role="group"
      aria-label="Planetary reality atlas. Orbital placement is decorative."
      onPointerDown={event => {
        const active = pointers.current;

        if (
          event.button !== 0 ||
          active.has(event.pointerId) ||
          active.size >= 2
        ) return;

        if (
          active.size > 0 &&
          (
            event.pointerType !== "touch" ||
            [...active.values()].some(
              pointer => pointer.type !== "touch",
            )
          )
        ) return;

        if (
          (event.target as Element).closest('[role="button"]')
        ) return;

        const point = atlasClientPoint(
          { x: event.clientX, y: event.clientY },
          event.currentTarget.getBoundingClientRect(),
        );

        if (!point) return;

        event.currentTarget.setPointerCapture(
          event.pointerId,
        );

        active.set(event.pointerId, {
          point,
          type: event.pointerType,
        });
      }}
      onPointerMove={event => {
        const active = pointers.current;
        const pointer = active.get(event.pointerId);

        if (!pointer) return;

        const point = atlasClientPoint(
          { x: event.clientX, y: event.clientY },
          event.currentTarget.getBoundingClientRect(),
        );

        if (!point) return;

        const previous = [...active.values()]
          .map(value => value.point);

        active.set(event.pointerId, {
          ...pointer,
          point,
        });

        if (active.size === 2) {
          const current = [...active.values()]
            .map(value => value.point);

          const before: [AtlasPoint, AtlasPoint] = [
            previous[0], previous[1],
          ];

          const after: [AtlasPoint, AtlasPoint] = [
            current[0], current[1],
          ];

          setViewport(value =>
            pinchAtlas(value, before, after),
          );

          return;
        }

        const delta = {
          x: point.x - pointer.point.x,
          y: point.y - pointer.point.y,
        };

        setViewport(value =>
          moveAtlas(value, delta),
        );
      }}
      onPointerUp={event => finishDrag(event.pointerId)}
      onPointerCancel={event => finishDrag(event.pointerId)}
      onLostPointerCapture={event => finishDrag(event.pointerId)}
    >
     <defs><radialGradient id="atlas-planet" cx="30%" cy="25%"><stop offset="0" stopColor="var(--theme-accent)"/><stop offset=".42" stopColor="var(--theme-raised)"/><stop offset="1" stopColor="var(--theme-bg)"/></radialGradient><radialGradient id="atlas-hub"><stop stopColor="var(--theme-accent)" stopOpacity=".55"/><stop offset="1" stopColor="var(--theme-accent)" stopOpacity="0"/></radialGradient></defs>
     <g transform={`translate(${pan.x} ${pan.y}) translate(850 600) scale(${zoom}) translate(-850 -600)`}>
      <g className="atlas-orbits" aria-hidden="true">
  <ellipse cx="850" cy="600" rx="710" ry="430"/>
  <ellipse cx="850" cy="600" rx="310" ry="245"/>
  <circle cx="850" cy="600" r="120"
    fill="url(#atlas-hub)" stroke="none"/>
</g>
      <g aria-hidden="true" className="atlas-hub">
  {/* HERMES_DIMENSIONAL_VORTEX_V1 */}
  <image
    className="atlas-dimensional-vortex"
    href="/multiverse/dimensional-vortex.webp"
    x="725"
    y="475"
    width="250"
    height="250"
    preserveAspectRatio="xMidYMid meet"
  />
  <text x="850" y="732" textAnchor="middle">
    THE MULTIVERSE
  </text>
  <text
    className="atlas-vortex-subtitle"
    x="850"
    y="750"
    textAnchor="middle"
  >
    DIMENSIONAL NEXUS
  </text>
</g>
      {nodes.map((r,i)=>{const p=atlasPosition(i,nodes.length);return <g key={r.id} transform={`translate(${p.x} ${p.y})`} role="button" tabIndex={0} aria-label={`${r.designation||r.name}, ${realityLabel(r)}`} aria-pressed={selected?.id===r.id} className={`atlas-planet ${selected?.id===r.id?"is-selected":""}`} onClick={e=>{e.stopPropagation();setSelected(r);}}
onDoubleClick={e=>{e.stopPropagation();onExplore(r);}}
onPointerDown={e=>e.stopPropagation()}
onKeyDown={e=>{if(e.key==="Enter"||e.key===" "){e.preventDefault();setSelected(r);}}}>
       <rect
  className="atlas-hit-target"
  x="-94" y="-86"
  width="188" height="200"
  rx="20"
  fill="transparent"
  stroke="none"
  pointerEvents="all"
  aria-hidden="true"
/>
<circle className="atlas-halo" r="72"/>
        <image
          className="atlas-planet-art"
          href={artworkAssignments.get(String(r.id)) || planetArtwork(r.id)}
          x="-79" y="-79"
          width="158" height="158"
          preserveAspectRatio="xMidYMid meet"
          aria-hidden="true"
        /><rect className="atlas-planet-label" x="-91" y="65" width="182" height="47" rx="8"/><text textAnchor="middle" y="83">{(r.designation||r.name).slice(0,25)}</text><text className="atlas-count" textAnchor="middle" y="100">{realityLabel(r)}</text>
      </g>;})}
     </g>
    </svg>
    <div className="atlas-controls"><button aria-label="Zoom out" onClick={()=>changeZoom(-.15)}>−</button><span>{Math.round(zoom*100)}%</span><button aria-label="Zoom in" onClick={()=>changeZoom(.15)}>+</button><button onClick={reset}>Fit / reset</button></div>
   </div>}
   <aside className="atlas-inspector">
      <div className="atlas-inspector-art">
        <img
          src={selected
            ? (artworkAssignments.get(String(selected.id)) || planetArtwork(selected.id))
            : "/multiverse/dimensional-vortex.webp"}
          alt=""
          decoding="async"
        />
      </div>
      <small>REALITY EXPLORER</small><h3>{selected?.designation||selected?.name||"Choose your next world"}</h3><p className="atlas-reality-name">
  {selected?.lore?.alternateName ||
   selected?.name ||
   "Select a world to begin exploring."}
</p>

{selected && (
  <button
    type="button"
    className="journey-primary atlas-explore-primary"
    onClick={() => onExplore(selected)}
  >
    Explore reality
  </button>
)}

{selected && (
  <RealityEncyclopedia
    key={selected.id}
    reality={selected}
    onOpenBook={onOpenBook}
  />
)}
{selected && (
  <RealityComicPreview
    key={`${atlasEpoch}:${selected.id}:${statisticsRevision}`}
    realityId={selected.id}
    onExplore={() => onExplore(selected)}
  />
)}

{selected&&<><div className="atlas-secondary-navigation">
  <h4>Explore further</h4>
  {onTimeline && (
    <button type="button" onClick={onTimeline}>
      Franchise timeline
    </button>
  )}
  {onOrders && (
    <button type="button" onClick={onOrders}>
      Reading orders
    </button>
  )}
</div>
<RealityStatisticsPanel
  key={`${atlasEpoch}:${selected.id}:${statisticsRevision}`}
  realityId={selected.id}
/>
</>}<p className="atlas-disclaimer">Orbits and planet surfaces are decorative. No relationship edges are asserted by this layout.</p>

</aside>
  </div><footer>Showing {list?filtered.length:nodes.length} of {filtered.length} realities on this page. {filtered.length>16&&!list&&"Use the list to see all results."} · Click a planet to select · Double-click to explore · Drag to pan · Scroll to zoom · Keyboard-accessible planets  <details className="atlas-source-information">
    <summary>Catalog source and map information</summary>
    <p>Grand Comics Database. Planet artwork and orbital positions are decorative. Catalog associations do not establish chronology, ownership or divergence events.</p>
  </details>
</footer>
 </div>;
}
