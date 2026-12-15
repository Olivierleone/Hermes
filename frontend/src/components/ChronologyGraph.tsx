import {
  readTimelineOrientation,
  readTimelineViewport,
  writeTimelineViewport,
  writeUniversePreference,
} from "../lib/universePreferences";

import {
  useEffect,
  useMemo,
  useRef,
  useState,
  type PointerEvent,
} from "react";

import { useCover } from "../hooks/useCover";
import TimelineMinimap from "./TimelineMinimap";
import IssueCover from "./IssueCover";
import "../journey.css";

import {
  buildChronologyLayout,
  formatFictionalYear,
  formatPlacementDate,
} from "../lib/chronologyLayout";

import type {
  ChronologyNode,
  ChronologyConnection,
} from "../lib/universeApi";

import ChronologyConnections from "./ChronologyConnections";
import type { ChronologyBranch } from "../lib/universeApi";
import type {
  ExpandedChronologyBranch,
} from "../hooks/useChronologyBranches";
import "../chronology.css";
import "../chronology-map.css";
import "../timeline-cinematic.css";
import { calculateBranchOffsets } from "../lib/timelineBranchLayout";

/** Interactive chronology graph properties. */
type Props = {
  viewMode: "chronology" | "sequence" | "collection";
  continuityId: string;
  continuityName: string;
  branches: ChronologyBranch[];
  expanded: ExpandedChronologyBranch[];
  loadingBranchId: string;
  onToggleBranch: (
    parentContinuityId: string,
    branch: ChronologyBranch,
  ) => void;
  nodes: ChronologyNode[];
  connections: ChronologyConnection[];
  calendar: string;
  selectedId: string;
  onSelect: (node: ChronologyNode) => void;
};

/** Current drag-to-pan gesture coordinates. */
type PanGesture = {
  pointerId: number;
  startX: number;
  startY: number;
  scrollLeft: number;
  scrollTop: number;
};

/** Displays the actual local cover of a matched chronology placement. */
function ChronologyCard({
  node,
  calendar,
  selected,
  onSelect,
  showArtwork,
}: {
  node: ChronologyNode;
  calendar: string;
  selected: boolean;
  onSelect: () => void;
  showArtwork: boolean;
}) {
  const cover = useCover(
    node.bookId || "",
    node.coverModified,
    node.coverSize,
    Boolean(node.bookId) && showArtwork && !node.collectedEdition,
  );

  const status = node.issueId && node.completed ? "Completed" : node.bookId && node.collectedEdition
    ? "In omnibus"
    : node.completed
    ? "Completed"
    : node.bookId
      ? node.currentPage > 0
        ? "In progress"
        : "Owned"
      : node.matchStatus === "pending"
        ? "Matching pending"
        : node.matchStatus === "ambiguous"
          ? "Ambiguous match"
          : node.matchStatus === "uncertain"
            ? "Uncertain match"
            : "Not matched";

  return (
    <button
      type="button"
      className={[
        "chronology-node",
        node.bookId && node.collectedEdition
          ? "chronology-node-collected"
          : "",
        !node.bookId ? "chronology-node-unmatched" : "",
      ].join(" ")}
      aria-pressed={selected}
      onClick={onSelect}
      title={node.title}
      data-chronology-node={node.id}
    >
      <div
        className="chronology-node-cover"
        ref={cover.containerRef}
      >
        {showArtwork && node.collectedEdition ? <IssueCover chronology={!node.issueId} issueId={node.issueId || node.id} /> : showArtwork && node.bookId && cover.state === "image" ? (
          <img
            src={cover.url}
            alt=""
            loading="lazy"
            decoding="async"
            draggable={false}
            onError={cover.onImageError}
          />
        ) : (
          <span className="chronology-cover-placeholder">
            <span className="map-placeholder-series">
              {node.seriesName || node.title}
            </span>
            <span className="map-placeholder-issue">
              {node.issueNumber ? `#${node.issueNumber}` : "Comic"}
            </span>
            <span className="map-placeholder-label">
              {node.bookId ? "Cover pending" : "Cover unavailable"}
            </span>
          </span>
        )}

        <span className="chronology-node-status">
          {status}
        </span>
      </div>

      <div className="timeline-story-copy">
        <span className="timeline-story-kind">
          {node.issueNumber
            ? `${node.seriesName || "Issue"} #${node.issueNumber}`
            : "Story event"}
        </span>
        <strong>{node.title}</strong>

      <small>
        {formatPlacementDate(node, calendar)}
      </small>
      </div>
    </button>
  );
}

/**
 * Displays fictional-year columns in a pannable cosmic canvas.
 *
 * The horizontal axis represents chronological order, not
 * a proportional time scale or inferred story relationships.
 */
export default function ChronologyGraph({
  viewMode,
  continuityId,
  continuityName,
  branches,
  expanded,
  loadingBranchId,
  onToggleBranch,
  nodes,
  connections,
  calendar,
  selectedId,
  onSelect,
}: Props) {
  const [zoom, setZoom] = useState(() =>
    viewMode === "chronology"
      ? readTimelineViewport(
          continuityId,
          readTimelineOrientation(),
        ).zoom
      : 100,
  );

  /** Reduces visual complexity at distant magnification. */
  const detailLevel = viewMode !== "chronology" || zoom >= 85
    ? "full"
    : zoom >= 55
      ? "compact"
      : "overview";

  /** Controls the direction of the fictional chronology axis. */
  const [orientation, setOrientation] = useState<
    "horizontal" | "vertical"
  >(readTimelineOrientation);


  useEffect(() => {
    writeUniversePreference("orientation", orientation);
  }, [orientation]);

  const allNodes = useMemo(
    () => [
      ...nodes,
      ...expanded.flatMap(item => item.result.nodes),
    ],
    [nodes, expanded],
  );


  // HERMES_TIMELINE_LAYOUT_CACHE_V1
  const laneLayouts = useMemo(() => {
    const layouts = new Map<
      string,
      {
        visibleNodes: ChronologyNode[];
        laneLayout: ReturnType<typeof buildChronologyLayout>;
      }
    >();

    function addLane(
      id: string,
      entries: ChronologyNode[],
      links: ChronologyBranch[],
    ) {
      const anchors = new Set(
        links.map(branch => branch.anchorPlacementId),
      );

      const visibleNodes = entries.filter(node => {
        if (viewMode === "collection") {
          return Boolean(node.bookId);
        }

        const membership =
          node.sourceId === "gcd-reality-issue-sequence-v1" ||
          node.sourceId === "gcd-owned-reality-memberships-v1";

        return viewMode === "chronology"
          ? !membership || anchors.has(node.id)
          : membership;
      });

      layouts.set(id, {
        visibleNodes,
        laneLayout: buildChronologyLayout(visibleNodes),
      });
    }

    addLane(continuityId, nodes, branches);

    for (const item of expanded) {
      addLane(
        item.result.continuity.id,
        item.result.nodes,
        item.result.branches ?? [],
      );
    }

    return layouts;
  }, [continuityId, nodes, branches, expanded, viewMode]);

  // HERMES_BRANCH_LAYOUT_V1
  const branchOffsets = useMemo(() => {
    function orderedIds(id: string): string[] {
      const lane = laneLayouts.get(id);

      if (!lane) return [];

      return [
        ...lane.laneLayout.columns.flatMap(
          column => column.nodes,
        ),
        ...lane.laneLayout.undated,
      ].map(node => node.id);
    }

    return calculateBranchOffsets(
      continuityId,
      orderedIds(continuityId),
      expanded.map(item => ({
        id: item.result.continuity.id,
        parentId: item.parentContinuityId,
        anchorId: item.branch.anchorPlacementId,
        nodeIds: orderedIds(item.result.continuity.id),
      })),
    );
  }, [continuityId, expanded, laneLayouts]);

  const visibleCount = useMemo(
    () => Array.from(laneLayouts.values()).reduce(
      (total, lane) => total + lane.visibleNodes.length,
      0,
    ),
    [laneLayouts],
  );

  /** Groups expanded realities by their actual parent. */
  function orderedBranches(): ExpandedChronologyBranch[] {
    const result: ExpandedChronologyBranch[] = [];
    const visited = new Set<string>([continuityId]);

    function visit(parentId: string) {
      const children = expanded.filter(
        item => item.parentContinuityId === parentId,
      );

      for (const child of children) {
        const id = child.result.continuity.id;

        if (visited.has(id)) continue;

        visited.add(id);
        result.push(child);
        visit(id);
      }
    }

    visit(continuityId);
    return result;
  }

  const minimapRevision = useMemo(
    () => allNodes.map(node => node.id).join(","),
    [allNodes],
  );

  const realityByPlacement = useMemo(() => {
    const result = new Map<string, string>();

    for (const node of nodes) {
      result.set(node.id, continuityId);
    }

    for (const item of expanded) {
      for (const node of item.result.nodes) {
        result.set(node.id, item.result.continuity.id);
      }
    }

    return result;
  }, [continuityId, nodes, expanded]);

  const allConnections = useMemo(() => {
    const items = new Map<string, ChronologyConnection>();

    for (const connection of connections) {
      items.set(connection.id, connection);
    }

    for (const item of expanded) {
      items.set(
        item.branch.connection.id,
        item.branch.connection,
      );

      for (const connection of item.result.connections ?? []) {
        items.set(connection.id, connection);
      }

      for (const branch of item.result.branches ?? []) {
        items.set(branch.connection.id, branch.connection);
      }
    }

    for (const branch of branches) {
      items.set(branch.connection.id, branch.connection);
    }

    return [...items.values()];
  }, [connections, branches, expanded]);
  const [dragging, setDragging] = useState(false);

  const viewport = useRef<HTMLDivElement>(null);
  const canvas = useRef<HTMLDivElement>(null);
  const gesture = useRef<PanGesture | null>(null);

  const viewportSnapshot = useRef(
    readTimelineViewport(
      continuityId,
      readTimelineOrientation(),
    ),
  );

  /**
   * Restores the viewport on mount and after Activity
   * reveals the preserved timeline workspace.
   */
  useEffect(() => {
    if (viewMode !== "chronology") return;

    const element = viewport.current;

    if (!element) return;

    const saved = readTimelineViewport(
      continuityId,
      orientation,
    );

    viewportSnapshot.current = saved;
    setZoom(saved.zoom);

    let timer: number | undefined;
    let restoring = true;

    const frame = requestAnimationFrame(() => {
      element.scrollLeft = saved.left;
      element.scrollTop = saved.top;
      restoring = false;
    });

    /** Persists the latest known scroll and zoom coordinates. */
    function persist() {
      if (restoring) return;

      writeTimelineViewport(
        continuityId,
        orientation,
        viewportSnapshot.current,
      );
    }

    /** Debounces storage writes during interactive panning. */
    function captureScroll() {
      if (restoring || !element || !element.clientWidth) return;

      viewportSnapshot.current.left = element.scrollLeft;
      viewportSnapshot.current.top = element.scrollTop;

      window.clearTimeout(timer);
      timer = window.setTimeout(persist, 150);
    }

    element.addEventListener("scroll", captureScroll, {
      passive: true,
    });

    window.addEventListener("pagehide", persist);

    return () => {
      cancelAnimationFrame(frame);
      window.clearTimeout(timer);
      element.removeEventListener("scroll", captureScroll);
      window.removeEventListener("pagehide", persist);
      persist();
    };
  }, [continuityId, orientation, viewMode]);

  /** Records committed zoom without writing on animation frames. */
  useEffect(() => {
    if (viewMode !== "chronology") return;

    viewportSnapshot.current.zoom = zoom;

    writeTimelineViewport(
      continuityId,
      orientation,
      viewportSnapshot.current,
    );
  }, [zoom, continuityId, orientation, viewMode]);

  /**
   * HERMES_TIMELINE_WHEEL_V4
   * One committed zoom value.
   * No delayed commits or competing DOM mutations.
   */
  useEffect(() => {
    const element = viewport.current;

    if (!element || viewMode !== "chronology") return;

    let frame = 0;
    let pendingDelta = 0;

    function applyZoom() {
      frame = 0;

      const delta = pendingDelta;
      pendingDelta = 0;

      if (!delta) return;

      setZoom(previous => {
        const next = previous * Math.exp(-delta * 0.0012);

        return Math.max(25, Math.min(200, next));
      });
    }

    function wheelZoom(event: WheelEvent) {
      event.preventDefault();

      const delta =
        event.deltaMode === 1
          ? event.deltaY * 16
          : event.deltaMode === 2
            ? event.deltaY * element!.clientHeight
            : event.deltaY;

      pendingDelta += Math.max(-120, Math.min(120, delta));

      if (!frame) {
        frame = requestAnimationFrame(applyZoom);
      }
    }

    element.addEventListener("wheel", wheelZoom, {
      passive: false,
    });

    return () => {
      element.removeEventListener("wheel", wheelZoom);
      cancelAnimationFrame(frame);
    };
  }, [viewMode]);



/** Displays one comic and its documented reality links. */
  function renderNode(
    node: ChronologyNode,
    realityId: string,
    realityCalendar: string,
    realityBranches: ChronologyBranch[],
  ) {
    const links = (viewMode === "chronology"
      ? realityBranches
      : []).filter(
      branch => branch.anchorPlacementId === node.id,
    );

    return (
      <div className="multiverse-node-group" key={node.id}>
        <ChronologyCard
          node={node}
          calendar={realityCalendar}
          showArtwork={detailLevel === "full"}
          selected={selectedId === node.id}
          onSelect={() => onSelect(node)}
        />

        {links.map(branch => {
          const existing = expanded.find(item =>
            item.result.continuity.id ===
            branch.targetContinuityId,
          );

          const isExpanded =
            existing?.branch.connection.id ===
            branch.connection.id;

          const alreadyVisible =
            branch.targetContinuityId === continuityId ||
            Boolean(existing && !isExpanded);

          const uncertain =
            branch.connection.confidence === "uncertain" ||
            branch.connection.confidence === "unverified";

          return (
            <button
              key={branch.connection.id}
              type="button"
              className={`multiverse-branch-toggle ${
                uncertain ? "is-uncertain" : ""
              }`}
              aria-expanded={Boolean(isExpanded)}
              disabled={Boolean(loadingBranchId) || alreadyVisible}
              title={branch.connection.sourceReference}
              onClick={() => onToggleBranch(realityId, branch)}
            >
              <span className="multiverse-branch-symbol">
                {isExpanded ? "-" : alreadyVisible ? "=" : "+"}
              </span>

              <span>
                {loadingBranchId === branch.connection.id
                  ? "Opening..."
                  : branch.targetContinuityName}

                <small>
                  {alreadyVisible
                    ? "Reality visible"
                    : branch.connection.relationship.replaceAll("_", " ")}
                  {uncertain ? " - uncertain" : ""}
                </small>
              </span>
            </button>
          );
        })}
      </div>
    );
  }

  /**
   * Renders a reality on the shared multiverse canvas.
   * Numeric dates are sorted independently for each calendar.
   * Undated placements remain explicitly separate from dated events.
   */
  function renderRealityLane(
    realityId: string,
    realityName: string,
    realityCalendar: string,
    _realityNodes: ChronologyNode[],
    realityBranches: ChronologyBranch[],
    item?: ExpandedChronologyBranch,
  ) {
    const cachedLayout = laneLayouts.get(realityId);

    if (!cachedLayout) return null;

    const { visibleNodes, laneLayout } = cachedLayout;

    const overview = viewMode === "chronology" &&
      detailLevel === "overview";

    const visibleIds = new Set(
      visibleNodes.map(node => node.id),
    );

    const overviewBranches = realityBranches.filter(
      branch => visibleIds.has(branch.anchorPlacementId),
    );

    return (
      <section
        key={realityId}
        className={`map-reality-lane ${item ? "map-alternate-lane" : "map-main-lane"}`}
        data-reality={realityId}
        style={
          item &&
          viewMode === "chronology" &&
          orientation === "horizontal" &&
          detailLevel !== "overview"
            ? {
                marginLeft:
                  branchOffsets.get(realityId) ?? 0,
              }
            : undefined
        }

      >
        <header
          className="map-lane-heading"
          data-chronology-reality={realityId}
        >
          <div className="map-reality-dot" aria-hidden="true" />

          <div>
            <span className="map-lane-kicker">
              {item ? item.branch.incoming ? "ORIGINATING REALITY" : "CONNECTED REALITY" : "SELECTED REALITY"}
            </span>
            <h3>{realityName}</h3>

            <small>
              {visibleNodes.length} placements visible
              {item
                ? ` / ${item.result.total} documented`
                : ""}
            </small>
          </div>

          {item && (
            <button
              type="button"
              disabled={Boolean(loadingBranchId)}
              onClick={() =>
                onToggleBranch(item.parentContinuityId, item.branch)
              }
            >
              Collapse
            </button>
          )}
        </header>

        {item && (
          <p className="map-branch-description">
            {item.branch.connection.relationship.replaceAll("_", " ")}
            {" | "}
            {item.branch.connection.notes ||
              item.branch.connection.confidence}
          </p>
        )}

        {overview ? (
          <div className="map-reality-summary">
            <div className="map-overview-count">
              <strong>{visibleNodes.length}</strong>
              <span>visible placements</span>
            </div>

            <button
              type="button"
              className="map-overview-open"
              onClick={() => setZoom(85)}
            >
              Explore timeline
            </button>

            {overviewBranches.map(branch => {
              const existing = expanded.find(
                entry => entry.result.continuity.id ===
                  branch.targetContinuityId,
              );

              const isExpanded =
                existing?.branch.connection.id ===
                branch.connection.id;

              const alreadyVisible =
                branch.targetContinuityId === continuityId ||
                Boolean(existing && !isExpanded);

              const uncertain =
                branch.connection.confidence === "uncertain" ||
                branch.connection.confidence === "unverified";

              return (
                <button
                  key={branch.connection.id}
                  type="button"
                  className={`multiverse-branch-toggle ${
                    uncertain ? "is-uncertain" : ""
                  }`}
                  aria-expanded={Boolean(isExpanded)}
                  disabled={Boolean(loadingBranchId) || alreadyVisible}
                  title={branch.connection.sourceReference}
                  onClick={() => onToggleBranch(realityId, branch)}
                >
                  <span className="multiverse-branch-symbol">
                    {isExpanded ? "-" : alreadyVisible ? "=" : "+"}
                  </span>

                  <span>
                    {loadingBranchId === branch.connection.id
                      ? "Opening..."
                      : branch.targetContinuityName}
                  </span>
                </button>
              );
            })}
          </div>
        ) : (
        <div className={`map-lane-track map-mode-${viewMode}`}>
          {visibleNodes.length === 0 && (
            <p className="map-mode-empty">
              No matching placements on this page.
            </p>
          )}
          {laneLayout.columns.map(column => (
            <div className="map-date-group" key={column.year}>
              <div className="map-date-label">
                {formatFictionalYear(column.year, realityCalendar)}
              </div>

              <div className="map-axis-line" aria-hidden="true" />

              <div className="map-story-row">
                {column.nodes.map(node =>
                  renderNode(
                    node,
                    realityId,
                    realityCalendar,
                    realityBranches,
                  ),
                )}
              </div>
            </div>
          ))}

          {laneLayout.undated.length > 0 && (
            <div className="map-date-group map-undated-group">
              <div className="map-date-label">
                {laneLayout.columns.length > 0
                  ? "Dates not established"
                  : "Era-based / undated stories"}
              </div>

              <div className="map-axis-line" aria-hidden="true" />

              <div className="map-story-row">
                {laneLayout.undated.map(node =>
                  renderNode(
                    node,
                    realityId,
                    realityCalendar,
                    realityBranches,
                  ),
                )}
              </div>
            </div>
          )}
        </div>

        )}

        {item?.result.branchesTruncated && (
          <small>Additional documented links exist.</small>
        )}
      </section>
    );
  }



  /** Fits the visible reality lanes into the current viewport. */
  function fitView() {
    const element = viewport.current;
    const content = canvas.current;

    if (!element || !content) return;

    const bounds = content.getBoundingClientRect();
    const scale = bounds.width / Math.max(1, content.offsetWidth);

    if (!Number.isFinite(scale) || scale <= 0) return;

    let width = 1;
    let height = 1;

    const lanes = content.querySelectorAll<HTMLElement>(
      "[data-reality]",
    );

    for (const lane of lanes) {
      const rect = lane.getBoundingClientRect();

      width = Math.max(
        width,
        (rect.right - bounds.left) / scale + 32,
      );

      height = Math.max(
        height,
        (rect.bottom - bounds.top) / scale + 32,
      );
    }

    const nextZoom = Math.floor(
      Math.min(
        element.clientWidth / width,
        element.clientHeight / height,
        1,
      ) * 100,
    );

    setZoom(Math.max(25, nextZoom));

    element.scrollTo({
      top: 0,
      left: 0,
      behavior: "instant",
    });
  }

  /** Starts panning only from non-interactive canvas surfaces. */
  function startPan(event: PointerEvent<HTMLDivElement>) {
    if (
      viewMode !== "chronology" ||
      event.button !== 0 ||
      event.pointerType === "touch" ||
      gesture.current
    ) return;

    const target = event.target;

    if (
      target instanceof Element &&
      target.closest("button, a, input, select, textarea")
    ) return;

    const element = viewport.current;

    if (!element) return;

    event.preventDefault();

    gesture.current = {
      pointerId: event.pointerId,
      startX: event.clientX,
      startY: event.clientY,
      scrollLeft: element.scrollLeft,
      scrollTop: element.scrollTop,
    };

    element.setPointerCapture(event.pointerId);
    setDragging(true);
  }

  /** Moves the viewport directly without rerendering comic cards. */
  function movePan(event: PointerEvent<HTMLDivElement>) {
    const current = gesture.current;
    const element = viewport.current;

    if (
      !current ||
      !element ||
      current.pointerId !== event.pointerId
    ) return;

    if ((event.buttons & 1) === 0) {
      finishPan(event);
      return;
    }

    event.preventDefault();

    element.scrollLeft =
      current.scrollLeft - (event.clientX - current.startX);

    element.scrollTop =
      current.scrollTop - (event.clientY - current.startY);
  }

  /** Ends panning on release, cancellation or lost pointer capture. */
  function finishPan(event: PointerEvent<HTMLDivElement>) {
    const current = gesture.current;

    if (!current || current.pointerId !== event.pointerId) {
      return;
    }

    gesture.current = null;

    const element = viewport.current;

    if (element?.hasPointerCapture(event.pointerId)) {
      element.releasePointerCapture(event.pointerId);
    }

    setDragging(false);
  }

  /** Restores the initial magnification and viewport position. */
  function resetView() {
    setZoom(100);

    viewport.current?.scrollTo({
      top: 0,
      left: 0,
      behavior: "instant",
    });
  }

  return (
    <div className="chronology-graph">
      <div className="chronology-controls">
        <span>
          {1 + expanded.length} realities
          {" / "}
          {visibleCount} visible placements
        </span>



        {viewMode === "chronology" && (
          <div className="map-orientation-controls">
            <select
              aria-label="Timeline orientation"
              title="Timeline orientation"
              value={orientation}
              onChange={event => {
                setOrientation(
                  event.target.value === "vertical"
                    ? "vertical"
                    : "horizontal"
                );
                resetView();
              }}
            >
              <option value="horizontal">Horizontal</option>
              <option value="vertical">Vertical</option>
            </select>
          </div>
        )}

        {viewMode === "chronology" && (
<div className="chronology-zoom-controls">
          <button
            type="button"
            aria-label="Zoom out"
            disabled={zoom <= 25}
            onClick={() => setZoom(value => Math.max(25, value - 25))}
          >
            -
          </button>

          <output aria-label="Current zoom">{Math.round(zoom)}%</output>

          <button
            type="button"
            aria-label="Zoom in"
            disabled={zoom >= 200}
            onClick={() => setZoom(value => Math.min(200, value + 25))}
          >
            +
          </button>

          <button type="button" onClick={fitView}>
            Fit
          </button>

          <button type="button" onClick={resetView}>
            Reset view
          </button>
        </div>
)}
      </div>

      <div
        ref={viewport}
        className={`chronology-viewport${viewMode === "chronology" ? " is-interactive-map" : ""}${dragging ? " is-panning" : ""}`}
        tabIndex={0}
        aria-label="Scrollable fictional chronology"
        onPointerDown={startPan}
        onPointerMove={movePan}
        onPointerUp={finishPan}
        onPointerCancel={finishPan}
        onLostPointerCapture={finishPan}
      >
        <div
          ref={canvas}
          className={`chronology-canvas unified-multiverse-map map-detail-${detailLevel} map-view-${viewMode === "collection" ? "sequence" : viewMode} map-orientation-${viewMode === "chronology" ? orientation : "horizontal"}`}
          style={{ zoom: zoom / 100 }}
        >
          <ChronologyConnections key={`${viewMode}-${orientation}-${detailLevel}`}
            canvas={canvas}
            connections={allConnections}
            overview={detailLevel === "overview"}
            realityByPlacement={realityByPlacement}
            nodes={allNodes}
            selectedId={selectedId}
            zoom={zoom}
          />

          {renderRealityLane(
            continuityId,
            continuityName,
            calendar,
            nodes,
            branches,
          )}

          {orderedBranches().map(item =>
            renderRealityLane(
              item.result.continuity.id,
              item.result.continuity.name,
              item.result.continuity.calendar,
              item.result.nodes,
              item.result.branches ?? [],
              item,
            ),
          )}

        </div>
      </div>

      <TimelineMinimap viewport={viewport} canvas={canvas} connections={allConnections} revision={`${zoom}:${orientation}:${viewMode}:${detailLevel}:${minimapRevision}`} />
      <footer className="chronology-legend">
        <span>Drag empty space to pan, or scroll</span>
        <span>Fictional dates only | spacing is not proportional</span>
        <span>Dashed cards: unresolved ownership</span>
        <span>In omnibus indicates availability inside a collected edition</span>
      </footer>
    </div>
  );
}
