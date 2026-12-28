import { z } from "zod";

export const worldFlowerStateSchema = z.enum(["unwatered", "watered", "dead"]);

export const worldFlowerSchema = z.object({
  user_flower_id: z.number().int().min(1),
  flower_id: z.number().int().min(1),
  image_path: z.string(),
  day: z.number().int().min(1),
  state: worldFlowerStateSchema,
  is_dried: z.boolean(),
  dried_at: z.string().nullable(),
  last_watered_at: z.string().nullable(),
  total_fd: z.number().int().min(0),
  position_x: z.number(),
  position_z: z.number(),
});

export const worldAuthMessageSchema = z.object({
  type: z.literal("auth"),
  token: z.string(),
});

export const worldWaterMessageSchema = z.object({
  type: z.literal("water"),
  user_flower_id: z.number().int().min(1),
});

export const worldSnapshotMessageSchema = z.object({
  type: z.literal("snapshot"),
  revision: z.number().int().min(0),
  owner: z.string(),
  flowers: z.array(worldFlowerSchema),
});

export const worldErrorCodeSchema = z.enum([
  "invalid_message",
  "invalid_flower_id",
  "not_found",
  "flower_dried",
  "already_watered",
  "unauthorized",
  "auth_timeout",
  "internal",
]);

export const worldErrorMessageSchema = z.object({
  type: z.literal("error"),
  code: worldErrorCodeSchema,
  message: z.string(),
});

export const worldServerMessageSchema = z.discriminatedUnion("type", [
  worldSnapshotMessageSchema,
  worldErrorMessageSchema,
]);

export type WorldServerMessage = z.infer<typeof worldServerMessageSchema>;
