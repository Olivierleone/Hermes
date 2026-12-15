import {
  useEffect,
  useMemo,
  useState,
  type RefObject,
} from "react";

import type {
  ChronologyConnection,
} from "../lib/universeApi";

import "../timeline-minimap.css";

type Point = {
  id: string;
  x: number;
  y: number;
};

type Geometry = {
  width: number;
  height: number;
  nodes: Point[];
};

type ViewPosition = {
  left: number;
  top: number;
  width: number;
  height: number;
};

type Props = {
  viewport: RefObject<HTMLDivElement | null>;
  canvas: RefObject<HTMLDivElement | null>;
  connections: ChronologyConnection[];
  revision: string;
};

// HERMES_MINIMAP_CACHED_GEOMETRY_V2
export default function TimelineMinimap({
  viewport,
  canvas,
  connections,
  revision,
}: Props) {
  const [geometry, setGeometry] = useState<Geometry>({
    width: 1,
    height: 1,
    nodes: [],
  });

  const [position, setPosition] = useState<ViewPosition>({
    left: 0,
    top: 0,
    width: 1,
    height: 1,
  });

  useEffect(() => {
    const view = viewport.current;
    const content = canvas.current;

    if (!view || !content) return;

    let geometryFrame = 0;
    let scrollFrame = 0;

    function measurePosition() {
      scrollFrame = 0;

      setPosition(previous => {
        const next = {
          left: view!.scrollLeft,
          top: view!.scrollTop,
          width: view!.clientWidth,
          height: view!.clientHeight,
        };

        return previous.left === next.left &&
          previous.top === next.top &&
          previous.width === next.width &&
          previous.height === next.height
          ? previous
          : next;
      });
    }

    function measureGeometry() {
      geometryFrame = 0;

      const bounds = content!.getBoundingClientRect();

      const nodes = Array.from(
        content!.querySelectorAll<HTMLElement>(
          "[data-chronology-node]",
        ),
      ).map(node => {
        const rect = node.getBoundingClientRect();

        return {
          id: node.dataset.chronologyNode!,
          x: rect.left - bounds.left + rect.width / 2,
          y: rect.top - bounds.top + rect.height / 2,
        };
      });

      setGeometry({
        width: Math.max(1, view!.scrollWidth, bounds.width),
        height: Math.max(1, view!.scrollHeight, bounds.height),
        nodes,
      });

      measurePosition();
    }

    function scheduleGeometry() {
      if (!geometryFrame) {
        geometryFrame = requestAnimationFrame(measureGeometry);
      }
    }

    // Scroll events update only the visible viewport rectangle.
    // They never enumerate or measure all timeline cards.
    function scheduleScroll() {
      if (!scrollFrame) {
        scrollFrame = requestAnimationFrame(measurePosition);
      }
    }

    const observer = new ResizeObserver(scheduleGeometry);

    observer.observe(view);
    observer.observe(content);

    // Individual card size changes can alter node positions.
    for (const node of content.querySelectorAll(
      "[data-chronology-node]",
    )) {
      observer.observe(node);
    }

    view.addEventListener(
      "scroll",
      scheduleScroll,
      { passive: true },
    );

    scheduleGeometry();

    return () => {
      observer.disconnect();

      view.removeEventListener("scroll", scheduleScroll);

      cancelAnimationFrame(geometryFrame);
      cancelAnimationFrame(scrollFrame);
    };
  }, [viewport, canvas, revision]);

  const points = useMemo(
    () => new Map(
      geometry.nodes.map(node => [node.id, node]),
    ),
    [geometry.nodes],
  );

  const edges = useMemo(
    () => connections.flatMap(connection => {
      const from = points.get(connection.fromPlacementId);
      const to = points.get(connection.toPlacementId);

      return from && to
        ? [{ id: connection.id, from, to }]
        : [];
    }),
    [connections, points],
  );

  const markers = useMemo(
    () => geometry.nodes.map(node => (
      <circle
        key={node.id}
        cx={node.x}
        cy={node.y}
        r={Math.max(5, geometry.width / 180)}
        fill="var(--theme-accent)"
        role="button"
        tabIndex={0}
        aria-label="Navigate to timeline issue"
        onClick={() => {
          const view = viewport.current;

          if (view) {
            view.scrollTo({
              left: node.x - view.clientWidth / 2,
              top: node.y - view.clientHeight / 2,
            });
          }
        }}
        onKeyDown={event => {
          if (event.key !== "Enter" && event.key !== " ") {
            return;
          }

          event.preventDefault();

          const view = viewport.current;

          if (view) {
            view.scrollTo({
              left: node.x - view.clientWidth / 2,
              top: node.y - view.clientHeight / 2,
            });
          }
        }}
      />
    )),
    [geometry, viewport],
  );

  const paths = useMemo(
    () => edges.map(edge => (
      <line
        key={edge.id}
        x1={edge.from.x}
        y1={edge.from.y}
        x2={edge.to.x}
        y2={edge.to.y}
      />
    )),
    [edges],
  );

  return (
    <div className="timeline-minimap">
      <span>Timeline overview</span>

      <svg
        viewBox={`0 0 ${geometry.width} ${geometry.height}`}
        preserveAspectRatio="none"
        role="group"
        aria-label="Timeline minimap"
      >
        <g
          stroke="var(--theme-accent)"
          strokeWidth={Math.max(2, geometry.width / 600)}
          opacity=".6"
        >
          {paths}
        </g>

        {markers}

        <rect
          x={position.left}
          y={position.top}
          width={position.width}
          height={position.height}
          fill="var(--theme-accent)"
          fillOpacity=".08"
          stroke="var(--theme-text)"
          strokeWidth={Math.max(3, geometry.width / 400)}
          pointerEvents="none"
        />
      </svg>
    </div>
  );
}