// Di jendela Wails, window.open tidak membuka browser, jadi pakai runtime Wails.
type Wails = { runtime?: { BrowserOpenURL(url: string): void } };

// Alamat server lokal, diisi dari /api/state.
let base = '';
export const setBase = (url?: string) => { base = url || ''; };
export const fullUrl = (path: string) => new URL(path, base || location.origin).href;

export function openExternal(path: string) {
  const url = fullUrl(path);
  const runtime = (window as unknown as Wails).runtime;
  if (runtime) runtime.BrowserOpenURL(url);
  else window.open(url, '_blank');
}
