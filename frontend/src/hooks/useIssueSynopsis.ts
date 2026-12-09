import { useEffect, useState } from "react";

import {
  getChronologySynopsis,
  type IssueSynopsis,
} from "../lib/universeApi";

/** Maximum retained descriptions per browser session. */
const CACHE_LIMIT = 48;

const cache = new Map<string, IssueSynopsis>();

/** Reads a cached description and updates its LRU position. */
function readCached(id: string): IssueSynopsis | null {
  const issue = cache.get(id);

  if (!issue) return null;

  cache.delete(id);
  cache.set(id, issue);

  return issue;
}

/** Retains successful descriptions in a bounded cache. */
function cacheSynopsis(id: string, issue: IssueSynopsis) {
  cache.delete(id);
  cache.set(id, issue);

  while (cache.size > CACHE_LIMIT) {
    const oldest = cache.keys().next().value;

    if (oldest === undefined) break;

    cache.delete(oldest);
  }
}

/** Selected issue description state. */
type SynopsisState = {
  id: string;
  issue: IssueSynopsis | null;
  loading: boolean;
};

/** Retrieves one selected issue with request cancellation. */
export function useIssueSynopsis(id: string) {
  const [state, setState] = useState<SynopsisState>(() => ({
    id,
    issue: cache.get(id) ?? null,
    loading: !cache.has(id),
  }));

  useEffect(() => {
    const cached = readCached(id);

    if (cached) {
      setState({
        id,
        issue: cached,
        loading: false,
      });

      return;
    }

    const controller = new AbortController();

    setState({
      id,
      issue: null,
      loading: true,
    });

    getChronologySynopsis(id, controller.signal)
      .then(result => {
        if (controller.signal.aborted) return;

        const issue =
          result.status === "catalog_supported" &&
          result.issue?.stories.length
            ? result.issue
            : null;

        if (issue) {
          cacheSynopsis(id, issue);
        }

        setState({
          id,
          issue,
          loading: false,
        });
      })
      .catch(() => {
        if (!controller.signal.aborted) {
          setState({
            id,
            issue: null,
            loading: false,
          });
        }
      });

    return () => controller.abort();
  }, [id]);

  if (state.id !== id) {
    return {
      issue: cache.get(id) ?? null,
      loading: !cache.has(id),
    };
  }

  return {
    issue: state.issue,
    loading: state.loading,
  };
}