import { test } from "node:test";
import assert from "node:assert/strict";
import { createWallet } from "../wallet.js";
import { getNetwork } from "../networks.js";
import { signTx, msgSendValue, msgRegisterPartyValue } from "../tx.js";
import { parseProtoFields } from "../per.js";

test("signTx builds parseable TxRaw with signature", async () => {
  const wallet = await createWallet();
  const network = getNetwork("local");
  const { txBytesBase64, signDoc } = await signTx({
    wallet,
    network,
    accountNumber: 7,
    sequence: 3,
    messages: [{
      typeUrl: "/cosmos.bank.v1.MsgSend",
      value: msgSendValue(wallet.address, wallet.address, 100, "upokd"),
    }],
    memo: "test tx",
  });
  // SignDoc is binary protobuf (SDK v0.55 DirectSignBytes), not JSON:
  // field 3 = chain_id, field 4 = account_number varint.
  const docFields = parseProtoFields(signDoc);
  const dec = (entry) => new TextDecoder().decode(entry.bytes);
  assert.equal(dec(docFields.get(3)[0]), "pokd-localnet-1");
  assert.equal(Number(docFields.get(4)[0].varint), 7);
  assert.ok(docFields.get(1)[0].bytes.length > 0 && docFields.get(2)[0].bytes.length > 0);

  const raw = Buffer.from(txBytesBase64, "base64");
  const fields = parseProtoFields(raw);
  assert.ok(fields.get(1)?.[0]?.bytes?.length > 0, "body_bytes present");
  assert.ok(fields.get(2)?.[0]?.bytes?.length > 0, "auth_info_bytes present");
  assert.equal(fields.get(3)?.[0]?.bytes?.length, 64, "64-byte signature present");
});

test("signTx refuses mainnet signing (not launched)", async () => {
  const wallet = await createWallet();
  await assert.rejects(() =>
    signTx({
      wallet,
      network: getNetwork("mainnet"),
      accountNumber: 0,
      sequence: 0,
      messages: [{ typeUrl: "/cosmos.bank.v1.MsgSend", value: msgSendValue(wallet.address, wallet.address, 1) }],
    }),
  );
});

test("msgRegisterPartyValue encodes did and controllers", () => {
  const v = msgRegisterPartyValue("pokd1abc", "did:pokd:test1", ["pokd1xyz"]);
  const f = parseProtoFields(v);
  const dec = (entry) => new TextDecoder().decode(entry.bytes);
  assert.equal(dec(f.get(1)[0]), "pokd1abc");
  assert.equal(dec(f.get(2)[0]), "did:pokd:test1");
  assert.equal(dec(f.get(3)[0]), "pokd1xyz");
});
