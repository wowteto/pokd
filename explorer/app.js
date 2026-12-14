// POKD devnet explorer. Talks to a node's CometBFT JSON-RPC endpoint.
"use strict";

const $ = (id) => document.getElementById(id);

async function rpc(method, params) {
  const base = $("rpc").value.replace(/\/$/, "");
  const body = { jsonrpc: "2.0", id: 1, method };
  if (params) body.params = params;
  const res = await fetch(base, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  const data = await res.json();
  if (data.error) throw new Error(data.error.message);
  return data.result;
}

function showError(err) {
  $("error").textContent = err && err.message ? err.message : String(err);
}

async function refresh() {
  showError(null);
  try {
    const status = await rpc("status");
    const info = status.node_info || {};
    const sync = status.sync_info || {};
    $("status").innerHTML =
      `<table>` +
      `<tr><th>Chain</th><td>${info.network || "-"}</td></tr>` +
      `<tr><th>Latest height</th><td>${sync.latest_block_height || "-"}</td></tr>` +
      `<tr><th>Catching up</th><td>${sync.catching_up ? "yes" : "no"}</td></tr>` +
      `</table>`;

    const { validators } = await rpc("validators");
    const rows = (validators || [])
      .map(
        (v) =>
          `<tr><td><code>${v.address}</code></td><td>${v.voting_power}</td><td>${v.name || ""}</td></tr>`
      )
      .join("");
    $("validators").innerHTML =
      `<table><tr><th>Address</th><th>Power</th><th>Name</th></tr>${rows}</table>`;
  } catch (err) {
    showError(err);
  }
}

async function loadBlock() {
  showError(null);
  try {
    const h = $("height").value;
    const params = h ? { height: h } : undefined;
    const result = await rpc("block", params);
    $("block").textContent = JSON.stringify(result.block, null, 2);
  } catch (err) {
    showError(err);
  }
}

async function loadTx() {
  showError(null);
  try {
    const hash = $("txhash").value.trim();
    if (!hash) throw new Error("enter a transaction hash");
    const result = await rpc("tx", { hash });
    $("tx").textContent = JSON.stringify(result, null, 2);
  } catch (err) {
    showError(err);
  }
}

$("refresh").addEventListener("click", refresh);
$("loadBlock").addEventListener("click", loadBlock);
$("loadTx").addEventListener("click", loadTx);
refresh();
