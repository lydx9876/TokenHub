import { describe, expect, it } from "vitest";

import { keyCreatePayload, keyPatchPayload } from "./payloads";

const base = { name: "expiry-key", group: "default", model_access_mode: "inherit", owner_user_id: "user_ui" };

describe("API key expiry payloads", () => {
  it("sends the chosen local instant on create", () => {
    const payload = keyCreatePayload({ ...base, expires_at: "2027-01-31T18:30" });
    expect(payload.expires_at).toBe(new Date("2027-01-31T18:30").toISOString());
  });

  it("omits expires_at on create when the field is blank", () => {
    expect(keyCreatePayload({ ...base, expires_at: "" }).expires_at).toBeUndefined();
  });

  it("keeps the chosen instant on patch", () => {
    const payload = keyPatchPayload({ ...base, status: "active", expires_at: "2027-01-31T18:30" });
    expect(payload.expires_at).toBe(new Date("2027-01-31T18:30").toISOString());
  });

  it("clears the expiry on patch when the field is blank", () => {
    expect(keyPatchPayload({ ...base, status: "active", expires_at: "" }).expires_at).toBeNull();
  });
});
