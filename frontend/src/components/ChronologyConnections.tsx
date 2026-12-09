import {
  useLayoutEffect,
  useState,
  type RefObject,
} from "react";

import type {
  ChronologyConnection,
  ChronologyNode,
} from "../lib/universeApi";

import {
  chronologyRoutePath,
  routeChronologyConnection,
  type RouteRect,
} from "../lib/chronologyRouting";

/** Geometry for one documented relationship. */
type ConnectionPath = {
  connection: ChronologyConnection;
  path: string;
};

/** Measured canvas dimensions and visible relationship paths. */
type Geometry = {
  width: number;
  height: number;
  paths: ConnectionPath[];
};

/** Relationship overlay properties. */
type Props = {
  canvas: RefObject<HTMLDivElement | null>;
  connections: ChronologyConnection[];
  nodes: ChronologyNode[];
  selectedId: string;
  zoom: number;
  overview?: boolean;
  realityByPlacement?: ReadonlyMap<string, string>;
};

/**
 * Renders documented relationships using measured obstacles.
 *
 * Measurements are coalesced and routing is performed only after
 * layout changes, never continuously during mouse panning.
 */
export default function ChronologyConnections({
  canvas,
  connections,
  nodes,
  selectedId,
  zoom,
  overview = false,
  realityByPlacement,
}: Props) {
  const [geometry, setGeometry] = useState<Geometry>({
    width: 1,
    height: 1,
    paths: [],
  });

  useLayoutEffect(() => {
    const element = canvas.current;

    if (!element || connections.length === 0) {
      setGeometry({ width: 1, height: 1, paths: [] });
      return;
    }

    const measured = Array.from(
      element.querySelectorAll<HTMLElement>([
        "[data-chronology-node]",
        ".map-lane-heading",
        ".map-overview-count",
        ".map-overview-open",
        ".map-date-label",
        ".map-branch-description",
        ".multiverse-branch-toggle",
      ].join(",")),
    );

    let frame = 0;
    let previousSignature = "";

    /** Measures obstacles in the unscaled canvas coordinate space. */
    function measure() {
      if (!element) return;

      const bounds = element.getBoundingClientRect();
      const width = element.offsetWidth;
      const height = element.offsetHeight;

      if (
        !width || !height ||
        !bounds.width || !bounds.height
      ) return;

      const scaleX = bounds.width / width;
      const scaleY = bounds.height / height;

      const positions = new Map<string, RouteRect>();
      const obstacles: RouteRect[] = [];

      for (const item of measured) {
        const rect = item.getBoundingClientRect();

        if (!rect.width || !rect.height) continue;

        const obstacle = {
          left: Math.round(
            (rect.left - bounds.left) / scaleX,
          ),
          right: Math.round(
            (rect.right - bounds.left) / scaleX,
          ),
          top: Math.round(
            (rect.top - bounds.top) / scaleY,
          ),
          bottom: Math.round(
            (rect.bottom - bounds.top) / scaleY,
          ),
        };

        obstacles.push(obstacle);

        const id = overview
          ? item.dataset.chronologyReality
          : item.dataset.chronologyNode;

        if (id) positions.set(id, obstacle);
      }

      const signature = JSON.stringify([
        width,
        height,
        obstacles,
      ]);

      if (signature === previousSignature) return;

      previousSignature = signature;

      const paths: ConnectionPath[] = [];

      const routedRealities = new Set<string>();

      for (const connection of connections) {
        const fromId = overview
          ? realityByPlacement?.get(connection.fromPlacementId)
          : connection.fromPlacementId;

        const toId = overview
          ? realityByPlacement?.get(connection.toPlacementId)
          : connection.toPlacementId;

        if (!fromId || !toId || fromId === toId) continue;

        const from = positions.get(fromId);
        const to = positions.get(toId);

        if (!from || !to) continue;

        const pair = [
          fromId,
          toId,
        ].sort().join("|");

        if (overview && routedRealities.has(pair)) continue;

        const route = routeChronologyConnection(
          from,
          to,
          obstacles,
          width,
          height,
        );

        if (route) {
          if (overview) routedRealities.add(pair);
          paths.push({
            connection,
            path: chronologyRoutePath(route),
          });
        }
      }

      setGeometry({ width, height, paths });
    }

    /** Coalesces layout changes into one routing pass. */
    function scheduleMeasurement() {
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(measure);
    }

    measure();

    const observer = new ResizeObserver(scheduleMeasurement);

    observer.observe(element);

    for (const item of measured) {
      observer.observe(item);
    }

    return () => {
      observer.disconnect();
      cancelAnimationFrame(frame);
    };
  }, [canvas, connections, nodes, zoom, overview, realityByPlacement]);

  if (geometry.paths.length === 0) return null;

  return (
    <svg
      className="chronology-connection-layer"
      viewBox={`0 0 ${geometry.width} ${geometry.height}`}
      preserveAspectRatio="none"
      aria-hidden="true"
    >
      {geometry.paths.map(({ connection, path }) => {
        const selected =
          connection.fromPlacementId === selectedId ||
          connection.toPlacementId === selectedId;

        const uncertain =
          connection.confidence === "uncertain" ||
          connection.confidence === "unverified";

        return (
          <path
            key={connection.id}
            d={path}
            strokeLinejoin="round"
            className={[
              "chronology-connection",
              `chronology-connection-${connection.relationship}`,
              selected ? "is-highlighted" : "",
              selectedId && !selected ? "is-dimmed" : "",
              uncertain ? "is-uncertain" : "",
            ].join(" ")}
          />
        );
      })}
    </svg>
  );
}