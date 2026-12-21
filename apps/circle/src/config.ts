export type AppConfig = {
  appVersion: string;
  isDev: boolean;
};

export type AppEnv = {
  APP_VERSION?: string;
  DEV?: boolean;
};

export const loadConfig = (env: AppEnv = import.meta.env as AppEnv): AppConfig => ({
  appVersion: env.APP_VERSION || "dev",
  isDev: env.DEV === true,
});
