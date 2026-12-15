import ProfilePicture from "./ProfilePicture";
import { useEffect, useState } from "react";
import { Account, authFetch } from "../lib/authSession";
import { forgetBackground, rememberBackground, rememberedCovers, backgroundEnabled, enableBackground } from "../lib/loginBackground";
import { resetAccountPage } from "./AuthGate";

type ManagedAccount = Account & { disabled: boolean };
export default function AccountSettings({ user, section }: { user: Account; section: "account" | "administration" }) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [users, setUsers] = useState<ManagedAccount[]>([]);
  const [remembered, setRemembered] = useState(() => rememberedCovers().length > 0);
  const [backgroundOn, setBackgroundOn] = useState(backgroundEnabled);
  async function request(path: string, method: string, body?: unknown) {
    const response = await authFetch(path, { method, headers: { "Content-Type": "application/json" }, body: body === undefined ? undefined : JSON.stringify(body) });
    const data = await response.json(); if (!response.ok) throw new Error(data.error || "Account request failed"); return data;
  }
  async function refresh() { if (section === "administration" && user.role === "admin") setUsers(await request("/api/admin/users", "GET")); }
  useEffect(() => { void refresh().catch(e => setMessage(String(e))); }, [section]);
  async function action(work: () => Promise<void>) { setBusy(true); setMessage(""); try { await work(); } catch (e) { setMessage(e instanceof Error ? e.message : "Unable to complete request"); } finally { setBusy(false); } }
  return <section className="account-settings" aria-label={section === "account" ? "My Account" : "Administration"}>{section === "account" && <><h2>My Account</h2><ProfilePicture user={user} />
    <form onSubmit={event => { event.preventDefault(); const form = event.currentTarget; const data = new FormData(form); void action(async () => { await request("/api/account/password", "PUT", { currentPassword: data.get("currentPassword"), password: data.get("password") }); form.reset(); resetAccountPage(); }); }}>
      <label>Current password<input name="currentPassword" type="password" autoComplete="current-password" required /></label><label>New password<input name="password" type="password" autoComplete="new-password" required minLength={12} maxLength={1024} /></label><button disabled={busy}>Change password and sign out</button>
    </form><button disabled={busy} onClick={() => void action(async () => { await request("/api/account/sessions", "DELETE"); resetAccountPage(); })}>Sign out all devices</button>
    <button disabled={busy} onClick={() => void action(async () => {
      const values = await request("/api/account/preferences", "GET") as Record<string, string>;
      for (const key of Object.keys(localStorage)) {
        if (key === "hermes.appearance.theme.v1" || key === "hermes.reader.preferences.v1" || key.startsWith("hermes.universe.")) {
          const value = localStorage.getItem(key); if (value !== null) values[key] = value;
        }
      }
      await request("/api/account/preferences", "PUT", values); window.location.reload();
    })}>Import this browser’s previous preferences</button>
    <h3>Remembered login background</h3><p>Enabled by default after sign-in: this browser remembers small cover images after logout. Anyone using this browser can see them. Disable and forget on shared or public devices.</p>
    <p>Remembered background: {backgroundOn ? "Enabled" : "Disabled"}</p>
    <button disabled={busy} onClick={() => void action(async () => { enableBackground(); setBackgroundOn(true); await rememberBackground(); setRemembered(true); setMessage("Background saved on this browser."); })}>{remembered ? "Refresh remembered covers" : "Enable and remember covers"}</button>
    <button disabled={busy} onClick={() => { forgetBackground(); setBackgroundOn(false); setRemembered(false); setMessage("Remembered artwork removed."); }}>Disable and forget background</button>
    </>}{section === "administration" && user.role === "admin" && <><h3>Manage accounts</h3><form onSubmit={event => { event.preventDefault(); const form = event.currentTarget; const data = new FormData(form); void action(async () => { await request("/api/admin/users", "POST", { username: data.get("username"), password: data.get("password"), role: data.get("role") }); form.reset(); await refresh(); setMessage("Account created with empty reading progress."); }); }}>
      <label>Username<input name="username" autoComplete="off" required minLength={3} maxLength={64} /></label><label>Initial password<input name="password" type="password" autoComplete="new-password" required minLength={12} maxLength={1024} /></label><label>Role<select name="role"><option value="reader">Reader</option><option value="admin">Administrator</option></select></label><button disabled={busy}>Create account</button>
    </form><div className="managed-users">{users.map(item => <form key={item.id} onSubmit={event => { event.preventDefault(); const data = new FormData(event.currentTarget); void action(async () => { await request(`/api/admin/users/${encodeURIComponent(item.id)}`, "PUT", { role: data.get("role"), disabled: data.get("disabled") === "on", password: data.get("password") }); if (item.id === user.id) resetAccountPage(); else { await refresh(); setMessage("Account updated; its sessions were revoked."); } }); }}><strong>{item.username}</strong><label>Role<select name="role" defaultValue={item.role}><option value="reader">Reader</option><option value="admin">Administrator</option></select></label><label><input type="checkbox" name="disabled" defaultChecked={item.disabled} /> Disabled</label><label>Reset password (optional)<input name="password" type="password" autoComplete="new-password" minLength={12} maxLength={1024} /></label><button disabled={busy}>Save and revoke sessions</button></form>)}</div></>}
    {message && <p role="status">{message}</p>}
  </section>;
}
