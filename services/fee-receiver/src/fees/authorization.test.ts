import { expect, test } from "bun:test";
import { privateKeyToAccount } from "viem/accounts";
import type { Address, Hex } from "viem";
import { signFeeAuthorization } from "./authorization";

test("fee authorization is signed through the configured Clef account", async () => {
  const account = privateKeyToAccount(`0x${"11".repeat(32)}`);
  process.env.PRODUCTION = "test";
  process.env.NETWORK = "local";
  process.env.LOCAL_RPC_URL = "http://127.0.0.1:8545";
  process.env.CLEF_ENDPOINT = "http://127.0.0.1:8550";
  process.env.CLEF_FEE_SIGNER = account.address;

  const originalFetch = globalThis.fetch;
  let called = false;
  globalThis.fetch = (async (url, options) => {
    expect(url).toBe("http://127.0.0.1:8550");
    const request = JSON.parse(String(options?.body)) as {
      method: string;
      params: [string, Address, Hex];
    };
    expect(request.method).toBe("account_signData");
    expect(request.params[0]).toBe("data/plain");
    expect(request.params[1]).toBe(account.address);
    called = true;
    const signature = await account.signMessage({
      message: { raw: request.params[2] },
    });
    return Response.json({ jsonrpc: "2.0", id: 1, result: signature });
  }) as typeof fetch;

  try {
    const signature = await signFeeAuthorization(
      "0x1111111111111111111111111111111111111111",
      1n,
      ["0x2222222222222222222222222222222222222222"],
      "single",
    );
    expect(called).toBe(true);
    expect(signature).toMatch(/^0x[0-9a-fA-F]{130}$/);
  } finally {
    globalThis.fetch = originalFetch;
  }
});
