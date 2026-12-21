import { useEffect, useState } from "react";
import { readUniversePreference, writeUniversePreference } from "../lib/universePreferences";
import type { Book } from "../lib/api";
import UniverseDashboard from "./UniverseDashboard";
import ManualTimelinePage from "./ManualTimelinePage";
import "../universe.css";
import CharacterDirectory from "../components/CharacterDirectory";

/** Reader integration for both universe browsing and saved timelines. */
type Props = {
  onOpen: (book: Book) => void;
  refreshKey: number;
  onProgressChange: () => void;
};

/** Presents automatic universe discovery and existing saved reading lists. */
export default function ReadingUniversePage(props: Props) {
  const [view, setView] = useState<"explore" | "saved" | "characters">(() => {
    const saved = readUniversePreference("workspace");
    return saved === "saved" || saved === "characters"
      ? saved : "explore";
  });

  useEffect(() => {
    writeUniversePreference("workspace", view);
  }, [view]);

  return (
    <div className="cosmic-root">
      <nav className="cosmic-tabs" aria-label="Reading Universe views">
        <button
          type="button"
          aria-pressed={view === "explore"}
          onClick={() => setView("explore")}
        >
          Explore universes
        </button>

        <button
          type="button"
          aria-pressed={view === "saved"}
          onClick={() => setView("saved")}
        >
          Saved timelines
        </button>
              <button
          type="button"
          aria-pressed={view === "characters"}
          onClick={() => setView("characters")}
        >
          Characters
        </button>
      </nav>

      {view === "explore" ? (
        <UniverseDashboard {...props} />
      ) : (
        view === "characters" ? (
          <CharacterDirectory onOpen={props.onOpen}/>
        ) : (
          <ManualTimelinePage {...props}/>
        )
      )}
    </div>
  );
}
