import SidebarIcon from "./SidebarIcon";
import { useState } from "react";
import { authFetch, currentAccount, flushPreferences } from "../lib/authSession";
import { resetAccountPage } from "./AuthGate";
import UserAvatar from "./UserAvatar";
import { backgroundEnabled, rememberedCovers, rememberBackground } from "../lib/loginBackground";

export default function SidebarAccount({ onOpen }: { onOpen: () => void }) {
  const user = currentAccount();
  const [busy, setBusy] = useState(false);
  const [expanded, setExpanded] = useState(false);
  const [error, setError] = useState("");
  if (!user) return null;
  async function signOut() {
    setBusy(true); setError("");
    try {
      await flushPreferences().catch(() => {});
      if (backgroundEnabled() && !rememberedCovers().length) await rememberBackground().catch(() => {});
      const response = await authFetch("/api/auth/logout", { method: "POST" });
      if (!response.ok) throw new Error("Sign out failed. Please retry.");
      resetAccountPage();
    } catch (e) { setError(e instanceof Error ? e.message : "Unable to sign out"); setBusy(false); }
  }
  return (
    <div
      className="sidebar-account"
      onKeyDown={event => {
        if (event.key === "Escape" && expanded) {
          event.stopPropagation();
          setExpanded(false);
          event.currentTarget.querySelector<HTMLButtonElement>(
            ".sidebar-profile"
          )?.focus();
        }
      }}
    >
      {expanded && (
        <div id="sidebar-account-actions" className="sidebar-account-actions">
          <button
            type="button"
            className="sidebar-link"
            onClick={() => {
              setExpanded(false);
              onOpen();
            }}
          >
            <SidebarIcon name="account" />
            My account
          </button>
          <button
            type="button"
            className="sidebar-link sidebar-signout"
            disabled={busy}
            onClick={() => void signOut()}
          >
            <SidebarIcon name="logout" />
            {busy ? "Signing out..." : "Sign out"}
          </button>
        </div>
      )}

      <button
        type="button"
        className="sidebar-link sidebar-profile"
        aria-label={`Account options: ${user.username}`}
        aria-expanded={expanded}
        aria-controls={expanded ? "sidebar-account-actions" : undefined}
        onClick={() => setExpanded(value => !value)}
      >
        <UserAvatar user={user} />
        <span className="sidebar-profile-name">
          <strong>{user.username}</strong>
          <small>My account</small>
        </span>
        <SidebarIcon name="chevron" />
      </button>

      {error && <p role="alert">{error}</p>}
    </div>
  );
}
