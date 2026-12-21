import {
  createContext,
  useContext,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";

import {
  getFavourites,
  saveFavourite,
} from "../lib/api";

import {
  currentAccount,
  sessionEpoch,
} from "../lib/authSession";

type FavouritesState = {
  ids: ReadonlySet<string>;
  pending: ReadonlySet<string>;
  ready: boolean;
  error: string;
  revision: number;
  toggle: (id: string) => Promise<void>;
  reload: () => void;
};

const FavouritesContext =
  createContext<FavouritesState | null>(null);

export default function FavouritesProvider({
  children,
}: {
  children: ReactNode;
}) {
  const [ids, setIds] = useState<Set<string>>(new Set());
  const [pending, setPending] = useState<Set<string>>(new Set());
  const [ready, setReady] = useState(false);
  const [error, setError] = useState("");
  const [revision, setRevision] = useState(0);
  const [reloadKey, setReloadKey] = useState(0);

  const idsRef = useRef(new Set<string>());
  const pendingRef = useRef(new Set<string>());
  const alive = useRef(false);
  const readyRef = useRef(false);
  const loadingRef = useRef(false);
  const generation = useRef(sessionEpoch());

  function sessionValid() {
    return alive.current &&
      generation.current === sessionEpoch() &&
      currentAccount() !== null;
  }

  useEffect(() => {
    const controller = new AbortController();

    alive.current = true;
    generation.current = sessionEpoch();

    readyRef.current = false;
    loadingRef.current = true;

    setReady(false);
    setError("");

    getFavourites(controller.signal)
      .then(result => {
        if (controller.signal.aborted || !sessionValid()) return;

        if (
          !Array.isArray(result.bookIds) ||
          !result.bookIds.every(id => typeof id === "string")
        ) {
          throw new Error("Invalid favourites response");
        }

        idsRef.current = new Set(result.bookIds);
        setIds(new Set(idsRef.current));
        readyRef.current = true;
        loadingRef.current = false;
        setReady(true);
        setRevision(value => value + 1);
      })
      .catch(() => {
        if (controller.signal.aborted || !sessionValid()) return;
        readyRef.current = false;
        loadingRef.current = false;
        setError("Unable to load favourites. Please retry.");
      });

    return () => {
      alive.current = false;
      readyRef.current = false;
      loadingRef.current = false;
      controller.abort();
    };
  }, [reloadKey]);

  function update(id: string, favourite: boolean) {
    const next = new Set(idsRef.current);

    if (favourite) {
      next.add(id);
    } else {
      next.delete(id);
    }

    idsRef.current = next;
    setIds(next);
  }

  async function toggle(id: string) {
    if (
      !readyRef.current ||
      loadingRef.current ||
      !sessionValid() ||
      pendingRef.current.has(id)
    ) {
      return;
    }

    const epoch = sessionEpoch();
    const previous = idsRef.current.has(id);

    pendingRef.current.add(id);
    setPending(new Set(pendingRef.current));
    setError("");

    update(id, !previous);

    try {
      const result = await saveFavourite(id, !previous);

      if (!sessionValid() || epoch !== sessionEpoch()) return;

      if (
        result.bookId !== id ||
        result.favourite !== !previous
      ) {
        throw new Error("Invalid favourite save response");
      }

      setRevision(value => value + 1);
    } catch {
      if (!sessionValid() || epoch !== sessionEpoch()) return;

      update(id, previous);
      setError("Unable to save favourite. Please retry.");
    } finally {
      if (sessionValid() && epoch === sessionEpoch()) {
        pendingRef.current.delete(id);
        setPending(new Set(pendingRef.current));
      }
    }
  }

  function reload() {
    if (
      !sessionValid() ||
      loadingRef.current ||
      pendingRef.current.size > 0
    ) return;

    readyRef.current = false;
    loadingRef.current = true;

    setReady(false);
    setReloadKey(value => value + 1);
  }

  return (
    <FavouritesContext.Provider value={{
      ids,
      pending,
      ready,
      error,
      revision,
      toggle,
      reload,
    }}>
      {children}
    </FavouritesContext.Provider>
  );
}

export function useFavourites() {
  const context = useContext(FavouritesContext);

  if (!context) {
    throw new Error("FavouritesProvider is missing");
  }

  return context;
}
