(cfg) => {
  const t = cfg.theme;
  const tx = cfg.text;
  const icon = (id) => `<i class="rl-icon" style="-webkit-mask-image:url(${cfg.icons[id]})"></i>`;

  const style = document.createElement('style');
  style.textContent = `
  .rl-btn{position:fixed;z-index:2147483647;left:14px;top:12px;width:44px;height:44px;box-sizing:border-box;border:1px solid rgba(255,255,255,.1);border-radius:50%;background:rgba(18,18,21,.7);display:flex;align-items:center;justify-content:center;padding:0}
  .rl-btn img{width:24px;height:24px}
  .rl-icon{width:22px;height:22px;flex:none;background:currentColor;-webkit-mask-size:contain}
  .rl-ov{position:fixed;z-index:2147483647;inset:0;box-sizing:border-box;padding:16px;display:flex;flex-direction:column;justify-content:center;gap:10px;background:rgba(0,0,0,.4);font:15px/1.5 sans-serif;color:${t.text};animation:rl-in .16s ease-out}
  .rl-ov.full{justify-content:flex-start}
  @keyframes rl-in{from{opacity:0;transform:scale(1.02)}}
  .rl-panel{box-sizing:border-box;border-radius:14px;background:${t.card}b8;border:1px solid rgba(255,255,255,.1);backdrop-filter:blur(14px)}
  .rl-tabs{display:flex;overflow:hidden}
  .rl-ov button{display:flex;align-items:center;justify-content:center;gap:8px;font:700 15px sans-serif;color:${t.text};cursor:pointer}
  .rl-tabs button{flex:1;padding:13px 0;background:none;border:0;border-bottom:3px solid transparent;opacity:.6}
  .rl-tabs button.on{opacity:1;border-bottom-color:${t.from}}
  .rl-page{flex:1;min-height:0;overflow:auto;padding:16px}
  .rl-row{display:flex;gap:10px}
  .rl-row button{flex:1;min-height:48px}
  .rl-row button.main{color:#fff;border-color:rgba(255,255,255,.1);background:linear-gradient(135deg,${t.from},${t.to})}
  .rl-dialog{align-self:center;width:360px;max-width:100%;padding:20px;text-align:center}
  .rl-dialog p{margin:8px 0 20px;color:${t.muted}}`;
  document.head.appendChild(style);

  const el = (tag, cls, html) => {
    const e = document.createElement(tag);
    if (cls) e.className = cls;
    if (html) e.innerHTML = html;
    return e;
  };
  const shield = (e) => {
    for (const n of ['pointerdown', 'pointerup', 'mousedown', 'mouseup', 'touchstart', 'touchend', 'click'])
      e.addEventListener(n, (v) => v.stopPropagation());
  };
  const button = (name, label, fn, cls = 'rl-panel') => {
    const b = el('button', cls, icon(name) + `<span>${label}</span>`);
    b.onclick = fn;
    return b;
  };

  let overlay = null;
  const close = () => { overlay?.remove(); overlay = null; };
  const show = (cls, ...children) => {
    close();
    overlay = el('div', 'rl-ov ' + cls);
    overlay.append(...children);
    shield(overlay);
    document.body.appendChild(overlay);
  };

  const confirmLeave = () => {
    const box = el('div', 'rl-panel rl-dialog', `<b>${tx.menuLeaveTitle}</b><p>${tx.menuLeaveAsk}</p>`);
    const row = el('div', 'rl-row');
    row.append(
      button('logout', tx.menuLeave, () => { location.href = cfg.exit; }, 'rl-panel main'),
      button('next', tx.menuCancel, close),
    );
    box.appendChild(row);
    show('', box);
  };

  const TABS = [
    { icon: 'pad', label: tx.menuGame, render: (page) => { page.textContent = document.title || 'RoLive'; } },
    { icon: 'chat', label: tx.menuHelp, render: (page) => { page.textContent = tx.menuHelpText; } },
  ];
  const ACTIONS = [
    { icon: 'sync', label: tx.menuReload, run: () => location.reload() },
    { icon: 'logout', label: tx.menuLeave, run: confirmLeave, cls: 'rl-panel main' },
    { icon: 'next', label: tx.menuResume, run: close },
  ];

  const openMenu = () => {
    const bar = el('div', 'rl-panel rl-tabs');
    const page = el('div', 'rl-panel rl-page');
    const row = el('div', 'rl-row');
    for (const tab of TABS) {
      const b = button(tab.icon, tab.label, () => {
        for (const x of bar.children) x.classList.toggle('on', x === b);
        page.replaceChildren();
        tab.render(page);
      }, '');
      bar.appendChild(b);
    }
    for (const a of ACTIONS) row.appendChild(button(a.icon, a.label, a.run, a.cls));
    show('full', bar, page, row);
    bar.firstChild.click();
  };

  const logo = el('button', 'rl-btn', '<img alt="">');
  logo.firstChild.src = cfg.icons.rolive;
  logo.setAttribute('aria-label', tx.menuLabel);
  logo.onclick = openMenu;
  shield(logo);
  document.body.appendChild(logo);
  document.documentElement.classList.add('rolive-app');

  const arm = () => { if (!history.state?.rolive) history.pushState({ rolive: 1 }, ''); };
  for (const n of ['pointerup', 'touchend', 'click', 'keydown']) addEventListener(n, arm, true);
  addEventListener('popstate', () => { if (overlay) close(); else confirmLeave(); });
}
