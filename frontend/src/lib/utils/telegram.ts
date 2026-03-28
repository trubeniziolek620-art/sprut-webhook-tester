export function getTelegram() {
  return window.Telegram?.WebApp;
}

export function getTelegramUser() {
  return getTelegram()?.initDataUnsafe?.user;
}

export function hapticFeedback(type: 'light' | 'medium' | 'heavy' = 'light') {
  getTelegram()?.HapticFeedback?.impactOccurred(type);
}

export function showAlert(message: string) {
  getTelegram()?.showAlert(message);
}

export function closeApp() {
  getTelegram()?.close();
}
