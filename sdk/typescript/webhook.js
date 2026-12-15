// Webhook signature helpers for POKD payment/event webhooks.
//
// Both directions use the same scheme: hex HMAC-SHA256 over the raw request
// body with a shared secret, sent as the X-POKD-Signature header.
//   - Inbound (PSP -> gateway): mobilegw /webhooks/{providerID}
//   - Outbound (POKD -> your backend): evtwebhook dispatcher
// Always verify over the EXACT raw body bytes you received, before parsing.
//
// Implemented on WebCrypto (browser + Node >= 19) so the same module loads
// in both environments; a static `node:crypto` import would break browsers.
// These functions are async because WebCrypto HMAC is async.
const subtle = globalThis.crypto?.subtle;
if (!subtle) throw new Error("WebCrypto unavailable: use a modern browser or Node >= 19");

const toHex = (bytes) => Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");

/** Computes the hex HMAC-SHA256 signature for a webhook body. */
export async function computeWebhookSignature(body, secret) {
  const data = typeof body === "string" ? body : JSON.stringify(body);
  const key = await subtle.importKey("raw", new TextEncoder().encode(secret), { name: "HMAC", hash: "SHA-256" }, false, ["sign"]);
  const sig = await subtle.sign("HMAC", key, new TextEncoder().encode(data));
  return toHex(new Uint8Array(sig));
}

/** Constant-time verification of an X-POKD-Signature header value. */
export async function verifyWebhookSignature(body, signatureHex, secret) {
  if (!signatureHex || !secret) return false;
  try {
    const expected = await computeWebhookSignature(body, secret);
    const got = String(signatureHex).trim().toLowerCase();
    if (got.length !== expected.length) return false;
    let diff = 0;
    for (let i = 0; i < expected.length; i++) diff |= expected.charCodeAt(i) ^ got.charCodeAt(i);
    return diff === 0;
  } catch {
    return false;
  }
}
