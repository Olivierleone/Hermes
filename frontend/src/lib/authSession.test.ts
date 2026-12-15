import { afterEach, describe, expect, it, vi } from "vitest";
import { authFetch, clearSession, preferenceStorage, startSession } from "./authSession";
const user = { id: "one", username: "one", role: "reader" as const };
afterEach(() => { clearSession(); vi.unstubAllGlobals(); });
describe("account isolation", () => {
  it("adds CSRF to mutations and aborts requests on logout", async () => {
    startSession(user, "csrf-one", {});
    const mock = vi.fn().mockResolvedValue(new Response("{}")); vi.stubGlobal("fetch", mock);
    await authFetch("/api/books/fixture/progress", { method: "PUT" });
    const options = mock.mock.calls[0][1]; expect(options.headers.get("X-Hermes-CSRF")).toBe("csrf-one");
    clearSession(); expect(options.signal.aborted).toBe(true);
    await expect(authFetch("/api/books")).rejects.toThrow("Session ended");
  });
  it("rejects a response delivered after switching accounts", async () => {
    let resolve!: (response: Response) => void;
    vi.stubGlobal("fetch", vi.fn(() => new Promise<Response>(r => { resolve = r; })));
    startSession(user, "first", {}); const pending = authFetch("/api/books");
    clearSession(); startSession({ ...user, id: "two" }, "second", {});
    resolve(new Response("{}")); await expect(pending).rejects.toThrow("Session changed");
  });
  it("isolates account preferences", () => {
    startSession(user, "first", { "hermes.theme": "light" });
    expect(preferenceStorage.getItem("hermes.theme")).toBe("light");
    clearSession(); startSession({ ...user, id: "two" }, "second", {});
    expect(preferenceStorage.getItem("hermes.theme")).toBeNull();
  });
});
