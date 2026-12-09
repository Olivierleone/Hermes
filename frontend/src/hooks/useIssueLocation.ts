import { useEffect, useState } from "react";

import {
  getChronologyLocation,
  type ChronologyIssueLocation,
  type ChronologyNode,
} from "../lib/universeApi";

import { currentIssueLocation } from "../lib/issueLocation";

/** Request state for the currently selected archive identity. */
type LocationState = {
  key: string;
  location: ChronologyIssueLocation | null;
  loading: boolean;
};

/**
 * Retrieves current issue locations only for selected
 * collected comics. Requests are cancelled on selection changes.
 *
 * Unresolved locations are not permanently cached because
 * the background scanner may discover them later.
 */
export function useIssueLocation(node: ChronologyNode) {
  const enabled = Boolean(
    node.bookId && node.collectedEdition,
  );

  const key = JSON.stringify([
    node.id,
    node.bookId,
    node.coverModified,
    node.coverSize,
    node.collectedEdition,
  ]);

  const [revision, setRevision] = useState(0);

  const [state, setState] = useState<LocationState>({
    key,
    location: null,
    loading: enabled,
  });

  useEffect(() => {
    if (!enabled) {
      setState({
        key,
        location: null,
        loading: false,
      });

      return;
    }

    const controller = new AbortController();

    setState({
      key,
      location: null,
      loading: true,
    });

    getChronologyLocation(node.id, controller.signal)
      .then(location => {
        if (controller.signal.aborted) return;

        setState({
          key,
          location,
          loading: false,
        });
      })
      .catch(() => {
        if (controller.signal.aborted) return;

        setState({
          key,
          location: null,
          loading: false,
        });
      });

    return () => controller.abort();
  }, [key, enabled, node.id, revision]);

  const current = state.key === key;

  return {
    location: current
      ? currentIssueLocation(node, state.location)
      : null,
    loading: enabled && (!current || state.loading),
    refresh: () => setRevision(value => value + 1),
  };
}