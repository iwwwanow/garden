export type UserFlower = {
  id: number;
  user_id: number;
  flower_id: number;
  day: number;
  last_watered_at?: string;
  is_dried: boolean;
  dried_at?: string;
  is_hidden: boolean;
  created_at: string;
  total_fd: number;
};
