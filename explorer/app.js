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

function el(tag, text, className) {
  const n = document.createElement(tag);
  if (className) n.className = className;
  if (text !== undefined && text !== null) n.textContent = String(text);
  return n;
}

function makeTable(headers, rows) {
  const table = document.createElement("table");
  const hdrTr = document.createElement("tr");
  for (const h of headers) hdrTr.appendChild(el("th", h));
  table.appendChild(hdrTr);
  for (const cells of rows) {
    const tr = document.createElement("tr");
    for (const c of cells) tr.appendChild(c);
    table.appendChild(tr);
  }
  return table;
}

async function refresh() {
  showError(null);
  try {
    const status = await rpc("status");
    const info = status.node_info || {};
    const sync = status.sync_info || {};
    $("status").replaceChildren(
      makeTable(
        ["Field", "Value"],
        [
          [el("td", "Chain"), el("td", info.network || "-")],
          [el("td", "Latest height"), el("td", sync.latest_block_height || "-")],
          [el("td", "Catching up"), el("td", sync.catching_up ? "yes" : "no")],
        ],
      ),
    );

    const { validators } = await rpc("validators");
    const vRows = (validators || []).map((v) => {
      const addrTd = document.createElement("td");
      addrTd.appendChild(el("code", v.address));
      return [addrTd, el("td", v.voting_power), el("td", v.name || "")];
    });
    $("validators").replaceChildren(makeTable(["Address", "Power", "Name"], vRows));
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
