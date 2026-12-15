import { useState } from "react";
import { Account, authFetch } from "../lib/authSession";
import UserAvatar from "./UserAvatar";

export default function ProfilePicture({ user }: { user: Account }) {
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  async function update(file?: File) {
    setMessage("");
    if (file && (file.size > 2 * 1024 * 1024 || !["image/png", "image/jpeg"].includes(file.type))) {
      setMessage("Choose a PNG or JPEG up to 2 MiB."); return;
    }
    setBusy(true);
    try {
      const response = await authFetch("/api/account/avatar", file
        ? { method: "PUT", headers: { "Content-Type": file.type }, body: file }
        : { method: "DELETE" });
      if (!response.ok) { const data = await response.json(); throw new Error(data.error || "Unable to update picture"); }
      window.dispatchEvent(new Event("hermes-avatar-changed"));
      setMessage(file ? "Profile picture saved." : "Profile picture removed.");
    } catch (e) { setMessage(e instanceof Error ? e.message : "Unable to update picture"); }
    finally { setBusy(false); }
  }
  return <div className="profile-picture-settings"><UserAvatar user={user} /><h3>{user.username}</h3>
    <p>PNG or JPEG, up to 2 MiB, 2048 pixels per side and 4 megapixels. Saved as a 256 × 256 profile picture.</p>
    <label>Upload profile picture<input type="file" accept="image/png,image/jpeg" disabled={busy} onChange={event => { const file = event.target.files?.[0]; event.target.value = ""; if (file) void update(file); }} /></label>
    <button disabled={busy} onClick={() => void update()}>Remove profile picture</button>
    {message && <p role="status">{message}</p>}
  </div>;
}
