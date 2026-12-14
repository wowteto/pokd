import { test } from "node:test";
import assert from "node:assert/strict";
import { PokdClient } from "../index.js";

test("status and validators parse RPC responses", async () => {
  const calls = [];
  globalThis.fetch = async (url, init) => {
    const body = JSON.parse(init.body);
    calls.push(body.method);
    if (body.method === "status") {
      return {
        ok: true,
        json: async () => ({
          jsonrpc: "2.0",
          id: 1,
          result: {
            node_info: { network: "pokd-localnet-1" },
            sync_info: { latest_block_height: "7", catching_up: false },
            validator_info: { address: "ABC" },
          },
        }),
      };
    }
    return {
      ok: true,
      json: async () => ({
        jsonrpc: "2.0",
        id: 1,
        result: { validators: [{ address: "V1", voting_power: "1" }] },
      }),
    };
  };

  const client = new PokdClient("http://localhost:26657/");
  const status = await client.status();
  assert.equal(status.node_info.network, "pokd-localnet-1");
  assert.equal(status.sync_info.latest_block_height, "7");

  const { validators } = await client.validators();
  assert.equal(validators.length, 1);
  assert.deepEqual(calls, ["status", "validators"]);
});

test("rpc errors surface as thrown errors", async () => {
  globalThis.fetch = async () => ({
    ok: true,
    json: async () => ({ jsonrpc: "2.0", id: 1, error: { code: -1, message: "boom" } }),
  });
  const client = new PokdClient("http://localhost:26657");
  await assert.rejects(() => client.status(), /boom/);
});
