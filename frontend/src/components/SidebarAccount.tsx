import { useState } from "react";
import { authFetch, currentAccount, flushPreferences } from "../lib/authSession";
import { resetAccountPage } from "./AuthGate";
import UserAvatar from "./UserAvatar";
import { backgroundEnabled, rememberedCovers, rememberBackground } from "../lib/loginBackground";

export default function SidebarAccount({ onOpen }: { onOpen: () => void }) {
  const user = currentAccount();
  const [busy, setBusy] = useState(false);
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
  return <div className="sidebar-account">
    <button className="sidebar-link sidebar-profile" onClick={onOpen} aria-label={`My Account: ${user.username}`}><UserAvatar user={user} /><span><strong>{user.username}</strong><small>My Account</small></span></button>
    <button className="sidebar-link sidebar-signout" disabled={busy} onClick={() => void signOut()}>{busy ? "Signing out…" : "Sign out"}</button>
    {error && <p role="alert">{error}</p>}
  </div>;
}
