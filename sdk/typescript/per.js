// PER + account query helpers over CometBFT abci_query.
//
// Requests are hand-encoded single-field protos; responses are decoded with
// a small generic wire parser. This avoids any protobuf-codegen dependency
// while covering the explorer/wallet read paths.
import { PokdClient } from "./index.js";

// ---------- proto wire helpers ----------

function uvarintEncode(value) {
  let v = BigInt(value);
  const out = [];
  do {
    let b = Number(v & 0x7fn);
    v >>= 7n;
    if (v > 0n) b |= 0x80;
    out.push(b);
  } while (v > 0n);
  return Uint8Array.from(out);
}

function encodeStringField(field, s) {
  const b = new TextEncoder().encode(s);
  return concatBytes([uvarintEncode((field << 3) | 2), uvarintEncode(b.length), b]);
}

function concatBytes(parts) {
  const total = parts.reduce((n, p) => n + p.length, 0);
  const out = new Uint8Array(total);
  let off = 0;
  for (const p of parts) {
    out.set(p, off);
    off += p.length;
  }
  return out;
}

function toHex(bytes) {
  return Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
}

/** Generic proto wire parser: fieldNumber -> [{wire, varint?, bytes?}]. */
export function parseProtoFields(bytes) {
  const fields = new Map();
  let i = 0;
  const readVarint = () => {
    let shift = 0n;
    let result = 0n;
    for (;;) {
      const b = bytes[i++];
      result |= BigInt(b & 0x7f) << shift;
      if (!(b & 0x80)) break;
      shift += 7n;
    }
    return result;
  };
  while (i < bytes.length) {
    const key = readVarint();
    const field = Number(key >> 3n);
    const wire = Number(key & 7n);
    let entry;
    if (wire === 0) {
      entry = { wire, varint: readVarint() };
    } else if (wire === 2) {
      const len = Number(readVarint());
      entry = { wire, bytes: bytes.slice(i, i + len) };
      i += len;
    } else if (wire === 1) {
      entry = { wire, bytes: bytes.slice(i, i + 8) };
      i += 8;
    } else if (wire === 5) {
      entry = { wire, bytes: bytes.slice(i, i + 4) };
      i += 4;
    } else {
      throw new Error(`proto: unsupported wire type ${wire}`);
    }
    if (!fields.has(field)) fields.set(field, []);
    fields.get(field).push(entry);
  }
  return fields;
}

const strField = (fields, n) => {
  const e = fields.get(n)?.find((x) => x.wire === 2);
  return e ? new TextDecoder().decode(e.bytes) : "";
};
const intField = (fields, n) => {
  const e = fields.get(n)?.find((x) => x.wire === 0);
  return e ? Number(e.varint) : 0;
};
const bytesFields = (fields, n) =>
  (fields.get(n) ?? []).filter((x) => x.wire === 2).map((x) => x.bytes);
const msgFields = (fields, n) =>
  bytesFields(fields, n).map((b) => parseProtoFields(b));

// ---------- record decoders (field numbers from proto definitions) ----------

export function decodeRightsRecord(bytes) {
  const f = parseProtoFields(bytes);
  return {
    rightsId: strField(f, 1),
    issuer: strField(f, 2),
    holderKind: strField(f, 3),
    holderRef: strField(f, 4),
    category: strField(f, 5),
    profile: strField(f, 6),
    jurisdictionCountry: strField(f, 7),
    state: strField(f, 8),
    actionSeq: intField(f, 9),
    version: intField(f, 10),
    issuedAt: intField(f, 11),
    updatedAt: intField(f, 12),
    effectiveFrom: intField(f, 13),
    expiresAt: intField(f, 14),
    evidenceHashes: bytesFields(f, 15).map(toHex),
    exerciseId: strField(f, 16),
    suspendedFrom: strField(f, 17),
  };
}

export function decodeDelegationRecord(bytes) {
  const f = parseProtoFields(bytes);
  return {
    delegationId: strField(f, 1),
    rightsId: strField(f, 2),
    holderDid: strField(f, 3),
    delegateDid: strField(f, 4),
    expiresAtHeight: intField(f, 5),
    status: strField(f, 6),
    createdHeight: intField(f, 7),
  };
}

// ---------- queries ----------

async function abci(client, path, requestBytes) {
  const result = await client.abciQuery(path, toHex(requestBytes));
  if (result?.response?.code !== 0 && result?.response?.code !== undefined) {
    const log = result.response.log || "abci error";
    throw new Error(`pokd: ${path}: ${log}`);
  }
  return PokdClient.decodeAbciValue(result);
}

export async function queryRight(client, rightsId) {
  const bytes = await abci(client, "/pokd.rights.v1.Query/Right", encodeStringField(1, rightsId));
  const f = parseProtoFields(bytes);
  const recs = bytesFields(f, 1);
  return recs.length ? decodeRightsRecord(recs[0]) : null;
}

export async function queryRightsByHolder(client, holderRef) {
  const bytes = await abci(client, "/pokd.rights.v1.Query/RightsByHolder", encodeStringField(1, holderRef));
  const f = parseProtoFields(bytes);
  return bytesFields(f, 1).map((b) => decodeRightsRecord(b));
}

export async function queryDelegation(client, delegationId) {
  const bytes = await abci(client, "/pokd.rights.v1.Query/Delegation", encodeStringField(1, delegationId));
  const f = parseProtoFields(bytes);
  const recs = bytesFields(f, 1);
  return recs.length ? decodeDelegationRecord(recs[0]) : null;
}

export async function queryAccount(client, address) {
  const bytes = await abci(client, "/cosmos.auth.v1beta1.Query/Account", encodeStringField(1, address));
  // Response: field 1 = Any{type_url, value=BaseAccount}
  const f = parseProtoFields(bytes);
  const anys = msgFields(f, 1);
  if (!anys.length) return { address, accountNumber: 0, sequence: 0 };
  const anyFields = anys[0];
  const values = bytesFields(anyFields, 2);
  if (!values.length) return { address, accountNumber: 0, sequence: 0 };
  const base = parseProtoFields(values[0]);
  return {
    address: strField(base, 1) || address,
    accountNumber: intField(base, 3),
    sequence: intField(base, 4),
  };
}

export async function queryBalance(client, address, denom = "upokd") {
  const req = concatBytes([encodeStringField(1, address), encodeStringField(2, denom)]);
  const bytes = await abci(client, "/cosmos.bank.v1beta1.Query/Balance", req);
  const f = parseProtoFields(bytes);
  const coins = msgFields(f, 1);
  if (!coins.length) return { denom, amount: "0" };
  return { denom: strField(coins[0], 1) || denom, amount: strField(coins[0], 2) || "0" };
}
