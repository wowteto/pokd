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

export function msgBindPaymentAddressValue(signer, did, rail, address) {
  return concat([
    BER.stringField(1, signer),
    BER.stringField(2, did),
    BER.stringField(3, rail),
    BER.stringField(4, address),
  ]);
}

export function msgRotateAuthorityValue(signer, newAuthority, confirmNewAuthority) {
  return concat([
    BER.stringField(1, signer),
    BER.stringField(2, newAuthority),
    BER.stringField(3, confirmNewAuthority),
  ]);
}

// ---------- TxBody / AuthInfo / SignDoc ----------

function txBodyBytes(messages, memo = "", timeoutHeight = 0) {
  const parts = [];
  for (const m of messages) parts.push(BER.messageField(1, anyBytes(m.typeUrl, m.value)));
  if (memo) parts.push(BER.stringField(2, memo));
  if (timeoutHeight) parts.push(BER.varintField(3, timeoutHeight));
  return concat(parts);
}

function authInfoBytes(publicKeyCompressed, sequence, gasLimit = 200000, feeAmount = "0", feeDenom = "upokd", feeGranter = "") {
  const pubKeyAny = anyBytes("/cosmos.crypto.secp256k1.PubKey", BER.bytesField(1, publicKeyCompressed));
  const modeInfo = BER.messageField(1, BER.varintField(1, 1)); // SIGN_MODE_DIRECT = 1
  const signerInfoParts = [
    BER.messageField(1, pubKeyAny),
    BER.messageField(2, modeInfo),
  ];
  // proto3 omits zero values; the server re-marshals AuthInfo, so an explicit
  // sequence=0 would change the sign bytes. Omit it (matches SDK builders).
  if (Number(sequence) !== 0) signerInfoParts.push(BER.varintField(3, sequence));
  const signerInfo = concat(signerInfoParts);
  const feeParts = [];
  if (feeAmount && String(feeAmount) !== "0") {
    feeParts.push(BER.messageField(1, coinBytes(feeDenom, String(feeAmount))));
  }
  feeParts.push(BER.varintField(2, gasLimit)); // Fee.gas_limit is field 2
  if (feeGranter) feeParts.push(BER.stringField(4, feeGranter)); // cosmos.tx.v1beta1.Fee: payer=3, granter=4
  const fee = concat(feeParts);
  return concat([BER.messageField(1, signerInfo), BER.messageField(2, fee)]);
}

/**
 * Builds and signs a SIGN_MODE_DIRECT transaction.
 * wallet: { privateKey (Uint8Array), publicKey (compressed), address }
 * account: { accountNumber (string|number), sequence (string|number) }
 * messages: [{ typeUrl, value (Uint8Array proto) }]
 * Returns base64 TxRaw ready for broadcast_tx_commit.
 */
export async function signTx({
  wallet,
  network,
  accountNumber,
  sequence,
  messages,
  memo = "",
  timeoutHeight = 0,
  gasLimit = 200000,
  feeAmount = "0",
  feeDenom = "upokd",
  feeGranter = "",
}) {
  assertSigningAllowed(network);
  const body = txBodyBytes(messages, memo, timeoutHeight);
  const authInfo = authInfoBytes(wallet.publicKey, sequence, gasLimit, feeAmount, feeDenom, feeGranter);
  // SDK v0.55 SIGN_MODE_DIRECT sign bytes are the BINARY protobuf SignDoc
  // (txv1beta1.SignDoc.Marshal): body_bytes=1, auth_info_bytes=2,
  // chain_id=3, account_number=4 (omitted when zero, proto3 rules).
  // JSON sign docs do NOT verify against this SDK version.
  const signDocParts = [
    BER.bytesField(1, body),
    BER.bytesField(2, authInfo),
    BER.stringField(3, network.chainId),
  ];
  if (Number(accountNumber) !== 0) signDocParts.push(BER.varintField(4, accountNumber));
  const signDoc = concat(signDocParts);
  const hash = await sha256(signDoc);
  const signature = await signSHA256(wallet.privateKey, hash);
  const txRaw = concat([
    BER.bytesField(1, body),
    BER.bytesField(2, authInfo),
    BER.bytesField(3, signature),
  ]);
  return { txBytesBase64: toBase64(txRaw), signDoc };
}
