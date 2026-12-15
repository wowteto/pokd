// Static server for the POKD Wallet/Explorer MVP. Serves the repo root so
// ES module imports from ../../sdk/typescript resolve in the browser.
// Usage: node apps/wallet-explorer/serve.mjs [port]   (default 5173)
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { extname, join, normalize } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(fileURLToPath(new URL(".", import.meta.url)), "..", "..");
const port = Number(process.argv[2] || 5173);
const MIME = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".mjs": "text/javascript; charset=utf-8",
  ".json": "application/json",
  ".png": "image/png",
  ".css": "text/css",
};

const server = createServer(async (req, res) => {
  try {
    let path = decodeURIComponent(new URL(req.url, "http://x").pathname);
    if (path === "/") path = "/apps/wallet-explorer/index.html";
    if (path.endsWith("/")) path += "index.html";
    const filePath = normalize(join(root, path));
    if (!filePath.startsWith(root)) throw new Error("forbidden");
    const data = await readFile(filePath);
    res.writeHead(200, { "Content-Type": MIME[extname(filePath)] || "application/octet-stream", "Cache-Control": "no-store" });
    res.end(data);
  } catch {
    res.writeHead(404, { "Content-Type": "text/plain" });
    res.end("not found");
  }
});
server.listen(port, () => console.log(`POKD Wallet/Explorer at http://localhost:${port}/apps/wallet-explorer/`));
