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

// Di jendela aplikasi, game tampil di atas UI. iframe dimuat dari server lokal,
// jadi WebSocket game tetap jalan.
export function playGame(path: string) {
  if (!(window as unknown as Wails).runtime) return openExternal(path);
  const box = document.createElement('div');
  box.style.cssText = 'position:fixed;inset:0;z-index:9999;display:flex;flex-direction:column;background:#000';
  const back = document.createElement('button');
  back.type = 'button';
  back.className = 'btn';
  back.textContent = '← Kembali';
  back.style.cssText = 'align-self:flex-start;margin:8px';
  back.onclick = () => box.remove();
  const frame = document.createElement('iframe');
  frame.src = fullUrl(path);
  frame.allow = 'autoplay; fullscreen';
  frame.style.cssText = 'flex:1;border:0;width:100%';
  box.append(back, frame);
  document.body.append(box);
}
