export type TelegramMiniAppPort = {
  initialize(): void;
  isTelegram(): boolean;
  readStartParam(): string | null;
  readRawInitData(): string | null;
  setBackButtonVisible(visible: boolean): void;
  onBackButtonClick(listener: () => void): () => void;
};
