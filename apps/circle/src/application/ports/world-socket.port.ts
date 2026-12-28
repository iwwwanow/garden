export type WorldFlowerState = "unwatered" | "watered" | "dead";

export type WorldFlower = {
  user_flower_id: number;
  flower_id: number;
  image_path: string;
  day: number;
  state: WorldFlowerState;
  is_dried: boolean;
  dried_at: string | null;
  last_watered_at: string | null;
  total_fd: number;
  position_x: number;
  position_z: number;
};

export type WorldSnapshot = {
  revision: number;
  owner: string;
  flowers: WorldFlower[];
};

export type WorldErrorCode =
  | "invalid_message"
  | "invalid_flower_id"
  | "not_found"
  | "flower_dried"
  | "already_watered"
  | "unauthorized"
  | "auth_timeout"
  | "internal";

export type WorldSocketError = {
  code: WorldErrorCode | "connection_error";
  message: string;
  authFailed: boolean;
};

export type WorldSocketStatus = "disabled" | "connecting" | "ready" | "error" | "closed";

export type WorldSocketEvent =
  | { type: "status"; status: WorldSocketStatus }
  | { type: "snapshot"; snapshot: WorldSnapshot }
  | { type: "error"; error: WorldSocketError };

export type WorldSocketListener = (event: WorldSocketEvent) => void;

export type WorldSocketPort = {
  connect(token: string): void;
  disconnect(): void;
  sendWater(userFlowerId: number): void;
  subscribe(listener: WorldSocketListener): () => void;
};
