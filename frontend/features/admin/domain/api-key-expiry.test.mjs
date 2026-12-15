import assert from "node:assert/strict";
import test from "node:test";

import { importTypeScript } from "./typescript-test-loader.mjs";

const { apiKeyExpiryState, dateTimeLocalToISO, isoToDateTimeLocal } = await importTypeScript(new URL("./api-key-expiry.ts", import.meta.url));

test("round-trips a datetime-local value through the stored instant", () => {
  const local = "2027-01-31T18:30";
  const instant = dateTimeLocalToISO(local);
  assert.equal(typeof instant, "string");
  assert.ok(instant?.endsWith("Z"));
  assert.equal(isoToDateTimeLocal(instant), local);
});

test("treats blank or unparseable input as no expiry", () => {
  assert.equal(dateTimeLocalToISO(""), undefined);
  assert.equal(dateTimeLocalToISO("   "), undefined);
  assert.equal(dateTimeLocalToISO("not-a-date"), undefined);
  assert.equal(isoToDateTimeLocal(undefined), "");
  assert.equal(isoToDateTimeLocal("not-a-date"), "");
});

test("classifies expiry states relative to the supplied clock", () => {
  const now = Date.parse("2027-01-01T00:00:00Z");
  assert.equal(apiKeyExpiryState(undefined, now), "none");
  assert.equal(apiKeyExpiryState("2026-12-31T00:00:00Z", now), "expired");
  assert.equal(apiKeyExpiryState("2027-01-05T00:00:00Z", now), "expiring");
  assert.equal(apiKeyExpiryState("2027-03-01T00:00:00Z", now), "valid");
});
