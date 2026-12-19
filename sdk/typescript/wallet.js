// POKD wallet (non-custodial, client-side only).
//
// Keys never leave the device: generation, signing, and keystore encryption
// all happen locally. Uses WebCrypto (browser + Node >= 19) for randomness,
// SHA-256, PBKDF2 and AES-GCM; secp256k1 and RIPEMD-160 are implemented here
// in pure JS BigInt (WebCrypto has no secp256k1, and RIPEMD-160 is missing
// from WebCrypto entirely).
//
// HD mnemonics are NOT yet supported (see DAPP_CAPABILITY_MATRIX gap G3):
// wallets are created/imported as raw secp256k1 private keys (hex). Export
// the encrypted keystore and back it up; never share the raw key.

const subtle = globalThis.crypto?.subtle;
if (!subtle) throw new Error("WebCrypto subtle unavailable: use a modern browser or Node >= 19");

const hexToBytes = (hex) => {
  const clean = hex.trim().replace(/^0x/i, "");
  if (clean.length % 2 !== 0 || !/^[0-9a-fA-F]*$/.test(clean)) {
    throw new Error("invalid hex string");
  }
  const out = new Uint8Array(clean.length / 2);
  for (let i = 0; i < out.length; i++) out[i] = parseInt(clean.slice(i * 2, i * 2 + 2), 16);
  return out;
};
const bytesToHex = (bytes) => Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");

// ---------- secp256k1 (BigInt affine arithmetic) ----------

const FIELD_P = (1n << 256n) - (1n << 32n) - 977n;
const ORDER_N = BigInt("0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141");
const GX = BigInt("0x79BE667EF9DCBBAC55A06295CE870B07029BFCDB2DCE28D959F2815B16F81798");
const GY = BigInt("0x483ADA7726A3C4655DA4FBFC0E1108A8FD17B448A68554199C47D08FFB10D4B8");

const mod = (a, m = FIELD_P) => {
  const r = a % m;
  return r >= 0n ? r : r + m;
};

function modInv(a, m) {
  let [oldR, r] = [mod(a, m), m];
  let [oldS, s] = [1n, 0n];
  while (r !== 0n) {
    const q = oldR / r;
    [oldR, r] = [r, oldR - q * r];
    [oldS, s] = [s, oldS - q * s];
  }
  return mod(oldS, m);
}

// Point as {x, y} BigInts, or null for infinity.
function pointAdd(p, q) {
  if (p === null) return q;
  if (q === null) return p;
  let lambda;
  if (p.x === q.x && mod(p.y + q.y) === 0n) return null;
  if (p.x === q.x && p.y === q.y) {
    lambda = mod(3n * p.x * p.x * modInv(2n * p.y, FIELD_P));
  } else {
    lambda = mod((q.y - p.y) * modInv(q.x - p.x, FIELD_P));
  }
  const x = mod(lambda * lambda - p.x - q.x);
  const y = mod(lambda * (p.x - x) - p.y);
  return { x, y };
}

function scalarMult(k, point = { x: GX, y: GY }) {
  let result = null;
  let addend = point;
  let n = k;
  while (n > 0n) {
    if (n & 1n) result = pointAdd(result, addend);
    addend = pointAdd(addend, addend);
    n >>= 1n;
  }
  return result;
}

function intTo32Bytes(v) {
  const out = new Uint8Array(32);
  let x = v;
  for (let i = 31; i >= 0; i--) {
    out[i] = Number(x & 0xffn);
    x >>= 8n;
  }
  return out;
}

function bytesToInt(b) {
  let v = 0n;
  for (const byte of b) v = (v << 8n) | BigInt(byte);
  return v;
}

/** Compressed secp256k1 public key (33 bytes) for a 32-byte private key. */
export function privateKeyToPublicKey(priv) {
  const d = bytesToInt(priv);
  if (d === 0n || d >= ORDER_N) throw new Error("invalid secp256k1 private key");
  const p = scalarMult(d);
  const out = new Uint8Array(33);
  out[0] = p.y & 1n ? 0x03 : 0x02;
  out.set(intTo32Bytes(p.x), 1);
  return out;
}

/** Generates a fresh random 32-byte private key. */
export function generatePrivateKey() {
  for (;;) {
    const k = new Uint8Array(32);
    globalThis.crypto.getRandomValues(k);
    const d = bytesToInt(k);
    if (d > 0n && d < ORDER_N) return k;
  }
}

/** ECDSA-SHA256 sign with random k, low-s normalized. Returns 64-byte r||s. */
export async function signSHA256(priv, messageHash32) {
  const d = bytesToInt(priv);
  const z = bytesToInt(messageHash32);
  for (;;) {
    const kb = new Uint8Array(32);
    globalThis.crypto.getRandomValues(kb);
    const k = bytesToInt(kb) % ORDER_N;
    if (k === 0n) continue;
    const rPoint = scalarMult(k);
    const r = mod(rPoint.x, ORDER_N);
    if (r === 0n) continue;
    let s = mod(modInv(k, ORDER_N) * mod(z + r * d, ORDER_N), ORDER_N);
    if (s === 0n) continue;
    if (s > ORDER_N / 2n) s = ORDER_N - s; // low-s (Cosmos canonical)
    const out = new Uint8Array(64);
    out.set(intTo32Bytes(r), 0);
    out.set(intTo32Bytes(s), 32);
    return out;
  }
}

export async function sha256(data) {
  return new Uint8Array(await subtle.digest("SHA-256", data));
}

/** Verifies a 64-byte ECDSA-SHA256 signature under a compressed pubkey. */
export function verifySHA256(pubCompressed, messageHash32, signature64) {
  try {
    if (pubCompressed.length !== 33 || messageHash32.length !== 32 || signature64.length !== 64) return false;
    const q = decodePublicKey(pubCompressed);
    if (!q) return false;
    const r = bytesToInt(signature64.slice(0, 32));
    const s = bytesToInt(signature64.slice(32, 64));
    if (r === 0n || r >= ORDER_N || s === 0n || s >= ORDER_N) return false;
    const z = bytesToInt(messageHash32);
    const w = modInv(s, ORDER_N);
    const point = pointAdd(scalarMult(mod((z * w) % ORDER_N, ORDER_N)), scalarMult(mod(r * w, ORDER_N), q));
    return point !== null && mod(point.x, ORDER_N) === r;
  } catch {
    return false;
  }
}

function decodePublicKey(pub) {
  const prefix = pub[0];
  if (prefix !== 0x02 && prefix !== 0x03) return null;
  const x = bytesToInt(pub.slice(1, 33));
  if (x >= FIELD_P) return null;
  const ySquared = mod(x * x * x + 7n);
  // p % 4 == 3, so sqrt candidate is ySquared^((p+1)/4):
  let y = modPow(ySquared, (FIELD_P + 1n) / 4n, FIELD_P);
  if (mod(y * y) !== ySquared) return null;
  const wantOdd = prefix === 0x03;
  if ((y & 1n) === 1n !== wantOdd) y = FIELD_P - y;
  return { x, y };
}

function modPow(base, exp, m) {
  let result = 1n;
  let b = mod(base, m);
  let e = exp;
  while (e > 0n) {
    if (e & 1n) result = mod(result * b, m);
    b = mod(b * b, m);
    e >>= 1n;
  }
  return result;
}

// ---------- RIPEMD-160 (pure JS, spec implementation) ----------

const RIPEMD_RL = [
  0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
  7, 4, 13, 1, 10, 6, 15, 3, 12, 0, 9, 5, 2, 14, 11, 8,
  3, 10, 14, 4, 9, 15, 8, 1, 2, 7, 0, 6, 13, 11, 5, 12,
  1, 9, 11, 10, 0, 8, 12, 4, 13, 3, 7, 15, 14, 5, 6, 2,
  4, 0, 5, 9, 7, 12, 2, 10, 14, 1, 3, 8, 11, 6, 15, 13,
];
const RIPEMD_RR = [
  5, 14, 7, 0, 9, 2, 11, 4, 13, 6, 15, 8, 1, 10, 3, 12,
  6, 11, 3, 7, 0, 13, 5, 10, 14, 15, 8, 12, 4, 9, 1, 2,
  15, 5, 1, 3, 7, 14, 6, 9, 11, 8, 12, 2, 10, 0, 4, 13,
  8, 6, 4, 1, 3, 11, 15, 0, 5, 12, 2, 13, 9, 7, 10, 14,
  12, 15, 10, 4, 1, 5, 8, 7, 6, 2, 13, 14, 0, 3, 9, 11,
];
const RIPEMD_SL = [
  11, 14, 15, 12, 5, 8, 7, 9, 11, 13, 14, 15, 6, 7, 9, 8,
  7, 6, 8, 13, 11, 9, 7, 15, 7, 12, 15, 9, 11, 7, 13, 12,
  11, 13, 6, 7, 14, 9, 13, 15, 14, 8, 13, 6, 5, 12, 7, 5,
  11, 12, 14, 15, 14, 15, 9, 8, 9, 14, 5, 6, 8, 6, 5, 12,
  9, 15, 5, 11, 6, 8, 13, 12, 5, 12, 13, 14, 11, 8, 5, 6,
];
// Right-line rotation amounts (verified against golang.org/x/crypto/ripemd160).
const RIPEMD_SR = [
  8, 9, 9, 11, 13, 15, 15, 5, 7, 7, 8, 11, 14, 14, 12, 6,
  9, 13, 15, 7, 12, 8, 9, 11, 7, 7, 12, 7, 6, 15, 13, 11,
  9, 7, 15, 11, 8, 6, 6, 14, 12, 13, 5, 14, 13, 13, 7, 5,
  15, 5, 8, 11, 14, 14, 6, 14, 6, 9, 12, 9, 12, 5, 15, 8,
  8, 5, 12, 9, 12, 5, 14, 6, 8, 13, 6, 5, 15, 13, 11, 11,
];
const RIPEMD_KL = [0x00000000, 0x5a827999, 0x6ed9eba1, 0x8f1bbcdc, 0xa953fd4e];
const RIPEMD_KR = [0x50a28be6, 0x5c4dd124, 0x6d703ef3, 0x7a6d76e9, 0x00000000];

function ripemdF(round, x, y, z) {
  switch (round) {
    case 0: return x ^ y ^ z;
    case 1: return (x & y) | (~x & z);
    case 2: return (x | ~y) ^ z;
    case 3: return (x & z) | (y & ~z);
    default: return x ^ (y | ~z);
  }
}

const rol32 = (v, n) => (v << n) | (v >>> (32 - n));

export function ripemd160(message) {
  const bitLen = message.length * 8;
  const paddedLen = (((message.length + 9 + 63) >> 6) << 6);
  const buf = new Uint8Array(paddedLen);
  buf.set(message);
  buf[message.length] = 0x80;
  const dv = new DataView(buf.buffer);
  dv.setUint32(paddedLen - 8, bitLen >>> 0, true);
  dv.setUint32(paddedLen - 4, Math.floor(bitLen / 2 ** 32), true);

  let h0 = 0x67452301, h1 = 0xefcdab89, h2 = 0x98badcfe, h3 = 0x10325476, h4 = 0xc3d2e1f0;
  const words = new Uint32Array(16);
  for (let offset = 0; offset < paddedLen; offset += 64) {
    for (let i = 0; i < 16; i++) words[i] = dv.getUint32(offset + i * 4, true);
    let al = h0, bl = h1, cl = h2, dl = h3, el = h4;
    let ar = h0, br = h1, cr = h2, dr = h3, er = h4;
    for (let j = 0; j < 80; j++) {
      const round = (j / 16) | 0;
      let t = (rol32((al + ripemdF(round, bl, cl, dl) + words[RIPEMD_RL[j]] + RIPEMD_KL[round]) | 0, RIPEMD_SL[j]) + el) | 0;
      al = el; el = dl; dl = rol32(cl, 10); cl = bl; bl = t;
      t = (rol32((ar + ripemdF(4 - round, br, cr, dr) + words[RIPEMD_RR[j]] + RIPEMD_KR[round]) | 0, RIPEMD_SR[j]) + er) | 0;
      ar = er; er = dr; dr = rol32(cr, 10); cr = br; br = t;
    }
    const t = (h1 + cl + dr) | 0;
    h1 = (h2 + dl + er) | 0;
    h2 = (h3 + el + ar) | 0;
    h3 = (h4 + al + br) | 0;
    h4 = (h0 + bl + cr) | 0;
    h0 = t;
  }
  const out = new Uint8Array(20);
  const odv = new DataView(out.buffer);
  [h0, h1, h2, h3, h4].forEach((h, i) => odv.setUint32(i * 4, h >>> 0, true));
  return out;
}

// ---------- bech32 (BIP-173, bech32 encoding) ----------

const BECH32_CHARSET = "qpzry9x8gf2tvdw0s3jn54khce6mua7l";
function bech32Polymod(values) {
  const GEN = [0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3];
  let chk = 1;
  for (const v of values) {
    const top = chk >> 25;
    chk = ((chk & 0x1ffffff) << 5) ^ v;
    for (let i = 0; i < 5; i++) {
      if ((top >> i) & 1) chk ^= GEN[i];
    }
  }
  return chk;
}
function convertBits(data, fromBits, toBits, pad = true) {
  let acc = 0, bits = 0;
  const ret = [];
  const maxv = (1 << toBits) - 1;
  for (const value of data) {
    acc = (acc << fromBits) | value;
    bits += fromBits;
    while (bits >= toBits) {
      bits -= toBits;
      ret.push((acc >> bits) & maxv);
    }
  }
  if (pad) {
    if (bits > 0) ret.push((acc << (toBits - bits)) & maxv);
  } else if (bits >= fromBits || ((acc << (toBits - bits)) & maxv) !== 0) {
    return null;
  }
  return ret;
}
export function bech32Encode(prefix, dataBytes) {
  const data = convertBits(dataBytes, 8, 5, true);
  const values = [...prefix.split("").map((c) => c.charCodeAt(0) >> 5), 0,
    ...prefix.split("").map((c) => c.charCodeAt(0) & 31), ...data];
  const polymod = bech32Polymod([...values, 0, 0, 0, 0, 0, 0]) ^ 1;
  const checksum = [];
  for (let i = 0; i < 6; i++) checksum.push((polymod >> (5 * (5 - i))) & 31);
  return prefix + "1" + [...data, ...checksum].map((d) => BECH32_CHARSET[d]).join("");
}
export function bech32Decode(address) {
  if (typeof address !== "string" || address.length < 8 || address.length > 90) {
    throw new Error("invalid bech32 address length");
  }
  if (address !== address.toLowerCase() && address !== address.toUpperCase()) {
    throw new Error("mixed case in bech32 address");
  }
  const norm = address.toLowerCase();
  const pos = norm.lastIndexOf("1");
  if (pos < 1 || pos + 7 > norm.length) throw new Error("invalid bech32 address");
  const prefix = norm.slice(0, pos);
  const data = norm.slice(pos + 1).split("").map((c) => BECH32_CHARSET.indexOf(c));
  if (data.some((d) => d < 0)) throw new Error("invalid bech32 character");
  const hrpExpand = [
    ...prefix.split("").map((c) => c.charCodeAt(0) >> 5),
    0,
    ...prefix.split("").map((c) => c.charCodeAt(0) & 31),
  ];
  if (bech32Polymod([...hrpExpand, ...data]) !== 1) {
    throw new Error("invalid bech32 checksum");
  }
  const payload = convertBits(data.slice(0, -6), 5, 8, false);
  if (!payload) throw new Error("invalid bech32 padding");
  return { prefix, bytes: Uint8Array.from(payload) };
}

// ---------- address / wallet ----------

export async function privateKeyToAddress(priv, prefix = "pokd") {
  const pub = privateKeyToPublicKey(priv);
  const hash = ripemd160(await sha256(pub));
  return bech32Encode(prefix, hash);
}

export function parsePrivateKeyHex(hex) {
  const bytes = hexToBytes(hex.trim().replace(/^0x/, ""));
  if (bytes.length !== 32) throw new Error("private key must be 32 bytes (64 hex chars)");
  privateKeyToPublicKey(bytes); // validates range
  return bytes;
}

export async function createWallet(prefix = "pokd") {
  const privateKey = generatePrivateKey();
  const address = await privateKeyToAddress(privateKey, prefix);
  return { privateKey, address, publicKey: privateKeyToPublicKey(privateKey) };
}

export async function importWallet(privateKeyHex, prefix = "pokd") {
  const privateKey = parsePrivateKeyHex(privateKeyHex);
  return {
    privateKey,
    address: await privateKeyToAddress(privateKey, prefix),
    publicKey: privateKeyToPublicKey(privateKey),
  };
}

// ---------- encrypted keystore (PBKDF2 + AES-GCM, WebCrypto) ----------

async function deriveKey(password, salt, iterations = 100_000) {
  const base = await subtle.importKey("raw", new TextEncoder().encode(password), "PBKDF2", false, ["deriveKey"]);
  return subtle.deriveKey(
    { name: "PBKDF2", salt, iterations, hash: "SHA-256" },
    base,
    { name: "AES-GCM", length: 256 },
    false,
    ["encrypt", "decrypt"],
  );
}

export async function exportKeystore(wallet, password) {
  const salt = globalThis.crypto.getRandomValues(new Uint8Array(16));
  const iv = globalThis.crypto.getRandomValues(new Uint8Array(12));
  const key = await deriveKey(password, salt);
  const ct = new Uint8Array(await subtle.encrypt({ name: "AES-GCM", iv }, key, wallet.privateKey));
  return JSON.stringify({
    version: 1,
    address: wallet.address,
    crypto: {
      kdf: "PBKDF2-SHA256",
      iterations: 100_000,
      salt: bytesToHex(salt),
      cipher: "AES-GCM",
      iv: bytesToHex(iv),
      ciphertext: bytesToHex(ct),
    },
  });
}

export async function importKeystore(keystoreJson, password, prefix = "pokd") {
  const ks = JSON.parse(keystoreJson);
  if (ks.version !== 1 || ks.crypto?.cipher !== "AES-GCM") throw new Error("unsupported keystore format");
  const key = await deriveKey(password, hexToBytes(ks.crypto.salt), ks.crypto.iterations ?? 100_000);
  const pt = await subtle.decrypt(
    { name: "AES-GCM", iv: hexToBytes(ks.crypto.iv) },
    key,
    hexToBytes(ks.crypto.ciphertext),
  );
  const privateKey = new Uint8Array(pt);
  const address = await privateKeyToAddress(privateKey, prefix);
  if (ks.address && ks.address !== address) throw new Error("keystore address mismatch");
  return { privateKey, address, publicKey: privateKeyToPublicKey(privateKey) };
}
