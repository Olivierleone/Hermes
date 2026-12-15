import { afterEach, describe, expect, it, vi } from "vitest";
import { forgetBackground, rememberedCovers, backgroundEnabled, enableBackground, rememberBackground } from "./loginBackground";
afterEach(() => vi.unstubAllGlobals());
describe("logged-out remembered background", () => {
  it("defaults on, persists disabling, and permits explicit re-enabling", async () => {
    const values = new Map<string, string>();
    vi.stubGlobal("localStorage", { getItem: (key: string) => values.get(key) ?? null, setItem: (key: string, value: string) => values.set(key, value), removeItem: (key: string) => values.delete(key) });
    const fetchMock = vi.fn(); vi.stubGlobal("fetch", fetchMock);
    expect(backgroundEnabled()).toBe(true);
    forgetBackground(); expect(backgroundEnabled()).toBe(false);
    await expect(rememberBackground()).rejects.toThrow("disabled"); expect(fetchMock).not.toHaveBeenCalled();
    enableBackground(); expect(backgroundEnabled()).toBe(true);
  });
  it("uses bounded local image data without private API requests", () => {
    const fetchMock = vi.fn(); vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("localStorage", { getItem: () => JSON.stringify(["/api/books/private/cover", ...Array(20).fill("data:image/jpeg;base64,fixture"), ...Array.from({length:60},(_,i)=>`data:image/jpeg;base64,fixture${i}`)]) });
    expect(rememberedCovers()).toHaveLength(48); expect(fetchMock).not.toHaveBeenCalled();
    expect(new Set(rememberedCovers()).size).toBe(48);
  });
  it("falls back safely when browser storage is unavailable", () => {
    vi.stubGlobal("localStorage", { getItem: () => { throw new Error("blocked"); } });
    expect(rememberedCovers()).toEqual([]);
  });
  it("removes remembered artwork on request", () => {
    const removeItem = vi.fn(); vi.stubGlobal("localStorage", { removeItem });
    forgetBackground(); expect(removeItem).toHaveBeenCalledWith("hermes.login.background.v1");
  });
});
