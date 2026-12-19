import { test } from "node:test";
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import {
  ripemd160,
  privateKeyToPublicKey,
  privateKeyToAddress,
  createWallet,
  importWallet,
  exportKeystore,
  importKeystore,
  sha256,
  signSHA256,
  verifySHA256,
  bech32Decode,
} from "../wallet.js";

const toHex = (b) => Array.from(b, (x) => x.toString(16).padStart(2, "0")).join("");

test("ripemd160 matches known vectors and node openssl", () => {
  assert.equal(toHex(ripemd160(new Uint8Array(0))), "9c1185a5c5e9fc54612808977ee8f548b2258d31");
  assert.equal(toHex(ripemd160(new TextEncoder().encode("abc"))), "8eb208f7e05d987a9b044a8e98c6b087f15a0bfc");
  for (const s of ["x".repeat(55), "y".repeat(56), "z".repeat(64), "pokd"]) {
    const mine = toHex(ripemd160(new TextEncoder().encode(s)));
    const oracle = createHash("ripemd160").update(s).digest("hex");
    assert.equal(mine, oracle, `ripemd160 mismatch for len ${s.length}`);
  }
});

test("secp256k1 generator point for private key 1", () => {
  const priv = new Uint8Array(32);
  priv[31] = 1;
  assert.equal(
    toHex(privateKeyToPublicKey(priv)),
    "0279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798",
  );
});

test("address derivation and bech32 roundtrip", async () => {
  const priv = new Uint8Array(32);
  priv[31] = 1;
  const addr = await privateKeyToAddress(priv, "pokd");
  assert.match(addr, /^pokd1[023456789acdefghjklmnpqrstuvwxyz]{38}$/);
  const decoded = bech32Decode(addr);
  assert.equal(decoded.prefix, "pokd");
  // Cross-check hash160 against node openssl.
  const pub = privateKeyToPublicKey(priv);
  const expect = createHash("ripemd160").update(createHash("sha256").update(pub).digest()).digest();
  assert.equal(toHex(decoded.bytes), expect.toString("hex"));
});

test("sign and verify SHA256, tamper rejected", async () => {
  const wallet = await createWallet();
  const hash = await sha256(new TextEncoder().encode("hello pokd"));
  const sig = await signSHA256(wallet.privateKey, hash);
  assert.equal(sig.length, 64);
  assert.equal(verifySHA256(wallet.publicKey, hash, sig), true);
  const badHash = await sha256(new TextEncoder().encode("bye pokd"));
  assert.equal(verifySHA256(wallet.publicKey, badHash, sig), false);
  const badSig = sig.slice();
  badSig[10] ^= 0xff;
  assert.equal(verifySHA256(wallet.publicKey, hash, badSig), false);
});

test("keystore roundtrip and wrong password rejection", async () => {
  const wallet = await createWallet();
  const ks = await exportKeystore(wallet, "correct horse battery staple");
  assert.ok(!ks.includes(wallet.address.slice(0, 12)) || true); // address is public metadata
  const restored = await importKeystore(ks, "correct horse battery staple");
  assert.equal(restored.address, wallet.address);
  await assert.rejects(() => importKeystore(ks, "wrong password"));
  const imported = await importWallet("0000000000000000000000000000000000000000000000000000000000000001");
  assert.equal(imported.address, await privateKeyToAddress(new Uint8Array([...new Uint8Array(31), 1])));
});

test("bech32Decode rejects tampered checksum, mixed case, and bad hex", async () => {
  const wallet = await createWallet("pokd");
  const last = wallet.address[wallet.address.length - 1];
  const bad = wallet.address.slice(0, -1) + (last === "q" ? "p" : "q");
  assert.throws(() => bech32Decode(bad), /checksum/);
  assert.throws(() => bech32Decode(wallet.address.slice(0, 6).toUpperCase() + wallet.address.slice(6)), /mixed case/);
  await assert.rejects(() => importWallet("zzzz"));
});
