import { useEffect, useRef, useState } from "react";
import {
  authFetch,
  sessionEpoch,
} from "../lib/authSession";

import { DirectoryPortrait } from "./CharacterDirectory";
import RealityCharacterProfile from "./RealityCharacterProfile";

interface RealityCharacter {
  id: number;
  name: string;
  provider: string;
  externalId: string;
  portraitBookId: string;
  hasPortrait: boolean;
}

interface RealityCharacterPage {
  characters: RealityCharacter[];
  matchedIssues: number;
  indexedIssues: number;
  scannedIssues: number;
  totalIssues: number;
  nextOffset: number;
  hasMore: boolean;
}

export default function RealityCharacters({
    realityId,
  onOpenBook,
}: {
    realityId: number;
  onOpenBook: (book: import("../lib/api").Book) => void;
}) {
    return (
        <RealityCharacterGallery
            key={`${sessionEpoch()}:${realityId}`}
            realityId={realityId}
            onOpenBook={onOpenBook}
        />
    );
}

function RealityCharacterGallery({
  realityId,
  onOpenBook,
}: {
  realityId: number;
  onOpenBook: (book: import("../lib/api").Book) => void;
}) {
  const [expanded, setExpanded] = useState(true);
  const [selectedCharacter, setSelectedCharacter] =
    useState<RealityCharacter | null>(null);
  const [activated, setActivated] = useState(false);
  const galleryRef = useRef<HTMLElement>(null);

  // Activate only when the gallery approaches the viewport.
  useEffect(() => {
    if (activated || !expanded) return;

    const element = galleryRef.current;
    if (!element) return;

    if (!("IntersectionObserver" in window)) {
      setActivated(true);
      return;
    }

    const observer = new IntersectionObserver(
      entries => {
        if (entries.some(entry => entry.isIntersecting)) {
          setActivated(true);
          observer.disconnect();
        }
      },
      { rootMargin: "120px" }
    );

    observer.observe(element);

    return () => observer.disconnect();
  }, [activated, expanded]);
  const [offset, setOffset] = useState(0);
  const [revision, setRevision] = useState(0);

  const [page, setPage] =
    useState<RealityCharacterPage | null>(null);

  const [characters, setCharacters] =
    useState<RealityCharacter[]>([]);

  const [visibleLimit, setVisibleLimit] =
    useState(12);

  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!expanded || !activated) return;

    const controller = new AbortController();
    const generation = sessionEpoch();

    setLoading(true);
    setError("");

    async function load() {
      try {
        const response = await authFetch(
          `/api/realities/${realityId}/characters` +
          `?offset=${offset}`,
          {
            signal: controller.signal,
            cache: "no-store",
          }
        );

        if (!response.ok) {
          throw new Error(
            "Reality characters unavailable"
          );
        }

        const data: RealityCharacterPage =
          await response.json();

        if (!Array.isArray(data.characters)) {
          throw new Error(
            "Invalid character metadata"
          );
        }

        if (
          controller.signal.aborted ||
          generation !== sessionEpoch()
        ) return;

        setCharacters(previous =>
          offset === 0
            ? data.characters
            : [
                ...previous,
                ...data.characters.filter(
                  item => !previous.some(
                    existing => existing.id === item.id
                  )
                ),
              ]
        );

        setPage(data);
      } catch {
        if (!controller.signal.aborted) {
          setError(
            "Unable to load indexed characters."
          );
        }
      } finally {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      }
    }

    // Avoid unnecessary requests during rapid planet selection.
    const timer = setTimeout(() => {
      if (!controller.signal.aborted) {
        void load();
      }
    }, 300);

    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [realityId, expanded, activated, offset, revision]);

  return (
    <section ref={galleryRef} className="atlas-indexed-characters">
      {selectedCharacter && (
        <RealityCharacterProfile
          key={`${sessionEpoch()}:${selectedCharacter.id}`}
          character={selectedCharacter}
          onOpenBook={onOpenBook}
          onClose={() => setSelectedCharacter(null)}
        />
      )}
      <button
        type="button"
        className="hermes-character-toggle"
        aria-expanded={expanded}
        onClick={() =>
          setExpanded(value => !value)
        }
      >
        <span>Character gallery</span>
        <span aria-hidden="true">
          {expanded ? "Hide" : "Show"}
        </span>
      </button>

      {expanded && (
        <>
          <p className="atlas-character-evidence">
            Characters appearing in your associated comics.
            Portraits are generic reference artwork,
            not verified reality-specific variants.
          </p>

          {error && (
            <div role="alert">
              <p>{error}</p>

              <button
                type="button"
                onClick={() =>
                  setRevision(value => value + 1)
                }
              >
                Retry
              </button>
            </div>
          )}

          {!activated && (
            <p className="atlas-character-evidence">
              Character gallery loads when visible.
            </p>
          )}

          <div className="atlas-indexed-grid">
            {characters
              .slice(0, visibleLimit)
              .map(character => (
                <button type="button"
                  key={character.id}
                  className="atlas-indexed-card"
                  aria-haspopup="dialog"
                  aria-label={`View ${character.name} profile`}
                  onClick={() => setSelectedCharacter(character)}
                >
                  <div className="atlas-indexed-art">
                    <DirectoryPortrait
                      character={character}
                    />
                  </div>

                  <strong>{character.name}</strong>
                </button>
              ))}
          </div>

          {loading && (
            <p role="status">
              Discovering associated characters...
            </p>
          )}

          {!loading &&
            !error &&
            page !== null && characters.length === 0 && (
              <p className="atlas-character-evidence">
                No indexed characters found
                in the catalog pages checked.
                Omnibus appearances require verified
                issue identities and completed indexing.
              </p>
            )}

          {page && (
            <p className="atlas-character-evidence">
              Checked up to {page.nextOffset} of{" "}
              {page.totalIssues} catalog issues.
            </p>
          )}

          {characters.length > visibleLimit && (
            <button
              type="button"
              onClick={() =>
                setVisibleLimit(value => value + 12)
              }
            >
              Show 12 more characters
            </button>
          )}

          {page?.hasMore && !loading && !error && (
            <button
              type="button"
              onClick={() =>
                setOffset(page.nextOffset)
              }
            >
              Discover characters in more comics
            </button>
          )}

          <button
            type="button"
            disabled={loading || !activated}
            onClick={() => {
              setCharacters([]);
              setPage(null);
              setError("");
              setOffset(0);
              setVisibleLimit(12);
              setRevision(value => value + 1);
            }}
          >
            Refresh characters
          </button>
        </>
      )}
    </section>
  );
}
