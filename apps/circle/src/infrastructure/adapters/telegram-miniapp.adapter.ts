import * as telegramSdk from "@telegram-apps/sdk";
import type { TelegramMiniAppPort } from "circle/application";

export type TelegramSignal<T> = {
  (): T;
  sub(listener: () => void): () => void;
};

export type TelegramSafeFn<Args extends unknown[], Result> = {
  (...args: Args): Result;
  isAvailable(): boolean;
};

export type TelegramMiniAppSdkLike = {
  isTMA(): boolean;
  init(): () => void;
  themeParams: {
    mountSync: TelegramSafeFn<[], void>;
    isDark: TelegramSignal<boolean>;
    backgroundColor: TelegramSignal<`#${string}` | undefined>;
  };
  viewport: {
    mount: TelegramSafeFn<[], Promise<void>>;
    expand: TelegramSafeFn<[], void>;
  };
  miniApp: {
    mountSync: TelegramSafeFn<[], void>;
    ready: TelegramSafeFn<[], void>;
  };
  backButton: {
    mount: TelegramSafeFn<[], void>;
    show: TelegramSafeFn<[], void>;
    hide: TelegramSafeFn<[], void>;
    onClick: TelegramSafeFn<[listener: () => void], () => void>;
  };
  initData: {
    restore(): void;
    raw: TelegramSignal<string | undefined>;
    startParam: TelegramSignal<string | undefined>;
  };
};

export type TelegramDocumentLike = {
  documentElement: {
    dataset: { mode?: string };
  };
};

export type TelegramMiniAppAdapterDeps = {
  sdk?: TelegramMiniAppSdkLike;
  window?: object | null;
  document?: TelegramDocumentLike | null;
};

type AdapterStatus = "idle" | "active" | "failed" | "inactive";

const noop = (): void => {};

export class TelegramMiniAppAdapter implements TelegramMiniAppPort {
  private status: AdapterStatus = "idle";
  private detectedTelegram = false;
  private initDataReady = false;

  constructor(private readonly deps: TelegramMiniAppAdapterDeps = {}) {}

  initialize(): void {
    if (this.status !== "idle") return;
    this.status = "inactive";

    const windowLike = this.resolveWindow();
    const documentLike = this.resolveDocument();
    if (!windowLike || !documentLike) return;

    const sdk = this.resolveSdk();
    let isTelegram = false;
    try {
      isTelegram = sdk.isTMA();
    } catch {
      return;
    }
    if (!isTelegram) return;
    this.detectedTelegram = true;

    try {
      sdk.init();
    } catch {
      this.status = "failed";
      return;
    }
    this.status = "active";

    this.initializeTheme(sdk, documentLike);
    this.initializeMiniApp(sdk);
    this.initializeViewport(sdk);
    this.initializeInitData(sdk);
    this.initializeBackButton(sdk);
  }

  isTelegram(): boolean {
    return this.detectedTelegram;
  }

  readStartParam(): string | null {
    if (this.status !== "active" || !this.initDataReady) return null;
    try {
      const value = this.resolveSdk().initData.startParam();
      return typeof value === "string" && value.length > 0 ? value : null;
    } catch {
      return null;
    }
  }

  readRawInitData(): string | null {
    if (this.status !== "active" || !this.initDataReady) return null;
    try {
      const value = this.resolveSdk().initData.raw();
      return typeof value === "string" && value.length > 0 ? value : null;
    } catch {
      return null;
    }
  }

  setBackButtonVisible(visible: boolean): void {
    if (this.status !== "active") return;
    const sdk = this.resolveSdk();
    try {
      const action = visible ? sdk.backButton.show : sdk.backButton.hide;
      if (action.isAvailable()) action();
    } catch {
      // BackButton unavailable in this Telegram client.
    }
  }

  onBackButtonClick(listener: () => void): () => void {
    if (this.status !== "active") return noop;
    const sdk = this.resolveSdk();
    try {
      if (!sdk.backButton.onClick.isAvailable()) return noop;
      const off = sdk.backButton.onClick(listener);
      return typeof off === "function" ? off : noop;
    } catch {
      return noop;
    }
  }

  private resolveSdk(): TelegramMiniAppSdkLike {
    return this.deps.sdk ?? telegramSdk;
  }

  private resolveWindow(): object | null {
    if (this.deps.window !== undefined) return this.deps.window;
    return typeof window === "undefined" ? null : window;
  }

  private resolveDocument(): TelegramDocumentLike | null {
    if (this.deps.document !== undefined) return this.deps.document;
    return typeof document === "undefined" ? null : document;
  }

  private initializeTheme(sdk: TelegramMiniAppSdkLike, documentLike: TelegramDocumentLike): void {
    let unsubscribeDark: (() => void) | undefined;
    let unsubscribeBackground: (() => void) | undefined;
    try {
      if (sdk.themeParams.mountSync.isAvailable()) sdk.themeParams.mountSync();
      const applyTheme = (): void => {
        try {
          const background = sdk.themeParams.backgroundColor();
          const dark = typeof background === "string" && background.length > 0 && sdk.themeParams.isDark();
          if (dark) {
            documentLike.documentElement.dataset.mode = "dark";
          } else {
            delete documentLike.documentElement.dataset.mode;
          }
        } catch {
          delete documentLike.documentElement.dataset.mode;
        }
      };
      applyTheme();
      unsubscribeDark = sdk.themeParams.isDark.sub(applyTheme);
      unsubscribeBackground = sdk.themeParams.backgroundColor.sub(applyTheme);
    } catch {
      unsubscribeDark?.();
      unsubscribeBackground?.();
      delete documentLike.documentElement.dataset.mode;
    }
  }

  private initializeMiniApp(sdk: TelegramMiniAppSdkLike): void {
    try {
      if (sdk.miniApp.mountSync.isAvailable()) sdk.miniApp.mountSync();
      if (sdk.miniApp.ready.isAvailable()) sdk.miniApp.ready();
    } catch {
      // Mini App activation is best-effort.
    }
  }

  private initializeViewport(sdk: TelegramMiniAppSdkLike): void {
    try {
      if (sdk.viewport.mount.isAvailable()) {
        void sdk.viewport.mount().catch(() => {});
      }
      if (sdk.viewport.expand.isAvailable()) sdk.viewport.expand();
    } catch {
      // Viewport mounting is best-effort.
    }
  }

  private initializeInitData(sdk: TelegramMiniAppSdkLike): void {
    try {
      sdk.initData.restore();
      this.initDataReady = true;
    } catch {
      this.initDataReady = false;
    }
  }

  private initializeBackButton(sdk: TelegramMiniAppSdkLike): void {
    try {
      if (sdk.backButton.mount.isAvailable()) sdk.backButton.mount();
    } catch {
      // BackButton is unavailable in older Telegram clients.
    }
  }
}
