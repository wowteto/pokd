import { test } from "node:test";
import assert from "node:assert/strict";
import { createWallet } from "../wallet.js";
import { getNetwork } from "../networks.js";
import { signTx, msgSendValue, msgRegisterPartyValue, msgBindPaymentAddressValue, msgRotateAuthorityValue } from "../tx.js";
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

test("signTx builds parseable TxRaw for mainnet", async () => {
  const wallet = await createWallet();
  const { txBytesBase64, signDoc } = await signTx({
    wallet,
    network: getNetwork("mainnet"),
    accountNumber: 1,
    sequence: 0,
    messages: [{ typeUrl: "/cosmos.bank.v1beta1.MsgSend", value: msgSendValue(wallet.address, wallet.address, 1) }],
  });
  const dec = (entry) => new TextDecoder().decode(entry.bytes);
  const docFields = parseProtoFields(signDoc);
  assert.equal(dec(docFields.get(3)[0]), "pokd-mainnet-1");
  const fields = parseProtoFields(Buffer.from(txBytesBase64, "base64"));
  assert.equal(fields.get(3)?.[0]?.bytes?.length, 64, "64-byte signature present");
});

test("msgRegisterPartyValue encodes did and controllers", () => {
  const v = msgRegisterPartyValue("pokd1abc", "did:pokd:test1", ["pokd1xyz"]);
  const f = parseProtoFields(v);
  const dec = (entry) => new TextDecoder().decode(entry.bytes);
  assert.equal(dec(f.get(1)[0]), "pokd1abc");
  assert.equal(dec(f.get(2)[0]), "did:pokd:test1");
  assert.equal(dec(f.get(3)[0]), "pokd1xyz");
});

test("signTx encodes feeAmount and feeGranter + mainnet msg builders", async () => {
  const wallet = await createWallet();
  const network = getNetwork("local");
  const { signDoc } = await signTx({
    wallet,
    network,
    accountNumber: 1,
    sequence: 2,
    feeAmount: "500",
    feeDenom: "upokd",
    feeGranter: wallet.address,
    messages: [
      {
        typeUrl: "/pokd.identity.v1.MsgBindPaymentAddress",
        value: msgBindPaymentAddressValue(wallet.address, "did:pokd:u1", "mock-bank", wallet.address),
      },
      {
        typeUrl: "/pokd.authority.v1.MsgRotateAuthority",
        value: msgRotateAuthorityValue(wallet.address, wallet.address, wallet.address),
      },
    ],
  });
  const docFields = parseProtoFields(signDoc);
  const authFields = parseProtoFields(docFields.get(2)[0].bytes);
  const feeFields = parseProtoFields(authFields.get(2)[0].bytes);
  const coinFields = parseProtoFields(feeFields.get(1)[0].bytes);
  const dec = (entry) => new TextDecoder().decode(entry.bytes);
  assert.equal(dec(coinFields.get(1)[0]), "upokd");
  assert.equal(dec(coinFields.get(2)[0]), "500");
  assert.equal(dec(feeFields.get(4)[0]), wallet.address);
});
