import { timingSafeEqual } from "node:crypto";
import type grpc from "@grpc/grpc-js";

let expected: Buffer | undefined;

export const requireServiceToken = (): void => {
  const token = process.env.FEE_RECEIVER_TOKEN;
  if (!token) throw new Error("Missing FEE_RECEIVER_TOKEN");
  expected = Buffer.from(`Bearer ${token}`);
};

export const isAuthorized = (metadata: grpc.Metadata): boolean => {
  if (!expected) return false;
  const [value] = metadata.get("authorization");
  if (typeof value !== "string") return false;
  const given = Buffer.from(value);
  return given.length === expected.length && timingSafeEqual(given, expected);
};
