import {
  useCallback,
  useSyncExternalStore,
} from "react";

import { coverUrl } from "../lib/api";

/** Tracks artwork changes during the current application session. */
const revisions = new Map<string, string>();

/** Stores subscribers for individual book artwork changes. */
const listeners = new Map<string, Set<() => void>>();

let sequence = 0;

/**
 * Invalidates only the modified book's displayed artwork.
 * All subscribed components update immediately.
 */
export function invalidateArtwork(id: string): void {
  revisions.set(id, `${Date.now()}-${++sequence}`);

  listeners.get(id)?.forEach(listener => listener());
}

/** Subscribes to artwork changes for one book. */
function subscribeArtwork(
  id: string,
  listener: () => void
): () => void {
  let subscribers = listeners.get(id);

  if (!subscribers) {
    subscribers = new Set();
    listeners.set(id, subscribers);
  }

  subscribers.add(listener);

  return () => {
    subscribers.delete(listener);

    if (subscribers.size === 0) {
      listeners.delete(id);
    }
  };
}

/** Retrieves the current artwork revision for one book. */
export function useArtworkRevision(id: string): string {
  const subscribe = useCallback(
    (listener: () => void) =>
      subscribeArtwork(id, listener),
    [id]
  );

  const snapshot = useCallback(
    () => revisions.get(id) ?? "",
    [id]
  );

  return useSyncExternalStore(
    subscribe,
    snapshot,
    snapshot
  );
}

/** Returns a cover URL that reacts to manual artwork changes. */
export function useArtworkUrl(
  id: string,
  modified: number,
  size: number
): string {
  const revision = useArtworkRevision(id);
  const url = coverUrl(id, modified, size);

  return revision
    ? `${url}&artwork=${revision}`
    : url;
}
