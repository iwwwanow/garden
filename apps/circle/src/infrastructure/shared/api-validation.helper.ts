import { z } from "zod";

const notificationTypeSchema = z.enum([
  "flower_watered",
  "seeds_received",
  "flower_dried",
  "seed_earned",
  "watering_requested",
  "seeds_requested",
]);

export const errorResponseSchema = z.object({
  error: z.string(),
});

export const statusResponseSchema = z.object({
  status: z.string(),
});

export const loginRequestSchema = z.object({
  username: z.string(),
  password: z.string(),
});

export const loginResponseSchema = z.object({
  token: z.string(),
  user: z.object({
    id: z.number().int(),
    username: z.string(),
    first_name: z.string(),
    telegram_id: z.string().optional(),
    fd_balance: z.number().int(),
    created_at: z.string(),
  }),
});

export const registerRequestSchema = z.object({
  username: z.string().min(1),
  password: z.string().min(1),
  first_name: z.string(),
});

export const updateMeRequestSchema = z.object({
  first_name: z.string().min(1),
});

export const plantFlowerRequestSchema = z.object({
  flower_id: z.number().int().positive(),
});

export const updateVisibilityRequestSchema = z.object({
  hidden: z.boolean(),
});

export const shareSeedsRequestSchema = z.object({
  to_user_id: z.number().int().positive(),
  flower_id: z.number().int().positive(),
  quantity: z.number().int().positive(),
});

export const requestSeedsRequestSchema = z.object({
  username: z.string().min(1),
  flower_id: z.number().int().positive(),
});

export const userResponseSchema = z.object({
  id: z.number().int(),
  username: z.string(),
  first_name: z.string(),
  telegram_id: z.string().optional(),
  fd_balance: z.number().int(),
  created_at: z.string(),
});

export const flowerResponseSchema = z.object({
  id: z.number().int(),
  season: z.number().int(),
  image_path: z.string(),
  created_at: z.string(),
});

export const userFlowerResponseSchema = z.object({
  id: z.number().int(),
  user_id: z.number().int(),
  flower_id: z.number().int(),
  day: z.number().int(),
  last_watered_at: z.string().optional(),
  is_dried: z.boolean(),
  dried_at: z.string().optional(),
  is_hidden: z.boolean(),
  created_at: z.string(),
  total_fd: z.number().int(),
});

export const seedResponseSchema = z.object({
  id: z.number().int(),
  user_id: z.number().int(),
  flower_id: z.number().int(),
  quantity: z.number().int(),
});

export const notificationResponseSchema = z.object({
  id: z.number().int(),
  user_id: z.number().int(),
  type: notificationTypeSchema,
  payload: z.record(z.string(), z.unknown()),
  is_read: z.boolean(),
  created_at: z.string(),
});

export const leaderboardEntryResponseSchema = z.object({
  rank: z.number().int(),
  user_id: z.number().int(),
  username: z.string(),
  first_name: z.string(),
  score: z.number().int(),
  fd_balance: z.number().int(),
});

export const meResponseSchema = z.object({
  user: userResponseSchema,
  flowers: z.array(userFlowerResponseSchema),
  seeds: z.array(seedResponseSchema),
});

export const userListSchema = z.array(userResponseSchema);
export const flowerListSchema = z.array(flowerResponseSchema);
export const userFlowerListSchema = z.array(userFlowerResponseSchema);
export const seedListSchema = z.array(seedResponseSchema);
export const notificationListSchema = z.array(notificationResponseSchema);
export const leaderboardEntryListSchema = z.array(leaderboardEntryResponseSchema);
