import { renderToStaticMarkup } from "react-dom/server";
import { afterEach, describe, expect, it } from "vitest";
import { clearSession, startSession } from "../lib/authSession";
import SettingsPage from "../pages/SettingsPage";
import AccountSettings from "./AccountSettings";
import { avatarInitials } from "./UserAvatar";

afterEach(clearSession);
const props = { libraries: [], theme: "hermes" as const, onThemeChange: () => {}, loading: false, error: "", onRetry: () => {}, onLibrariesChanged: () => {}, scanStates: {}, activeScanId: null, onScan: () => {} };
describe("account settings permissions", () => {
  it("offers My Account to readers without an Administration tab", () => {
    startSession({ id: "reader", username: "reader", role: "reader" }, "csrf", {});
    const html = renderToStaticMarkup(<SettingsPage {...props} />);
    expect(html).toContain("My Account"); expect(html).not.toContain("Administration"); expect(html).not.toContain("Manage accounts");
  });
  it("offers a separate Administration tab to administrators", () => {
    startSession({ id: "owner", username: "owner", role: "admin" }, "csrf", {});
    const html = renderToStaticMarkup(<SettingsPage {...props} />);
    expect(html).toContain("Administration"); expect(html).not.toContain("Manage accounts");
  });
  it("does not render user management for a reader even when requested directly", () => {
    const html = renderToStaticMarkup(<AccountSettings user={{ id: "r", username: "reader", role: "reader" }} section="administration" />);
    expect(html).not.toContain("Create account"); expect(html).not.toContain("Manage accounts");
  });
  it("provides safe initials without an uploaded picture", () => {
    expect(avatarInitials("olivier")).toBe("OL"); expect(avatarInitials(" ")).toBe("?"); expect(avatarInitials("😀a")).toBe("😀A");
  });
});
