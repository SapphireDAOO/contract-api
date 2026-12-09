import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { isAddress, zeroAddress, type Address, type Chain } from "viem";
import { baseSepolia, hardhat, mainnet } from "viem/chains";
import { z } from "zod";
import { expandEnv, loadRootEnv } from "./env";

const required = { error: "is required" };

const address = z
  .string(required)
  .refine((value) => isAddress(value), "is not a valid address")
  .transform((value) => value as Address);

const requiredAddress = address.refine(
  (value) => value.toLowerCase() !== zeroAddress,
  "cannot be the zero address",
);

// Empty, a bare YAML key (null) or the zero address: not deployed here.
const optionalAddress = z
  .union([z.literal(""), address])
  .nullish()
  .transform((value) =>
    !value || value.toLowerCase() === zeroAddress ? undefined : value,
  );

const NetworkSection = z.object({
  clef: z
    .object({
      endpoint: z.string().default(""),
      feeSigner: z.string().default(""),
    })
    .default({ endpoint: "", feeSigner: "" }),
  rpc: z.object(
    {
      http: z.string(required).min(1, required),
      origin: z.string().default(""),
    },
    required,
  ),
  contracts: z.object(
    {
      paymentProcessor: requiredAddress,
      simplePaymentProcessor: requiredAddress,
      sweeper: optionalAddress,
      wrappedNative: optionalAddress,
    },
    required,
  ),
});

// Other networks may use variables this environment does not set, so only the
// selected one is validated.
const ConfigFile = z.object({
  network: z.string().nullish(),
  networks: z.record(z.string(), z.unknown()).nullish(),
});

export type FeeReceiverConfig = {
  network: string;
  chain: Chain;
  rpcUrl: string;
  rpcOrigin?: string;
  clefEndpoint: string;
  feeSigner?: Address;
  /** `contracts.paymentProcessor` — the intermediated processor. */
  intermediatedProcessor: Address;
  simpleProcessor: Address;
  sweeper?: Address;
  wrappedNative?: Address;
};

const CHAINS: Record<string, Chain> = {
  local: hardhat,
  testnet: baseSepolia,
  mainnet,
};

const DEFAULT_CONFIG_PATH = resolve(import.meta.dir, "../../../../config.yaml");

const describe = (prefix: string, error: z.ZodError): string =>
  error.issues
    .map((issue) => `${[prefix, ...issue.path].join(".")} ${issue.message}`)
    .join("; ");

const parseConfig = (raw: unknown, path: string): FeeReceiverConfig => {
  const file = ConfigFile.safeParse(raw);
  if (!file.success) {
    throw new Error(`config ${path}: ${z.prettifyError(file.error)}`);
  }

  const name = process.env.NETWORK || file.data.network;
  if (!name) {
    throw new Error(
      `config ${path}: no network selected: set the network key or NETWORK`,
    );
  }

  const networks = file.data.networks ?? {};
  if (networks[name] == null) {
    const available = Object.keys(networks).sort().join(", ");
    throw new Error(
      `config ${path}: network "${name}" is not defined (available: ${available})`,
    );
  }

  const chain = CHAINS[name];
  if (!chain) {
    throw new Error(
      `config ${path}: network "${name}" has no chain mapping in this service`,
    );
  }

  const section = NetworkSection.safeParse(networks[name]);
  if (!section.success) {
    throw new Error(
      `config ${path}: ${describe(`networks.${name}`, section.error)}`,
    );
  }

  const { rpc, contracts, clef } = section.data;
  if (clef.feeSigner && !isAddress(clef.feeSigner)) {
    throw new Error(`config ${path}: networks.${name}.clef.feeSigner is not a valid address`);
  }
  return {
    network: name,
    chain,
    rpcUrl: rpc.http,
    rpcOrigin: rpc.origin.replace(/\/$/, "") || undefined,
    clefEndpoint: clef.endpoint || "http://host.docker.internal:8550",
    feeSigner: clef.feeSigner && clef.feeSigner.toLowerCase() !== zeroAddress
      ? (clef.feeSigner as Address)
      : undefined,
    intermediatedProcessor: contracts.paymentProcessor,
    simpleProcessor: contracts.simplePaymentProcessor,
    sweeper: contracts.sweeper,
    wrappedNative: contracts.wrappedNative,
  };
};

export const loadConfig = (
  path: string = process.env.CONFIG_PATH ?? DEFAULT_CONFIG_PATH,
): FeeReceiverConfig => {
  loadRootEnv();
  return parseConfig(
    Bun.YAML.parse(expandEnv(readFileSync(path, "utf8"))),
    path,
  );
};

let cached: FeeReceiverConfig | undefined;

export const config = (): FeeReceiverConfig => (cached ??= loadConfig());

export const chainId = (): number => config().chain.id;
