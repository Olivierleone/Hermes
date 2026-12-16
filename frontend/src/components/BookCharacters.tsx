import { useEffect, useMemo, useState } from "react";
import { authFetch } from "../lib/authSession";
import "./book-characters.css";

export interface CharacterProfile {
  id: number;
  name: string;
  provider: string;
  externalId: string;
  issueIds: string[];
  hasPortrait: boolean;
}

interface CharacterResponse {
  characters: CharacterProfile[];
  count: number;
  source: string;
}

interface BookCharactersProps {
  bookId: string;
}

function CharacterPortrait({
  bookId,
  character,
}: {
  bookId: string;
  character: CharacterProfile;
}) {
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    setFailed(false);
  }, [bookId, character.id, character.hasPortrait]);

  if (!character.hasPortrait || failed) {
    return (
      <div
        className="hermes-character-placeholder"
        aria-label="Portrait unavailable"
      >
        <svg
          viewBox="0 0 48 48"
          width="48"
          height="48"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.5"
          aria-hidden="true"
        >
          <circle cx="24" cy="16" r="8" />
          <path d="M8 42v-4c0-9 7-14 16-14s16 5 16 14v4" />
        </svg>
      </div>
    );
  }

  return (
    <img
      className="hermes-character-portrait"
      src={
        `/api/books/${encodeURIComponent(bookId)}` +
        `/characters/${character.id}/portrait`
      }
      alt={character.name}
      loading="lazy"
      decoding="async"
      onError={() => setFailed(true)}
    />
  );
}

export function CharacterGallery({
  bookId,
  characters,
}: {
  bookId: string;
  characters: CharacterProfile[];
}) {
  const [search, setSearch] = useState("");
  const [selectedId, setSelectedId] =
    useState<number | null>(null);

  const [visibleLimit, setVisibleLimit] =
    useState(48);

  useEffect(() => {
    setSearch("");
    setSelectedId(null);
    setVisibleLimit(48);
  }, [bookId]);

  const filtered = useMemo(() => {
    const query = search.trim().toLowerCase();

    return characters.filter((character) =>
      character.name.toLowerCase().includes(query)
    );
  }, [characters, search]);

  const selected = characters.find(
    (character) => character.id === selectedId
  );

  return (
    <section className="hermes-characters">
      <header className="hermes-character-heading">
        <div>
          <h2>Characters</h2>
          <p>
            {characters.length} indexed{" "}
            {characters.length === 1
              ? "character"
              : "characters"}
          </p>
        </div>

        <input
          type="search"
          placeholder="Search characters..."
          aria-label="Search characters"
          value={search}
          onChange={(event) => {
            setSearch(event.target.value);
            setVisibleLimit(48);
          }}
        />
      </header>

      {selected && (
        <div className="hermes-character-profile">
          <div className="hermes-character-profile-art">
            <CharacterPortrait
              bookId={bookId}
              character={selected}
            />
          </div>

          <div className="hermes-character-profile-info">
            <span className="hermes-character-eyebrow">
              Character profile
            </span>

            <h3>{selected.name}</h3>

            <p>
              Listed in {selected.issueIds.length}{" "}
              {selected.issueIds.length === 1
                ? "issue"
                : "issues"}
              {" "}within this book.
            </p>

            <p className="hermes-character-provenance">
              Source: {selected.provider}
            </p>

            <p className="hermes-character-provenance">
              Issue metadata only. Universe variant
              and page appearances are not verified.
            </p>

            <button
              type="button"
              className="hermes-character-action"
              onClick={() => setSelectedId(null)}
            >
              Close profile
            </button>
          </div>
        </div>
      )}

      {filtered.length === 0 ? (
        <div className="hermes-character-empty">
          {characters.length === 0
            ? "No character metadata available yet."
            : "No matching characters."}
        </div>
      ) : (
        <div className="hermes-character-grid">
          {filtered.slice(0, visibleLimit).map(
            (character) => (
              <button
                key={character.id}
                type="button"
                className={
                  "hermes-character-card" +
                  (selectedId === character.id
                    ? " is-selected"
                    : "")
                }
                onClick={() =>
                  setSelectedId(character.id)
                }
                aria-pressed={
                  selectedId === character.id
                }
              >
                <div className="hermes-character-art">
                  <CharacterPortrait
                    bookId={bookId}
                    character={character}
                  />
                </div>

                <div className="hermes-character-card-info">
                  <strong>{character.name}</strong>
                  <span>
                    {character.issueIds.length}{" "}
                    {character.issueIds.length === 1
                      ? "issue"
                      : "issues"}
                  </span>
                </div>
              </button>
            )
          )}
        </div>
      )}

      {filtered.length > visibleLimit && (
        <button
          type="button"
          className="hermes-character-action"
          onClick={() =>
            setVisibleLimit((limit) => limit + 48)
          }
        >
          Load more characters
        </button>
      )}
    </section>
  );
}

export default function BookCharacters({
  bookId,
}: BookCharactersProps) {
  const [response, setResponse] =
    useState<{
      bookId: string;
      data: CharacterResponse;
    } | null>(null);

  const [failedBook, setFailedBook] =
    useState<string | null>(null);

  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    const controller = new AbortController();

    setResponse(null);
    setFailedBook(null);

    async function load() {
      try {
        const result = await authFetch(
          `/api/books/${encodeURIComponent(bookId)}/characters`,
          {
            credentials: "same-origin",
            cache: "no-store",
            signal: controller.signal,
          }
        );

        if (!result.ok) {
          throw new Error(
            "Character metadata unavailable"
          );
        }

        const data: CharacterResponse =
          await result.json();

        if (!Array.isArray(data.characters)) {
          throw new Error(
            "Invalid character response"
          );
        }

        if (!controller.signal.aborted) {
          setResponse({ bookId, data });
        }
      } catch {
        if (!controller.signal.aborted) {
          setFailedBook(bookId);
        }
      }
    }

    void load();

    return () => controller.abort();
  }, [bookId, attempt]);

  if (failedBook === bookId) {
    return (
      <section className="hermes-character-empty">
        <p>Unable to load characters.</p>

        <button
          type="button"
          className="hermes-character-action"
          onClick={() => {
            setFailedBook(null);
            setAttempt((value) => value + 1);
          }}
        >
          Retry
        </button>
      </section>
    );
  }

  if (!response || response.bookId !== bookId) {
    return (
      <div
        className="hermes-character-empty"
        role="status"
      >
        Loading characters...
      </div>
    );
  }

  return (
    <CharacterGallery
      key={bookId}
      bookId={bookId}
      characters={response.data.characters}
    />
  );
}

export function BookCharactersPanel({
  bookId,
}: {
  bookId: string;
}) {
  const [expanded, setExpanded] = useState(false);

  return (
    <section className="hermes-book-character-panel">
      <button
        type="button"
        className="hermes-character-toggle"
        aria-expanded={expanded}
        onClick={() => setExpanded(value => !value)}
      >
        <span>Characters</span>
        <span aria-hidden="true">
          {expanded ? "−" : "+"}
        </span>
      </button>

      {expanded && (
        <BookCharacters key={bookId} bookId={bookId}/>
      )}
    </section>
  );
}
