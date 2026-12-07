import {
  encodeAbiParameters,
  keccak256,
  recoverMessageAddress,
  type Address,
  type Hex,
} from "viem";
import { chainId, config } from "../config/config";
import type { InvoiceKind, ProcessorKind } from "../types";

export const getProcessorAddress = (processor: ProcessorKind): Address =>
  processor === "simple"
    ? config().simpleProcessor
    : config().intermediatedProcessor;

export const signFeeAuthorization = async (
  processorAddress: Address,
  invoiceId: bigint,
  feeReceivers: Address[],
  kind: InvoiceKind,
): Promise<Hex> => {
  const chain = BigInt(chainId());

  const digest =
    kind === "meta"
      ? keccak256(
          encodeAbiParameters(
            [
              { type: "address" },
              { type: "uint256" },
              { type: "uint216" },
              { type: "address[]" },
            ],
            [processorAddress, chain, invoiceId, feeReceivers],
          ),
        )
      : keccak256(
          encodeAbiParameters(
            [
              { type: "address" },
              { type: "uint256" },
              { type: "uint216" },
              { type: "address" },
            ],
            [processorAddress, chain, invoiceId, feeReceivers[0] as Address],
          ),
        );

  const { clefEndpoint, feeSigner } = config();
  if (!feeSigner) throw new Error("Clef fee signer address is not configured");

  const response = await fetch(clefEndpoint, {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({
      jsonrpc: "2.0",
      id: 1,
      method: "account_signData",
      params: ["data/plain", feeSigner, digest],
    }),
  });
  if (!response.ok) throw new Error(`Clef signing failed: HTTP ${response.status}`);
  const signed = (await response.json()) as {
    result?: Hex;
    error?: { message?: string };
  };
  if (signed.error) throw new Error(`Clef signing failed: ${signed.error.message ?? "unknown error"}`);
  if (!signed.result || !/^0x[0-9a-fA-F]{130}$/.test(signed.result)) {
    throw new Error("Clef returned an invalid fee signature");
  }
  const recovered = await recoverMessageAddress({
    message: { raw: digest },
    signature: signed.result,
  });
  if (recovered.toLowerCase() !== feeSigner.toLowerCase()) {
    throw new Error("Clef fee signature does not match the configured account");
  }
  return signed.result;
};
