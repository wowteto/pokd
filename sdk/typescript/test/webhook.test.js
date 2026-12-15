import { test } from "node:test";
import assert from "node:assert/strict";
import { computeWebhookSignature, verifyWebhookSignature } from "../webhook.js";

const SECRET = "test-secret-for-webhook-unit-test";
const BODY = '{"idempotency_key":"settle-1","provider_ref":"psp-tx-9","status":"succeeded","amount":5000,"currency":"USD"}';

test("computeWebhookSignature matches the Go adapter scheme", () => {
  const sig = computeWebhookSignature(BODY, SECRET);
  assert.match(sig, /^[0-9a-f]{64}$/);
  assert.equal(verifyWebhookSignature(BODY, sig, SECRET), true);
});

test("verifyWebhookSignature rejects tampered body and wrong secret", () => {
  const sig = computeWebhookSignature(BODY, SECRET);
  assert.equal(verifyWebhookSignature(BODY.replace("5000", "9000"), sig, SECRET), false);
  assert.equal(verifyWebhookSignature(BODY, sig, "wrong-secret"), false);
  assert.equal(verifyWebhookSignature(BODY, "00", SECRET), false);
  assert.equal(verifyWebhookSignature(BODY, "", SECRET), false);
});
