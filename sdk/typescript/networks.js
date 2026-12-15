// POKD network configurations. DApps must select a network explicitly and
// must never hardcode testnet endpoints in business logic. Mainnet signing
// stays disabled until the launch gates in MAINNET_READINESS.md close.

export const NETWORKS = {
  local: {
    id: "local",
    label: "Local Devnet",
    chainId: "pokd-localnet-1",
    rpc: "http://127.0.0.1:26657",
    gateway: "http://127.0.0.1:8080",
    bech32Prefix: "pokd",
    testnet: true,
    signingEnabled: true,
  },
  testnet: {
    id: "testnet",
    label: "Public Testnet (pokd-testnet-1)",
    chainId: "pokd-testnet-1",
    rpc: "https://accept-she-supporting-forbes.trycloudflare.com",
    gateway: "https://biology-resolution-venture-orchestra.trycloudflare.com",
    bech32Prefix: "pokd",
    testnet: true,
    signingEnabled: true,
    note: "Single-host beta via Cloudflare quick tunnels; URLs rotate on tunnel restart. See docs/operations/TESTNET_ENDPOINTS.md.",
  },
  mainnet: {
    id: "mainnet",
    label: "Mainnet (not launched)",
    chainId: "pokd-mainnet-1",
    rpc: "",
    gateway: "",
    bech32Prefix: "pokd",
    testnet: false,
    signingEnabled: false,
    note: "Reserved. Signing stays disabled until MAINNET_READINESS gates close.",
  },
};

export function getNetwork(id) {
  const net = NETWORKS[id];
  if (!net) throw new Error(`unknown network: ${id}`);
  return net;
}

export function assertSigningAllowed(network) {
  if (!network.signingEnabled) {
    throw new Error(`signing disabled on ${network.id}: mainnet has not launched (see MAINNET_LAUNCH_CHECKLIST.md)`);
  }
}
