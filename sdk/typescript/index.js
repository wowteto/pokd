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

  /** Broadcasts and waits for inclusion; returns the deliver result. */
  broadcastTxCommit(txBytesBase64) {
    return this.#call("broadcast_tx_commit", { tx: txBytesBase64 });
  }

  /** ABCI query (gRPC services). dataHex is hex-encoded request proto. */
  abciQuery(path, dataHex = "", height = 0) {
    const params = { path, data: dataHex };
    if (height > 0) params.height = String(height);
    return this.#call("abci_query", params);
  }

  /** Decodes an abci_query response value (base64) to bytes. */
  static decodeAbciValue(result) {
    const b64 = result?.response?.value ?? "";
    if (typeof Buffer !== "undefined") return new Uint8Array(Buffer.from(b64, "base64"));
    const bin = atob(b64);
    return Uint8Array.from(bin, (c) => c.charCodeAt(0));
  }
}

export default PokdClient;
export { computeWebhookSignature, verifyWebhookSignature } from "./webhook.js";
