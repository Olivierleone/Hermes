import { useEffect, useState } from "react";
import { Account, authFetch } from "../lib/authSession";

export function avatarInitials(username: string): string {
  return Array.from(username.trim()).slice(0, 2).join("").toUpperCase() || "?";
}

export default function UserAvatar({ user }: { user: Account }) {
  const [url, setUrl] = useState("");
  const [revision, setRevision] = useState(0);
  useEffect(() => {
    const update = () => setRevision(value => value + 1);
    window.addEventListener("hermes-avatar-changed", update);
    return () => window.removeEventListener("hermes-avatar-changed", update);
  }, []);
  useEffect(() => {
    const controller = new AbortController(); let imageURL = "";
    setUrl("");
    void authFetch("/api/account/avatar", { signal: controller.signal, cache: "no-store" })
      .then(async response => {
        if (!response.ok) return;
        const blob = await response.blob();
        if (controller.signal.aborted) return;
        imageURL = URL.createObjectURL(blob); setUrl(imageURL);
      }).catch(() => {});
    return () => { controller.abort(); if (imageURL) URL.revokeObjectURL(imageURL); };
  }, [user.id, revision]);
  return <span className="user-avatar" aria-hidden="true">{url ? <img src={url} alt="" onError={() => setUrl("")} /> : avatarInitials(user.username)}</span>;
}
