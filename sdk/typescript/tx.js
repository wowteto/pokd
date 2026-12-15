// Minimal Cosmos SIGN_MODE_DIRECT transaction builder for POKD.
//
// Supports MsgSend (bank) and MsgRegisterParty (identity) with hand-rolled
// protobuf wire encoding — no external dependencies. Every transaction is
// signed locally with the wallet key; the caller broadcasts via
// PokdClient.broadcastTxCommit and must surface the exact transaction to
// the user for explicit approval before signing.
import { sha256, signSHA256 } from "./wallet.js";
import { assertSigningAllowed } from "./networks.js";

function toBase64(bytes) {
  if (typeof Buffer !== "undefined") return Buffer.from(bytes).toString("base64");
  let s = "";
  for (const b of bytes) s += String.fromCharCode(b);
  return btoa(s);
}

// ---------- protobuf wire helpers ----------

function uvarint(value) {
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

function concat(parts) {
  const total = parts.reduce((n, p) => n + p.length, 0);
  const out = new Uint8Array(total);
  let off = 0;
  for (const p of parts) {
    out.set(p, off);
    off += p.length;
  }
  return out;
}

const BER = {
  varintField(field, value) {
    return concat([uvarint((field << 3) | 0), uvarint(value)]);
  },
  stringField(field, s) {
    const b = new TextEncoder().encode(s);
    return concat([uvarint((field << 3) | 2), uvarint(b.length), b]);
  },
  bytesField(field, b) {
    return concat([uvarint((field << 3) | 2), uvarint(b.length), b]);
  },
  messageField(field, msgBytes) {
    return BER.bytesField(field, msgBytes);
  },
};

function coinBytes(denom, amount) {
  return concat([BER.stringField(1, denom), BER.stringField(2, String(amount))]);
}

function anyBytes(typeUrl, value) {
  return concat([BER.stringField(1, typeUrl), BER.bytesField(2, value)]);
}

// ---------- message builders ----------

export function msgSendValue(fromAddress, toAddress, amount, denom = "upokd") {
  return concat([
    BER.stringField(1, fromAddress),
    BER.stringField(2, toAddress),
    BER.messageField(3, coinBytes(denom, amount)),
  ]);
}

export function msgRegisterPartyValue(signer, did, controllerAddresses) {
  const parts = [BER.stringField(1, signer), BER.stringField(2, did)];
  for (const addr of controllerAddresses) parts.push(BER.stringField(3, addr));
  return concat(parts);
}

// ---------- TxBody / AuthInfo / SignDoc ----------

function txBodyBytes(messages, memo = "", timeoutHeight = 0) {
  const parts = [];
  for (const m of messages) parts.push(BER.messageField(1, anyBytes(m.typeUrl, m.value)));
  if (memo) parts.push(BER.stringField(2, memo));
  if (timeoutHeight) parts.push(BER.varintField(3, timeoutHeight));
  return concat(parts);
}

function authInfoBytes(publicKeyCompressed, sequence, gasLimit = 200000) {
  const pubKeyAny = anyBytes("/cosmos.crypto.secp256k1.PubKey", BER.bytesField(1, publicKeyCompressed));
  const modeInfo = BER.messageField(1, BER.varintField(1, 1)); // SIGN_MODE_DIRECT = 1
  const signerInfo = concat([
    BER.messageField(1, pubKeyAny),
    BER.messageField(2, modeInfo),
    BER.varintField(3, sequence),
  ]);
  const fee = BER.varintField(3, gasLimit); // gas_limit only; zero fee on devnet/testnet
  return concat([BER.messageField(1, signerInfo), BER.messageField(2, fee)]);
}

/**
 * Builds and signs a SIGN_MODE_DIRECT transaction.
 * wallet: { privateKey (Uint8Array), publicKey (compressed), address }
 * account: { accountNumber (string|number), sequence (string|number) }
 * messages: [{ typeUrl, value (Uint8Array proto) }]
 * Returns base64 TxRaw ready for broadcast_tx_commit.
 */
export async function signTx({ wallet, network, accountNumber, sequence, messages, memo = "", timeoutHeight = 0, gasLimit = 200000 }) {
  assertSigningAllowed(network);
  const body = txBodyBytes(messages, memo, timeoutHeight);
  const authInfo = authInfoBytes(wallet.publicKey, sequence, gasLimit);
  const signDoc = JSON.stringify({
    bodyBytes: toBase64(body),
    authInfoBytes: toBase64(authInfo),
    chainId: network.chainId,
    accountNumber: String(accountNumber),
  });
  const hash = await sha256(new TextEncoder().encode(signDoc));
  const signature = await signSHA256(wallet.privateKey, hash);
  const txRaw = concat([
    BER.bytesField(1, body),
    BER.bytesField(2, authInfo),
    BER.bytesField(3, signature),
  ]);
  return { txBytesBase64: toBase64(txRaw), signDoc };
}
