import { describe, expect, spyOn, test } from "bun:test";
import type {
  TelegramDocumentLike, TelegramMiniAppSdkLike, TelegramSignal,
} from "./telegram-miniapp.adapter";
import { TelegramMiniAppAdapter } from "./telegram-miniapp.adapter";

type FakeSignal<T> = {
  signal: TelegramSignal<T>;
  set(value: T): void;
  subCalls(): number;
  listeners(): number;
};

function makeSignal<T>(initial: T, subError?: Error): FakeSignal<T> {
  let value = initial;
  let subCalls = 0;
  const listeners = new Set<() => void>();
  const signal = Object.assign((): T => value, {
    sub(listener: () => void): () => void {
      if (subError) throw subError;
      subCalls += 1;
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
  });
  return {
    signal,
    set(next: T) {
      value = next;
      for (const listener of listeners) listener();
    },
    subCalls: () => subCalls,
    listeners: () => listeners.size,
  };
}

type FakeSdkOptions = {
  isTma?: boolean;
  tmaError?: Error;
  initError?: Error;
  restoreError?: Error;
  raw?: string;
  startParam?: string;
  background?: `#${string}` | undefined;
  backgroundSubError?: Error;
  isDark?: boolean;
  viewportReject?: boolean;
  onClickAvailable?: boolean;
};

function makeFakeSdk(options: FakeSdkOptions = {}) {
  const counts = {
    isTMA: 0,
    init: 0,
    themeMount: 0,
    miniMount: 0,
    ready: 0,
    viewportMount: 0,
    expand: 0,
    restore: 0,
    backMount: 0,
    show: 0,
    hide: 0,
    onClick: 0,
    off: 0,
  };
  const isDark = makeSignal(options.isDark ?? false);
  const backgroundColor = makeSignal<`#${string}` | undefined>(
    "background" in options ? options.background : "#ffffff",
    options.backgroundSubError,
  );
  const raw = makeSignal<string | undefined>(options.raw);
  const startParam = makeSignal<string | undefined>(options.startParam);
  let clickListeners: Array<() => void> = [];

  const safe = <Args extends unknown[], Result>(
    fn: (...args: Args) => Result,
    available = true,
  ) => Object.assign(fn, { isAvailable: () => available });

  const sdk: TelegramMiniAppSdkLike = {
    isTMA() {
      counts.isTMA += 1;
      if (options.tmaError) throw options.tmaError;
      return options.isTma ?? true;
    },
    init() {
      counts.init += 1;
      if (options.initError) throw options.initError;
      return () => {};
    },
    themeParams: {
      mountSync: safe(() => {
        counts.themeMount += 1;
      }),
      isDark: isDark.signal,
      backgroundColor: backgroundColor.signal,
    },
    viewport: {
      mount: safe(() => {
        counts.viewportMount += 1;
        return options.viewportReject
          ? Promise.reject(new Error("viewport timeout"))
          : Promise.resolve();
      }),
      expand: safe(() => {
        counts.expand += 1;
      }),
    },
    miniApp: {
      mountSync: safe(() => {
        counts.miniMount += 1;
      }),
      ready: safe(() => {
        counts.ready += 1;
      }),
    },
    backButton: {
      mount: safe(() => {
        counts.backMount += 1;
      }),
      show: safe(() => {
        counts.show += 1;
      }),
      hide: safe(() => {
        counts.hide += 1;
      }),
      onClick: safe(
        (listener: () => void) => {
          counts.onClick += 1;
          clickListeners.push(listener);
          return () => {
            counts.off += 1;
            clickListeners = clickListeners.filter((item) => item !== listener);
          };
        },
        options.onClickAvailable ?? true,
      ),
    },
    initData: {
      restore() {
        counts.restore += 1;
        if (options.restoreError) throw options.restoreError;
      },
      raw: raw.signal,
      startParam: startParam.signal,
    },
  };

  return {
    sdk,
    counts,
    isDark,
    backgroundColor,
    raw,
    startParam,
    triggerBackClick() {
      for (const listener of [...clickListeners]) listener();
    },
  };
}

function makeDocument(): { document: TelegramDocumentLike; dataset: { mode?: string } } {
  const dataset: { mode?: string } = {};
  return { document: { documentElement: { dataset } }, dataset };
}

function setupAdapter(fake: ReturnType<typeof makeFakeSdk>) {
  const { document, dataset } = makeDocument();
  const adapter = new TelegramMiniAppAdapter({
    sdk: fake.sdk,
    window: {},
    document,
  });
  return { adapter, dataset };
}

describe("TelegramMiniAppAdapter", () => {
  test("no Telegram context is a no-op", () => {
    const fake = makeFakeSdk({ isTma: false });
    const { adapter, dataset } = setupAdapter(fake);
    adapter.initialize();
    adapter.initialize();

    expect(adapter.isTelegram()).toBe(false);
    expect(fake.counts).toEqual({
      isTMA: 1,
      init: 0,
      themeMount: 0,
      miniMount: 0,
      ready: 0,
      viewportMount: 0,
      expand: 0,
      restore: 0,
      backMount: 0,
      show: 0,
      hide: 0,
      onClick: 0,
      off: 0,
    });
    expect(dataset.mode).toBeUndefined();
    expect(adapter.readRawInitData()).toBeNull();
    expect(adapter.readStartParam()).toBeNull();
    adapter.setBackButtonVisible(true);
    adapter.onBackButtonClick(() => {});
    expect(fake.counts.show).toBe(0);
    expect(fake.counts.onClick).toBe(0);
  });

  test("Telegram in-app browser without Mini App context stays a regular site", () => {
    const fake = makeFakeSdk({ isTma: false });
    const { document, dataset } = makeDocument();
    const adapter = new TelegramMiniAppAdapter({
      sdk: fake.sdk,
      window: { Telegram: { WebApp: {} } },
      document,
    });
    adapter.initialize();

    expect(adapter.isTelegram()).toBe(false);
    expect(fake.counts.init).toBe(0);
    expect(fake.counts.restore).toBe(0);
    expect(dataset.mode).toBeUndefined();
  });

  test("missing DOM or failed detection falls back safely", () => {
    const fakeNoDom = makeFakeSdk({ isTma: true });
    const noDom = new TelegramMiniAppAdapter({ sdk: fakeNoDom.sdk });
    noDom.initialize();
    expect(fakeNoDom.counts.isTMA).toBe(0);
    expect(fakeNoDom.counts.init).toBe(0);

    const fakeError = makeFakeSdk({ tmaError: new Error("detect failed") });
    const { adapter, dataset } = setupAdapter(fakeError);
    expect(() => adapter.initialize()).not.toThrow();
    expect(fakeError.counts.init).toBe(0);
    expect(dataset.mode).toBeUndefined();
  });

  test("initialization is idempotent and subscribes once", () => {
    const fake = makeFakeSdk({ raw: "user=1", startParam: "invite" });
    const { adapter } = setupAdapter(fake);
    adapter.initialize();
    adapter.initialize();
    adapter.initialize();

    expect(fake.counts.isTMA).toBe(1);
    expect(fake.counts.init).toBe(1);
    expect(fake.counts.themeMount).toBe(1);
    expect(fake.counts.miniMount).toBe(1);
    expect(fake.counts.ready).toBe(1);
    expect(fake.counts.viewportMount).toBe(1);
    expect(fake.counts.expand).toBe(1);
    expect(fake.counts.restore).toBe(1);
    expect(fake.counts.backMount).toBe(1);
    expect(fake.isDark.subCalls()).toBe(1);
    expect(fake.backgroundColor.subCalls()).toBe(1);
    expect(adapter.isTelegram()).toBe(true);
  });

  test("failed init does not call remaining SDK methods or retry", () => {
    const fake = makeFakeSdk({ initError: new Error("init failed") });
    const { adapter, dataset } = setupAdapter(fake);

    expect(() => adapter.initialize()).not.toThrow();
    adapter.initialize();

    expect(fake.counts.init).toBe(1);
    expect(fake.counts.themeMount).toBe(0);
    expect(fake.counts.miniMount).toBe(0);
    expect(fake.counts.ready).toBe(0);
    expect(fake.counts.viewportMount).toBe(0);
    expect(fake.counts.restore).toBe(0);
    expect(fake.counts.backMount).toBe(0);
    expect(dataset.mode).toBeUndefined();
    expect(adapter.readRawInitData()).toBeNull();
    expect(adapter.readStartParam()).toBeNull();
    adapter.setBackButtonVisible(true);
    expect(fake.counts.show).toBe(0);
  });

  test("theme toggles Kumo data-mode only when background is defined", () => {
    const fake = makeFakeSdk({ background: "#ffffff", isDark: false });
    const { adapter, dataset } = setupAdapter(fake);
    adapter.initialize();
    expect(dataset.mode).toBeUndefined();

    fake.backgroundColor.set("#000000");
    fake.isDark.set(true);
    expect(dataset.mode).toBe("dark");

    fake.isDark.set(false);
    fake.backgroundColor.set("#ffffff");
    expect(dataset.mode).toBeUndefined();

    const emptyFake = makeFakeSdk({ background: undefined, isDark: true });
    const empty = setupAdapter(emptyFake);
    empty.adapter.initialize();
    expect(empty.dataset.mode).toBeUndefined();

    const partialFake = makeFakeSdk({ backgroundSubError: new Error("sub failed") });
    const partial = setupAdapter(partialFake);
    partial.adapter.initialize();
    expect(partial.dataset.mode).toBeUndefined();
    expect(partialFake.isDark.listeners()).toBe(0);
  });

  test("viewport rejection is swallowed and other steps continue", async () => {
    const fake = makeFakeSdk({ viewportReject: true });
    const { adapter } = setupAdapter(fake);
    expect(() => adapter.initialize()).not.toThrow();
    await new Promise((resolve) => setTimeout(resolve, 0));

    expect(fake.counts.viewportMount).toBe(1);
    expect(fake.counts.expand).toBe(1);
    expect(fake.counts.restore).toBe(1);
    expect(fake.counts.backMount).toBe(1);
  });

  test("empty initData and restore errors yield null without breaking setup", () => {
    const emptyFake = makeFakeSdk({ raw: undefined, startParam: undefined });
    const empty = setupAdapter(emptyFake);
    empty.adapter.initialize();
    expect(emptyFake.counts.restore).toBe(1);
    expect(empty.adapter.readRawInitData()).toBeNull();
    expect(empty.adapter.readStartParam()).toBeNull();
    expect(emptyFake.counts.themeMount).toBe(1);

    const brokenFake = makeFakeSdk({ restoreError: new Error("restore failed") });
    const broken = setupAdapter(brokenFake);
    broken.adapter.initialize();
    expect(brokenFake.counts.restore).toBe(1);
    expect(broken.adapter.readRawInitData()).toBeNull();
    expect(broken.adapter.readStartParam()).toBeNull();
    expect(brokenFake.counts.themeMount).toBe(1);
    expect(brokenFake.counts.viewportMount).toBe(1);
  });

  test("reads init data and start param without localStorage or logging", () => {
    const originalStorage = Object.getOwnPropertyDescriptor(globalThis, "localStorage");
    const fakeStorage = {
      setItem() {},
      removeItem() {},
    };
    const setItem = spyOn(fakeStorage, "setItem");
    const removedItem = spyOn(fakeStorage, "removeItem");
    const logSpy = spyOn(console, "log");
    const warnSpy = spyOn(console, "warn");
    const errorSpy = spyOn(console, "error");
    const rawValue = "query_id=1&user=%7B%22id%22%3A1%7D&hash=hash";
    const fake = makeFakeSdk({ raw: rawValue, startParam: "invite" });
    const { adapter } = setupAdapter(fake);

    try {
      Object.defineProperty(globalThis, "localStorage", {
        value: fakeStorage,
        configurable: true,
      });
      adapter.initialize();
      expect(adapter.readRawInitData()).toBe(rawValue);
      expect(adapter.readStartParam()).toBe("invite");
      expect(setItem).not.toHaveBeenCalled();
      expect(removedItem).not.toHaveBeenCalled();
      expect(logSpy).not.toHaveBeenCalled();
      expect(warnSpy).not.toHaveBeenCalled();
      expect(errorSpy).not.toHaveBeenCalled();
    } finally {
      logSpy.mockRestore();
      warnSpy.mockRestore();
      errorSpy.mockRestore();
      if (originalStorage) {
        Object.defineProperty(globalThis, "localStorage", originalStorage);
      } else {
        delete (globalThis as { localStorage?: unknown }).localStorage;
      }
    }
  });

  test("BackButton visibility, click subscription and off work only in Telegram", () => {
    const fake = makeFakeSdk();
    const { adapter } = setupAdapter(fake);
    adapter.setBackButtonVisible(true);
    const beforeInit = adapter.onBackButtonClick(() => {});
    beforeInit();
    expect(fake.counts.show).toBe(0);
    expect(fake.counts.onClick).toBe(0);

    adapter.initialize();
    let clicks = 0;
    adapter.setBackButtonVisible(true);
    adapter.setBackButtonVisible(false);
    const off = adapter.onBackButtonClick(() => {
      clicks += 1;
    });
    expect(fake.counts.show).toBe(1);
    expect(fake.counts.hide).toBe(1);

    fake.triggerBackClick();
    expect(clicks).toBe(1);
    off();
    expect(fake.counts.off).toBe(1);
    fake.triggerBackClick();
    expect(clicks).toBe(1);
  });

  test("unsupported BackButton is a safe no-op", () => {
    const fake = makeFakeSdk({ onClickAvailable: false });
    const { adapter } = setupAdapter(fake);
    adapter.initialize();
    expect(() => adapter.setBackButtonVisible(true)).not.toThrow();
    const off = adapter.onBackButtonClick(() => {});
    expect(() => off()).not.toThrow();
    expect(fake.counts.onClick).toBe(0);
  });
});
