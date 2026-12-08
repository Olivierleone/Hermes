import React from "react";
import {
  ReaderPreferences,
  ReadingLayout,
  ReadingDirection,
  defaultPreferences,
} from "../lib/readerPreferences";

/**
 * Current reader preferences and callbacks for changes and closing the panel.
 */
type Props = {
  preferences: ReaderPreferences;
  onChange: (preferences: ReaderPreferences) => void;
  onClose: () => void;
};

/**
 * Renders controlled layout, direction, fitting and spread options, including reset to defaults.
 * @param props - Preferences and callbacks.
 */
export default function ReaderSettings({
  preferences,
  onChange,
  onClose,
}: Props) {
  /**
   * Merges partial settings into the current preferences and sends the result to the parent.
   * @param changes - Fields to replace.
   */
  function update(changes: Partial<ReaderPreferences>) {
    onChange({ ...preferences, ...changes });
  }

  return (
    <div className="reader-settings-panel">
      <div className="reader-settings-heading">
        <h3>Reader settings</h3>
        <button onClick={onClose} aria-label="Close settings">
          &#10005;
        </button>
      </div>

      <label>Reading layout</label>

      <div className="reader-setting-options">
        {([
          ["single", "Single page"],
          ["double", "Double page"],
          ["vertical", "Vertical scroll"],
        ] as [ReadingLayout, string][]).map(([value, label]) => (
          <button
            key={value}
            className={preferences.layout === value ? "selected" : ""}

            onClick={() => update({ layout: value })}
          >
            {label}
          </button>
        ))}
      </div>

      <label>Reading direction</label>

      <div className="reader-setting-options">
        {([
          ["ltr", "Left to right"],
          ["rtl", "Right to left"],
        ] as [ReadingDirection, string][]).map(([value, label]) => (
          <button
            key={value}
            className={preferences.direction === value ? "selected" : ""}
            onClick={() => update({ direction: value })}
          >
            {label}
          </button>
        ))}
      </div>

      <label>Page fitting</label>

      <div className="reader-setting-options">
        <button
          className={preferences.fit === "height" ? "selected" : ""}
          onClick={() => update({ fit: "height" })}
        >
          Fit height
        </button>

        <button
          className={preferences.fit === "width" ? "selected" : ""}
          onClick={() => update({ fit: "width" })}
        >
          Fit width
        </button>
      </div>

      <label className="reader-setting-toggle">
        <input
          type="checkbox"
          checked={preferences.coverFirst}
          onChange={e => update({ coverFirst: e.target.checked })}
        />
        Display cover separately
      </label>

      <label className="reader-setting-toggle">
        <input
          type="checkbox"
          checked={preferences.landscapeDetection}
          onChange={e => update({
            landscapeDetection: e.target.checked
          })}
        />
        Automatic landscape detection
      </label>

      <button
        className="reader-settings-reset"
        onClick={() => onChange({ ...defaultPreferences })}
      >
        Reset to defaults
      </button>
    </div>
  );
}
