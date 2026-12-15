// Minimal POKD client over CometBFT JSON-RPC.
// Works in Node.js 18+ (global fetch) and browsers.

export class PokdClient {
  constructor(baseUrl) {
    if (!baseUrl) throw new Error("baseUrl is required");
    this.baseUrl = baseUrl.replace(/\/$/, "");
  }

  async #call(method, params) {
    const body = { jsonrpc: "2.0", id: 1, method };
    if (params) body.params = params;
    const res = await fetch(this.baseUrl, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (!res.ok) throw new Error(`pokd sdk: ${method}: HTTP ${res.status}`);
    const data = await res.json();
    if (data.error) throw new Error(`pokd sdk: ${method}: ${data.error.message}`);
    return data.result;
  }

  status() {
    return this.#call("status");
  }

  validators(height = 0) {
    const params = height > 0 ? { height: String(height) } : undefined;
    return this.#call("validators", params);
  }

  block(height = 0) {
    const params = height > 0 ? { height: String(height) } : undefined;
    return this.#call("block", params);
  }

  txByHash(hash) {
    return this.#call("tx", { hash });
  }

  broadcastTxSync(txBytesBase64) {
    return this.#call("broadcast_tx_sync", { tx: txBytesBase64 });
  }
}

export default PokdClient;
export { computeWebhookSignature, verifyWebhookSignature } from "./webhook.js";
