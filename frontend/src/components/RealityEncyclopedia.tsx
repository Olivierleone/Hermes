import type { RealitySummary } from "../lib/universeApi";
import RealityCharacters from "./RealityCharacters";

/** Presents sourced world information separately from local evidence. */
export default function RealityEncyclopedia({
  reality,
  onOpenBook,
}: {
  reality: RealitySummary;
  onOpenBook: (book: import("../lib/api").Book) => void;
}) {
  const lore = reality.lore;

  return (
    <div className="atlas-encyclopedia">
      <section className="atlas-encyclopedia-section">
        <h4>World history and lore</h4>

        {lore ? (
          <>
            <p className="atlas-lore-description">
              {lore.description}
            </p>

            {lore.keyPublication && (
              <div className="atlas-publication">
                <small>Key publication</small>
                <strong>{lore.keyPublication}</strong>
              </div>
            )}

            <details className="atlas-lore-source">
              <summary>Encyclopedia source</summary>
              <a
                href={lore.sourceUrl}
                target="_blank"
                rel="noopener noreferrer"
              >
                {lore.sourceTitle}
              </a>
              <p>Reviewed {lore.reviewedAt}</p>
            </details>
          </>
        ) : (
          <p className="atlas-lore-unavailable">
            A sourced description has not yet been added
            for this reality.
          </p>
        )}
      </section>

      <section className="atlas-encyclopedia-section">
        <h4>Characters from your collection</h4>
        <RealityCharacters
          key={reality.id}
          realityId={reality.id}
          onOpenBook={onOpenBook}
        />
      </section>

      {lore && lore.characters.length > 0 && (
        <section className="atlas-encyclopedia-section">
          <h4>Documented inhabitants and characters</h4>

          <div className="atlas-character-grid">
            {lore.characters.map(name => (
              <div className="atlas-character" key={name}>
                <span
                  className="atlas-character-symbol"
                  aria-hidden="true"
                >
                  {name.charAt(0)}
                </span>
                <strong>{name}</strong>
              </div>
            ))}
          </div>

          <p className="atlas-encyclopedia-note">
            Selected character associations from the
            encyclopedia source, not a complete roster.
          </p>
        </section>
      )}


    </div>
  );
}
