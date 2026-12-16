import { useEffect, useState } from "react";
import {
  authFetch,
  sessionEpoch,
} from "../lib/authSession";

import { DirectoryPortrait } from "./CharacterDirectory";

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
}: {
  realityId: number;
}) {
  const [expanded, setExpanded] = useState(false);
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
    if (!expanded) return;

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

    void load();

    return () => controller.abort();
  }, [realityId, expanded, offset, revision]);

  return (
    <section className="atlas-indexed-characters">
      <button
        type="button"
        className="hermes-character-toggle"
        aria-expanded={expanded}
        onClick={() =>
          setExpanded(value => !value)
        }
      >
        <span>Characters in your comics</span>
        <span aria-hidden="true">
          {expanded ? "-" : "+"}
        </span>
      </button>

      {expanded && (
        <>
          <p className="atlas-character-evidence">
            From documented comic associations.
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

          <div className="atlas-indexed-grid">
            {characters
              .slice(0, visibleLimit)
              .map(character => (
                <article
                  key={character.id}
                  className="atlas-indexed-card"
                >
                  <div className="atlas-indexed-art">
                    <DirectoryPortrait
                      character={character}
                    />
                  </div>

                  <strong>{character.name}</strong>
                </article>
              ))}
          </div>

          {loading && (
            <p role="status">
              Checking indexed comics...
            </p>
          )}

          {!loading &&
            !error &&
            characters.length === 0 && (
              <p className="atlas-character-evidence">
                No indexed characters found
                in the catalog pages checked.
                Omnibus appearances are not included
                until exact issue matching is available.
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
              Show more characters
            </button>
          )}

          {page?.hasMore && !loading && (
            <button
              type="button"
              onClick={() =>
                setOffset(page.nextOffset)
              }
            >
              Check more comics
            </button>
          )}

          <button
            type="button"
            disabled={loading}
            onClick={() => {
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
