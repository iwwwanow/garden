import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from "react";
import type { ReactNode } from "react";
import type { WorldSocketError, WorldSocketStatus, WorldSnapshot } from "circle/application";
import { useServices, useSession } from "./session.context";

export type WorldContextValue = {
  snapshot: WorldSnapshot | null;
  status: WorldSocketStatus;
  error: WorldSocketError | null;
  retry(): void;
  clearError(): void;
  sendWater(userFlowerId: number): Promise<void>;
};

const WorldContext = createContext<WorldContextValue | null>(null);

export function WorldProvider({ children }: { children: ReactNode }) {
  const services = useServices();
  const { token } = useSession();
  const [snapshot, setSnapshot] = useState<WorldSnapshot | null>(null);
  const [status, setStatus] = useState<WorldSocketStatus>("disabled");
  const [error, setError] = useState<WorldSocketError | null>(null);
  const waitersRef = useRef<Set<() => void>>(new Set());

  const notifyWaiters = useCallback(() => {
    for (const waiter of [...waitersRef.current]) waiter();
  }, []);

  useEffect(() => {
    return services.worldSocket.subscribe((event) => {
      if (event.type === "snapshot") {
        setSnapshot(event.snapshot);
        setError(null);
        notifyWaiters();
      } else if (event.type === "status") {
        setStatus(event.status);
      } else {
        setError(event.error);
        notifyWaiters();
      }
    });
  }, [notifyWaiters, services]);

  useEffect(() => {
    setSnapshot(null);
    setError(null);
    if (token) {
      setStatus("connecting");
      services.worldSocket.connect(token);
    } else {
      services.worldSocket.disconnect();
      setStatus("disabled");
    }
    return () => {
      services.worldSocket.disconnect();
    };
  }, [services, token]);

  const retry = useCallback(() => {
    if (!token) return;
    setError(null);
    setStatus("connecting");
    services.worldSocket.connect(token);
  }, [services, token]);

  const clearError = useCallback(() => setError(null), []);

  const sendWater = useCallback(async (userFlowerId: number) => {
    services.worldSocket.sendWater(userFlowerId);
    await new Promise<void>((resolve) => {
      let timer: ReturnType<typeof setTimeout> | undefined;
      const done = () => {
        if (timer) clearTimeout(timer);
        waitersRef.current.delete(done);
        resolve();
      };
      timer = setTimeout(done, 5000);
      waitersRef.current.add(done);
    });
  }, [services]);

  const value = useMemo<WorldContextValue>(
    () => ({ snapshot, status, error, retry, clearError, sendWater }),
    [snapshot, status, error, retry, clearError, sendWater],
  );

  return <WorldContext.Provider value={value}>{children}</WorldContext.Provider>;
}

export function useWorld(): WorldContextValue {
  const value = useContext(WorldContext);
  if (!value) throw new Error("WorldProvider is missing");
  return value;
}
