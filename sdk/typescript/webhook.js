// Webhook signature helpers for POKD payment/event webhooks (Node.js).
//
// Both directions use the same scheme: hex HMAC-SHA256 over the raw request
// body with a shared secret, sent as the X-POKD-Signature header.
//   - Inbound (PSP -> gateway): mobilegw /webhooks/{providerID}
//   - Outbound (POKD -> your backend): evtwebhook dispatcher
// Always verify over the EXACT raw body bytes you received, before parsing.
import { createHmac, timingSafeEqual } from "node:crypto";

/** Computes the hex HMAC-SHA256 signature for a webhook body. */
export function computeWebhookSignature(body, secret) {
  const data = typeof body === "string" ? body : JSON.stringify(body);
  return createHmac("sha256", secret).update(data).digest("hex");
}

/** Constant-time verification of an X-POKD-Signature header value. */
export function verifyWebhookSignature(body, signatureHex, secret) {
  if (!signatureHex || !secret) return false;
  try {
    const expected = Buffer.from(computeWebhookSignature(body, secret), "hex");
    const got = Buffer.from(String(signatureHex).trim(), "hex");
    if (expected.length !== got.length) return false;
    return timingSafeEqual(expected, got);
  } catch {
    return false;
  }
}
