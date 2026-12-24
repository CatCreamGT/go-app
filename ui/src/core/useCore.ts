/* Location: ui/src/core/useCore.ts */
import { setBase } from './open';
import { useCallback, useEffect, useState } from 'react';
import { CONFIG } from './config';
import { t } from './i18n';
import { toast } from '../components/Toasts';
import type { AppData, AppSettings, FeedItem, LiveEvent, Run, Save, Status } from './types';

export async function api<T = unknown>(method: 'GET' | 'POST' | 'PUT', url: string, body?: unknown): Promise<T> {
  const res = await fetch(url, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : {},
    body: body ? JSON.stringify(body) : undefined,
  });
  const json = await res.json();
  if (!res.ok) throw new Error(json.error || 'Permintaan gagal');
  return json as T;
}

export function useCore() {
  const [data, setData] = useState<AppData | null>(null);
  const [status, setStatus] = useState<Status | null>(null);
  const [feed, setFeed] = useState<FeedItem[]>([]);
  const [likes, setLikes] = useState(0);

  const run = useCallback<Run>((task) => {
    return task().catch((e: Error) => toast('error', e.message));
  }, []);

  const save = useCallback<Save>((patch) => run(async () => {
    const settings = await api<AppSettings>('PUT', '/api/settings', patch);
    setData((d) => d && { ...d, settings });
    toast('ok', 'Tersimpan');
  }), [run]);

  useEffect(() => {
    let timer: number | undefined;
    let closed = false;
    let after = 0;
    let license = '';
    let before: string | undefined;
    const announce = (tk: Status['tiktok']) => {
      const now = tk?.state;
      if (before !== undefined && now !== before) {
        if (now === 'live') toast('ok', `${t('TikTok terhubung')}${tk?.username ? ` @${tk.username}` : ''}`);
        else if (now === 'reconnecting' && before === 'live') toast('warn', 'Koneksi terputus, menyambung ulang');
        else if (now === 'error') toast('error', tk?.detail ?? '', 'TikTok gagal terhubung');
        else if (now === 'idle' && before !== 'error') toast('info', 'TikTok diputuskan');
      }
      before = now;
    };
    const poll = async () => {
      try {
        const m = await api<{ status: Status; events: (LiveEvent & { seq: number })[]; last: number; license: unknown }>('GET', `/api/live?after=${after}`);
        if (closed) return;
        after = m.last;
        const next = JSON.stringify(m.license);
        if (license && next !== license) run(async () => setData(await api<AppData>('GET', '/api/state')));
        license = next;
        announce(m.status.tiktok);
        setStatus(m.status);
        if (m.events.length) {
          setLikes((n) => m.events.reduce((sum, ev) => sum + (ev.type === 'like' ? ev.count : 0), n));
          setFeed((f) => [...m.events.map((ev) => ({ ...ev, key: ev.seq })).reverse(), ...f].slice(0, CONFIG.feedLimit));
        }
      } catch { /* dicoba lagi pada putaran berikutnya */ }
      if (!closed) timer = window.setTimeout(poll, 500);
    };
    run(async () => setData(await api<AppData>('GET', '/api/state')));
    poll();
    return () => { closed = true; clearTimeout(timer); };
  }, [run]);

  setBase(data?.url);
  return { data, status, feed, likes, run, save };
}
